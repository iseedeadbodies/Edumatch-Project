package handlers

import (
	"net/http"
	"strconv"

	"github.com/edumatch/backend/internal/apperr"
	"github.com/edumatch/backend/internal/httpx"
	"github.com/edumatch/backend/internal/services"
	"github.com/gin-gonic/gin"
)

type NotificationHandler struct {
	notifications *services.NotificationService
	links         *services.TelegramLinkService
}

func NewNotificationHandler(n *services.NotificationService, l *services.TelegramLinkService) *NotificationHandler {
	return &NotificationHandler{notifications: n, links: l}
}

func (h *NotificationHandler) Mine(c *gin.Context) {
	list, err := h.notifications.ForUser(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"notifications": list})
}

// All — журнал всех уведомлений для куратора: ?status=pending|sent|failed|skipped
func (h *NotificationHandler) All(c *gin.Context) {
	status := c.Query("status")
	if status != "" && status != "pending" && status != "sent" && status != "failed" && status != "skipped" {
		httpx.Error(c, apperr.BadRequest("неизвестный статус уведомления"))
		return
	}
	list, err := h.notifications.All(c.Request.Context(), status)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"notifications": list})
}

func (h *NotificationHandler) Retry(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("notificationId"), 10, 64)
	if err != nil {
		httpx.Error(c, apperr.NotFound("уведомление не найдено"))
		return
	}
	if err := h.notifications.Retry(c.Request.Context(), actor(c), id); err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "pending"})
}

func (h *NotificationHandler) CreateLink(c *gin.Context) {
	link, err := h.links.CreateLink(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusCreated, link)
}

func (h *NotificationHandler) Unlink(c *gin.Context) {
	if err := h.links.Unlink(c.Request.Context(), httpx.UserID(c)); err != nil {
		httpx.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
