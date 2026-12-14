package handlers

import (
	"net/http"
	"strconv"

	"github.com/edumatch/backend/internal/apperr"
	"github.com/edumatch/backend/internal/httpx"
	"github.com/edumatch/backend/internal/models"
	"github.com/edumatch/backend/internal/repositories"
	"github.com/edumatch/backend/internal/services"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	users *services.UserService
}

func NewUserHandler(users *services.UserService) *UserHandler { return &UserHandler{users: users} }

func (h *UserHandler) Me(c *gin.Context) {
	u, err := h.users.Profile(c.Request.Context(), httpx.UserID(c), httpx.UserID(c), httpx.Role(c))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, u)
}

func (h *UserHandler) Get(c *gin.Context) {
	u, err := h.users.Profile(c.Request.Context(), c.Param("id"), httpx.UserID(c), httpx.Role(c))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, u)
}

type profileRequest struct {
	FullName     string `json:"full_name" binding:"required,min=2,max=100"`
	University   string `json:"university" binding:"max=200"`
	Course       int    `json:"course" binding:"min=0,max=6"`
	AboutMe      string `json:"about_me" binding:"max=2000"`
	GithubURL    string `json:"github_url" binding:"omitempty,url,max=300"`
	PortfolioURL string `json:"portfolio_url" binding:"omitempty,url,max=300"`
	HoursPerWeek int    `json:"hours_per_week" binding:"min=0,max=60"`
}

func (h *UserHandler) UpdateMe(c *gin.Context) {
	var req profileRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	u, err := h.users.UpdateProfile(c.Request.Context(), httpx.UserID(c), services.ProfileInput(req))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, u)
}

// List — поиск студентов: ?q=&skill=&min_level=&verified=true&role=
func (h *UserHandler) List(c *gin.Context) {
	f := repositories.UserFilter{
		Query:        c.Query("q"),
		Role:         c.Query("role"),
		Skill:        c.Query("skill"),
		MinLevel:     httpx.QueryInt(c, "min_level", 1, 1, 5),
		VerifiedOnly: c.Query("verified") == "true",
	}
	if f.Role != "" && f.Role != models.RoleStudent && f.Role != models.RoleAuthor && f.Role != models.RoleAdmin {
		httpx.Error(c, apperr.BadRequest("неизвестная роль"))
		return
	}
	users, err := h.users.Search(c.Request.Context(), f)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"users": users})
}

func (h *UserHandler) Skills(c *gin.Context) {
	skills, err := h.users.SkillCatalog(c.Request.Context())
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"skills": skills})
}

type skillRequest struct {
	Skill        string `json:"skill" binding:"required,max=50"`
	Level        int    `json:"level" binding:"required,min=1,max=5"`
	EvidenceType string `json:"evidence_type" binding:"omitempty,oneof=github portfolio certificate"`
	EvidenceURL  string `json:"evidence_url" binding:"omitempty,url,max=300"`
}

func (h *UserHandler) SaveSkill(c *gin.Context) {
	var req skillRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	if err := h.users.SaveSkill(c.Request.Context(), httpx.UserID(c), services.SkillInput(req)); err != nil {
		httpx.Error(c, err)
		return
	}
	h.Me(c)
}

func (h *UserHandler) DeleteSkill(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("skillId"))
	if err != nil {
		httpx.Error(c, apperr.BadRequest("неверный идентификатор навыка"))
		return
	}
	if err := h.users.DeleteSkill(c.Request.Context(), httpx.UserID(c), id); err != nil {
		httpx.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type portfolioRequest struct {
	Title       string `json:"title" binding:"required,max=150"`
	URL         string `json:"url" binding:"omitempty,url,max=300"`
	Description string `json:"description" binding:"max=2000"`
}

func (h *UserHandler) AddPortfolio(c *gin.Context) {
	var req portfolioRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	item := &models.PortfolioItem{UserID: httpx.UserID(c), Title: req.Title, URL: req.URL, Description: req.Description}
	if err := h.users.AddPortfolio(c.Request.Context(), item); err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *UserHandler) UpdatePortfolio(c *gin.Context) {
	var req portfolioRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	item := &models.PortfolioItem{ID: c.Param("itemId"), UserID: httpx.UserID(c), Title: req.Title, URL: req.URL, Description: req.Description}
	if err := h.users.UpdatePortfolio(c.Request.Context(), item); err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *UserHandler) DeletePortfolio(c *gin.Context) {
	if err := h.users.DeletePortfolio(c.Request.Context(), httpx.UserID(c), c.Param("itemId")); err != nil {
		httpx.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type notificationsRequest struct {
	Enabled *bool `json:"enabled" binding:"required"`
}

func (h *UserHandler) SetNotifications(c *gin.Context) {
	var req notificationsRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	if err := h.users.SetNotifications(c.Request.Context(), httpx.UserID(c), *req.Enabled); err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"notifications_enabled": *req.Enabled})
}
