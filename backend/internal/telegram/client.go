// Package telegram — клиент Telegram Bot API (long polling) и обработчик команд бота.
package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/edumatch/backend/internal/models"
)

const httpTimeoutMargin = 10 * time.Second

type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(apiURL, token string, pollTimeout time.Duration) *Client {
	return &Client{
		baseURL: fmt.Sprintf("%s/bot%s/", apiURL, token),
		http:    &http.Client{Timeout: pollTimeout + httpTimeoutMargin},
	}
}

type apiResponse struct {
	OK          bool            `json:"ok"`
	Result      json.RawMessage `json:"result"`
	Description string          `json:"description"`
}

func (c *Client) call(ctx context.Context, method string, payload any, out any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+method, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("telegram %s: сеть: %w", method, err)
	}
	defer resp.Body.Close()
	var r apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return fmt.Errorf("telegram %s: HTTP %d", method, resp.StatusCode)
	}
	if !r.OK {
		return fmt.Errorf("telegram %s: %s", method, r.Description)
	}
	if out != nil {
		return json.Unmarshal(r.Result, out)
	}
	return nil
}

type User struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

type Chat struct {
	ID int64 `json:"id"`
}

type Message struct {
	MessageID int64  `json:"message_id"`
	Chat      Chat   `json:"chat"`
	Text      string `json:"text"`
}

type CallbackQuery struct {
	ID      string   `json:"id"`
	From    User     `json:"from"`
	Message *Message `json:"message"`
	Data    string   `json:"data"`
}

type Update struct {
	UpdateID      int64          `json:"update_id"`
	Message       *Message       `json:"message"`
	CallbackQuery *CallbackQuery `json:"callback_query"`
}

type inlineButton struct {
	Text         string `json:"text"`
	CallbackData string `json:"callback_data"`
}

func keyboard(buttons [][]models.Button) any {
	if len(buttons) == 0 {
		return nil
	}
	rows := make([][]inlineButton, len(buttons))
	for i, row := range buttons {
		for _, b := range row {
			rows[i] = append(rows[i], inlineButton{Text: b.Text, CallbackData: b.Data})
		}
	}
	return map[string]any{"inline_keyboard": rows}
}

// Send отправляет HTML-сообщение с inline-кнопками (реализует services.MessageSender).
func (c *Client) Send(ctx context.Context, chatID int64, text string, buttons [][]models.Button) error {
	payload := map[string]any{"chat_id": chatID, "text": text, "parse_mode": "HTML", "disable_web_page_preview": true}
	if kb := keyboard(buttons); kb != nil {
		payload["reply_markup"] = kb
	}
	return c.call(ctx, "sendMessage", payload, nil)
}

// EditText заменяет текст сообщения и убирает кнопки (после ответа на приглашение).
func (c *Client) EditText(ctx context.Context, chatID, messageID int64, text string) error {
	return c.call(ctx, "editMessageText", map[string]any{
		"chat_id": chatID, "message_id": messageID, "text": text, "parse_mode": "HTML",
	}, nil)
}

func (c *Client) AnswerCallback(ctx context.Context, id, text string, alert bool) error {
	return c.call(ctx, "answerCallbackQuery", map[string]any{"callback_query_id": id, "text": text, "show_alert": alert}, nil)
}

func (c *Client) GetUpdates(ctx context.Context, offset int64, timeout time.Duration) ([]Update, error) {
	var updates []Update
	err := c.call(ctx, "getUpdates", map[string]any{
		"offset": offset, "timeout": int(timeout.Seconds()), "allowed_updates": []string{"message", "callback_query"},
	}, &updates)
	return updates, err
}

func (c *Client) SetCommands(ctx context.Context, commands map[string]string, order []string) error {
	list := make([]map[string]string, 0, len(order))
	for _, name := range order {
		list = append(list, map[string]string{"command": name, "description": commands[name]})
	}
	return c.call(ctx, "setMyCommands", map[string]any{"commands": list}, nil)
}
