package handlers

import (
	"net/http"

	"github.com/edumatch/backend/internal/httpx"
	"github.com/edumatch/backend/internal/services"
	"github.com/gin-gonic/gin"
)

// TeamHandler — подбор кандидатов, приглашения и отклики, состав команды, peer review.
type TeamHandler struct {
	matching    *services.MatchingService
	invitations *services.InvitationService
	reviews     *services.ReviewService
}

func NewTeamHandler(m *services.MatchingService, i *services.InvitationService, r *services.ReviewService) *TeamHandler {
	return &TeamHandler{matching: m, invitations: i, reviews: r}
}

// Candidates — GET /projects/:id/candidates?role_id=
func (h *TeamHandler) Candidates(c *gin.Context) {
	res, err := h.matching.Candidates(c.Request.Context(), actor(c), c.Param("id"), c.Query("role_id"))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"roles": res})
}

func (h *TeamHandler) Variants(c *gin.Context) {
	res, err := h.matching.Variants(c.Request.Context(), actor(c), c.Param("id"))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

type inviteRequest struct {
	UserID  string `json:"user_id" binding:"required,uuid"`
	RoleID  string `json:"role_id" binding:"required,uuid"`
	Message string `json:"message" binding:"max=1000"`
}

func (h *TeamHandler) Invite(c *gin.Context) {
	var req inviteRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	inv, err := h.invitations.Invite(c.Request.Context(), actor(c), c.Param("id"), req.RoleID, req.UserID, req.Message)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusCreated, inv)
}

type applyRequest struct {
	RoleID  string `json:"role_id" binding:"required,uuid"`
	Message string `json:"message" binding:"max=1000"`
}

func (h *TeamHandler) Apply(c *gin.Context) {
	var req applyRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	inv, err := h.invitations.Apply(c.Request.Context(), actor(c), c.Param("id"), req.RoleID, req.Message)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusCreated, inv)
}

func (h *TeamHandler) ProjectInvitations(c *gin.Context) {
	list, err := h.invitations.ForProject(c.Request.Context(), actor(c), c.Param("id"))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"invitations": list})
}

func (h *TeamHandler) MyInvitations(c *gin.Context) {
	list, err := h.invitations.ForUser(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"invitations": list})
}

// Respond — POST /invitations/:invId/:action (accept | decline | cancel)
func (h *TeamHandler) Respond(action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		inv, err := h.invitations.Respond(c.Request.Context(), actor(c), c.Param("invId"), action)
		if err != nil {
			httpx.Error(c, err)
			return
		}
		c.JSON(http.StatusOK, inv)
	}
}

func (h *TeamHandler) RemoveMember(c *gin.Context) {
	if err := h.invitations.RemoveMember(c.Request.Context(), actor(c), c.Param("id"), c.Param("userId")); err != nil {
		httpx.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *TeamHandler) Reviews(c *gin.Context) {
	res, err := h.reviews.ForProject(c.Request.Context(), actor(c), c.Param("id"))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

type reviewRequest struct {
	RevieweeID string `json:"reviewee_id" binding:"required,uuid"`
	SkillID    int    `json:"skill_id" binding:"required,min=1"`
	Score      int    `json:"score" binding:"required,min=1,max=5"`
	Comment    string `json:"comment" binding:"max=1000"`
}

func (h *TeamHandler) SubmitReview(c *gin.Context) {
	var req reviewRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	res, err := h.reviews.Submit(c.Request.Context(), actor(c), c.Param("id"), req.RevieweeID, req.SkillID, req.Score, req.Comment)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}
