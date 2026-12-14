package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"sync"

	"github.com/edumatch/backend/internal/apperr"
	"github.com/edumatch/backend/internal/httpx"
	"github.com/edumatch/backend/internal/models"
	"github.com/edumatch/backend/internal/services"
	"github.com/gin-gonic/gin"
	"golang.org/x/net/websocket"
)

type MessageStore interface {
	Create(ctx context.Context, projectID, userID, content string) (*models.Message, error)
	GetByProject(ctx context.Context, projectID string, limit int) ([]models.Message, error)
}

type ParticipantChecker interface {
	IsParticipant(ctx context.Context, projectID, userID string) (bool, error)
}

// hub хранит открытые WebSocket-соединения по проектам.
type hub struct {
	mu      sync.Mutex
	clients map[string]map[*websocket.Conn]bool
}

func (h *hub) add(projectID string, c *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[projectID] == nil {
		h.clients[projectID] = map[*websocket.Conn]bool{}
	}
	h.clients[projectID][c] = true
}

func (h *hub) remove(projectID string, c *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients[projectID], c)
}

func (h *hub) broadcast(projectID string, msg []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients[projectID] {
		if err := websocket.Message.Send(c, string(msg)); err != nil {
			log.Printf("чат: не удалось отправить сообщение: %v", err)
		}
	}
}

type ChatHandler struct {
	messages     MessageStore
	participants ParticipantChecker
	secret       string
	historyLimit int
	maxLength    int
	hub          *hub
}

func NewChatHandler(messages MessageStore, participants ParticipantChecker, secret string, historyLimit, maxLength int) *ChatHandler {
	return &ChatHandler{messages: messages, participants: participants, secret: secret,
		historyLimit: historyLimit, maxLength: maxLength, hub: &hub{clients: map[string]map[*websocket.Conn]bool{}}}
}

func (h *ChatHandler) allowed(ctx context.Context, projectID string, claims *services.Claims) error {
	if claims.Role == models.RoleAdmin {
		return nil
	}
	ok, err := h.participants.IsParticipant(ctx, projectID, claims.UserID)
	if err != nil {
		return err
	}
	if !ok {
		return apperr.Forbidden("чат доступен только автору и участникам команды")
	}
	return nil
}

func (h *ChatHandler) History(c *gin.Context) {
	projectID := c.Param("id")
	if err := h.allowed(c.Request.Context(), projectID, &services.Claims{UserID: httpx.UserID(c), Role: httpx.Role(c)}); err != nil {
		httpx.Error(c, err)
		return
	}
	msgs, err := h.messages.GetByProject(c.Request.Context(), projectID, h.historyLimit)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"messages": msgs})
}

// WS — /ws/projects/:id?token=JWT (браузер не умеет передавать заголовок в WebSocket).
func (h *ChatHandler) WS(c *gin.Context) {
	projectID := c.Param("id")
	claims, err := services.ParseToken(h.secret, c.Query("token"))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	if err := h.allowed(c.Request.Context(), projectID, claims); err != nil {
		httpx.Error(c, err)
		return
	}
	server := websocket.Server{Handler: func(ws *websocket.Conn) {
		h.hub.add(projectID, ws)
		defer h.hub.remove(projectID, ws)
		for {
			var raw string
			if err := websocket.Message.Receive(ws, &raw); err != nil {
				return
			}
			var in struct {
				Content string `json:"content"`
			}
			if json.Unmarshal([]byte(raw), &in) != nil {
				continue
			}
			text := strings.TrimSpace(in.Content)
			if text == "" || len([]rune(text)) > h.maxLength {
				continue
			}
			msg, err := h.messages.Create(context.Background(), projectID, claims.UserID, text)
			if err != nil {
				log.Printf("чат: не удалось сохранить сообщение: %v", err)
				continue
			}
			data, _ := json.Marshal(msg)
			h.hub.broadcast(projectID, data)
		}
	}}
	server.ServeHTTP(c.Writer, c.Request)
}
