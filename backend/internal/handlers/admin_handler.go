package handlers

import (
	"net/http"
	"strconv"

	"github.com/edumatch/backend/internal/apperr"
	"github.com/edumatch/backend/internal/httpx"
	"github.com/edumatch/backend/internal/repositories"
	"github.com/edumatch/backend/internal/services"
	"github.com/gin-gonic/gin"
)

// AdminHandler — действия куратора/администратора.
type AdminHandler struct {
	users *services.UserService
}

func NewAdminHandler(users *services.UserService) *AdminHandler { return &AdminHandler{users: users} }

func (h *AdminHandler) Users(c *gin.Context) {
	users, err := h.users.Search(c.Request.Context(), repositories.UserFilter{Query: c.Query("q"), Role: c.Query("role"), MinLevel: 1})
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"users": users})
}

type userRoleRequest struct {
	Role string `json:"role" binding:"required,oneof=student author admin"`
}

func (h *AdminHandler) ChangeRole(c *gin.Context) {
	var req userRoleRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	if err := h.users.ChangeRole(c.Request.Context(), httpx.UserID(c), c.Param("id"), req.Role); err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"role": req.Role})
}

func (h *AdminHandler) PendingVerifications(c *gin.Context) {
	items, err := h.users.PendingVerifications(c.Request.Context())
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *AdminHandler) ApproveSkill(c *gin.Context) { h.reviewSkill(c, true) }
func (h *AdminHandler) RejectSkill(c *gin.Context)  { h.reviewSkill(c, false) }

func (h *AdminHandler) reviewSkill(c *gin.Context, approve bool) {
	skillID, err := strconv.Atoi(c.Param("skillId"))
	if err != nil {
		httpx.Error(c, apperr.BadRequest("неверный идентификатор навыка"))
		return
	}
	if err := h.users.ReviewEvidence(c.Request.Context(), c.Param("userId"), skillID, approve); err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"verified": approve})
}
