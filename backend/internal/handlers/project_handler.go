package handlers

import (
	"net/http"

	"github.com/edumatch/backend/internal/httpx"
	"github.com/edumatch/backend/internal/repositories"
	"github.com/edumatch/backend/internal/services"
	"github.com/gin-gonic/gin"
)

type ProjectHandler struct {
	projects *services.ProjectService
	pageSize int
}

func NewProjectHandler(projects *services.ProjectService, pageSize int) *ProjectHandler {
	return &ProjectHandler{projects: projects, pageSize: pageSize}
}

func actor(c *gin.Context) services.Actor {
	return services.Actor{ID: httpx.UserID(c), Role: httpx.Role(c)}
}

// List — ?q=&status=&skill=&mine=owner|member&page=
func (h *ProjectHandler) List(c *gin.Context) {
	page := httpx.QueryInt(c, "page", 1, 1, 10000)
	f := repositories.ProjectFilter{
		Query: c.Query("q"), Status: c.Query("status"), Skill: c.Query("skill"),
		Limit: h.pageSize, Offset: (page - 1) * h.pageSize,
	}
	switch c.Query("mine") {
	case "owner":
		f.OwnerID = httpx.UserID(c)
	case "member":
		f.MemberID = httpx.UserID(c)
	}
	projects, total, err := h.projects.List(c.Request.Context(), actor(c), f)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"projects": projects, "total": total, "page": page, "page_size": h.pageSize})
}

func (h *ProjectHandler) Get(c *gin.Context) {
	p, err := h.projects.GetVisible(c.Request.Context(), actor(c), c.Param("id"))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

type projectRequest struct {
	Title       string `json:"title" binding:"required,min=3,max=150"`
	Description string `json:"description" binding:"max=5000"`
	Status      string `json:"status" binding:"omitempty,oneof=draft recruiting"`
	StartsOn    string `json:"starts_on" binding:"omitempty,datetime=2006-01-02"`
	Deadline    string `json:"deadline" binding:"omitempty,datetime=2006-01-02"`
}

func (h *ProjectHandler) Create(c *gin.Context) {
	var req projectRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	p, err := h.projects.Create(c.Request.Context(), actor(c), services.ProjectInput(req))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusCreated, p)
}

func (h *ProjectHandler) Update(c *gin.Context) {
	var req projectRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	p, err := h.projects.Update(c.Request.Context(), actor(c), c.Param("id"), services.ProjectInput(req))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *ProjectHandler) Delete(c *gin.Context) {
	if err := h.projects.Delete(c.Request.Context(), actor(c), c.Param("id")); err != nil {
		httpx.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type statusRequest struct {
	Status string `json:"status" binding:"required"`
}

func (h *ProjectHandler) ChangeStatus(c *gin.Context) {
	var req statusRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	p, err := h.projects.ChangeStatus(c.Request.Context(), actor(c), c.Param("id"), req.Status)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

type requirementRequest struct {
	Skill    string `json:"skill" binding:"required,max=50"`
	MinLevel int    `json:"min_level" binding:"required,min=1,max=5"`
	Weight   int    `json:"weight" binding:"required,min=1,max=10"`
}

type roleRequest struct {
	Title        string               `json:"title" binding:"required,min=2,max=100"`
	Description  string               `json:"description" binding:"max=1000"`
	HoursPerWeek int                  `json:"hours_per_week" binding:"required,min=1,max=60"`
	Slots        int                  `json:"slots" binding:"required,min=1,max=10"`
	Requirements []requirementRequest `json:"requirements" binding:"required,min=1,max=15,dive"`
}

func (r roleRequest) input() services.RoleInput {
	in := services.RoleInput{Title: r.Title, Description: r.Description, HoursPerWeek: r.HoursPerWeek, Slots: r.Slots}
	for _, q := range r.Requirements {
		in.Requirements = append(in.Requirements, services.RequirementInput(q))
	}
	return in
}

func (h *ProjectHandler) CreateRole(c *gin.Context) {
	var req roleRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	role, err := h.projects.SaveRole(c.Request.Context(), actor(c), c.Param("id"), "", req.input())
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusCreated, role)
}

func (h *ProjectHandler) UpdateRole(c *gin.Context) {
	var req roleRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	role, err := h.projects.SaveRole(c.Request.Context(), actor(c), c.Param("id"), c.Param("roleId"), req.input())
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, role)
}

func (h *ProjectHandler) DeleteRole(c *gin.Context) {
	if err := h.projects.DeleteRole(c.Request.Context(), actor(c), c.Param("id"), c.Param("roleId")); err != nil {
		httpx.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
