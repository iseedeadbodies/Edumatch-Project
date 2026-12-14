package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/edumatch/backend/internal/apperr"
	"github.com/edumatch/backend/internal/domain"
	"github.com/edumatch/backend/internal/models"
	"github.com/edumatch/backend/internal/repositories"
)

type ProjectStore interface {
	Create(ctx context.Context, p *models.Project) error
	GetByID(ctx context.Context, id string) (*models.Project, error)
	List(ctx context.Context, f repositories.ProjectFilter) ([]models.Project, int, error)
	Update(ctx context.Context, p *models.Project) error
	UpdateStatus(ctx context.Context, id, from, to string) error
	Delete(ctx context.Context, id string) error
	Roles(ctx context.Context, projectID string) ([]models.ProjectRole, error)
	GetRole(ctx context.Context, roleID string) (*models.ProjectRole, error)
	SaveRole(ctx context.Context, role *models.ProjectRole) error
	DeleteRole(ctx context.Context, projectID, roleID string) error
}

// TeamReader — чтение состава команды (реализуется хранилищем команд).
type TeamReader interface {
	Team(ctx context.Context, projectID string) ([]models.TeamMember, error)
}

// ProjectEvents — реакция на смену статуса проекта (уведомления и т.п.).
type ProjectEvents interface {
	ProjectStatusChanged(ctx context.Context, p *models.Project, from string)
}

// listeners рассылает событие всем подписчикам.
type listeners []ProjectEvents

func (l listeners) ProjectStatusChanged(ctx context.Context, p *models.Project, from string) {
	for _, e := range l {
		e.ProjectStatusChanged(ctx, p, from)
	}
}

// Actor — кто выполняет действие.
type Actor struct {
	ID   string
	Role string
}

type ProjectService struct {
	projects ProjectStore
	skills   SkillStore
	team     TeamReader
	events   listeners
	maxLevel int
}

func NewProjectService(projects ProjectStore, skills SkillStore, team TeamReader, maxLevel int) *ProjectService {
	return &ProjectService{projects: projects, skills: skills, team: team, maxLevel: maxLevel}
}

// Subscribe подключает обработчик смены статуса (отмена приглашений, Telegram-уведомления).
func (s *ProjectService) Subscribe(e ProjectEvents) { s.events = append(s.events, e) }

type ProjectInput struct {
	Title       string
	Description string
	Status      string // только при создании: draft или recruiting
	StartsOn    string
	Deadline    string
}

const dateLayout = "2006-01-02"

func parseDate(field, v string) (*time.Time, error) {
	if v == "" {
		return nil, nil
	}
	t, err := time.Parse(dateLayout, v)
	if err != nil {
		return nil, apperr.BadRequest(field + ": дата должна быть в формате ГГГГ-ММ-ДД")
	}
	return &t, nil
}

func (s *ProjectService) applyInput(p *models.Project, in ProjectInput) error {
	p.Title = strings.TrimSpace(in.Title)
	p.Description = strings.TrimSpace(in.Description)
	if p.Title == "" {
		return apperr.BadRequest("название проекта обязательно")
	}
	var err error
	if p.StartsOn, err = parseDate("дата начала", in.StartsOn); err != nil {
		return err
	}
	if p.Deadline, err = parseDate("дедлайн", in.Deadline); err != nil {
		return err
	}
	if p.StartsOn != nil && p.Deadline != nil && p.Deadline.Before(*p.StartsOn) {
		return apperr.BadRequest("дедлайн не может быть раньше даты начала")
	}
	return nil
}

func (s *ProjectService) Create(ctx context.Context, actor Actor, in ProjectInput) (*models.Project, error) {
	p := &models.Project{OwnerID: actor.ID, Status: models.ProjectRecruiting}
	if in.Status != "" {
		if in.Status != models.ProjectDraft && in.Status != models.ProjectRecruiting {
			return nil, apperr.BadRequest("новый проект может быть только черновиком или в статусе набора команды")
		}
		p.Status = in.Status
	}
	if err := s.applyInput(p, in); err != nil {
		return nil, err
	}
	if p.Deadline != nil && p.Deadline.Before(time.Now().Truncate(24*time.Hour)) {
		return nil, apperr.BadRequest("дедлайн уже прошёл")
	}
	if err := s.projects.Create(ctx, p); err != nil {
		return nil, err
	}
	return s.Get(ctx, p.ID)
}

// GetVisible возвращает проект, если actor может его видеть (черновик — только автору и администратору).
func (s *ProjectService) GetVisible(ctx context.Context, actor Actor, id string) (*models.Project, error) {
	p, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if p.Status == models.ProjectDraft && !domain.CanEditProject(p, actor.ID, actor.Role) {
		return nil, apperr.NotFound("проект не найден")
	}
	return p, nil
}

// Get возвращает проект с ролями и составом команды.
func (s *ProjectService) Get(ctx context.Context, id string) (*models.Project, error) {
	p, err := s.projects.GetByID(ctx, id)
	if err != nil {
		return nil, mapNotFound(err, "проект не найден")
	}
	if p.Roles, err = s.projects.Roles(ctx, id); err != nil {
		return nil, err
	}
	if p.Team, err = s.team.Team(ctx, id); err != nil {
		return nil, err
	}
	p.Team = orEmpty(p.Team)
	return p, nil
}

func (s *ProjectService) List(ctx context.Context, actor Actor, f repositories.ProjectFilter) ([]models.Project, int, error) {
	if actor.Role != models.RoleAdmin {
		f.ViewerID = actor.ID
	}
	f.Query = strings.TrimSpace(f.Query)
	f.Skill = strings.TrimSpace(f.Skill)
	if f.Status != "" && !domain.IsProjectStatus(f.Status) {
		return nil, 0, apperr.BadRequest("неизвестный статус проекта")
	}
	projects, total, err := s.projects.List(ctx, f)
	if err != nil {
		return nil, 0, err
	}
	for i := range projects {
		if projects[i].Roles, err = s.projects.Roles(ctx, projects[i].ID); err != nil {
			return nil, 0, err
		}
	}
	return projects, total, nil
}

// editable загружает проект и проверяет, что actor может его менять.
func (s *ProjectService) editable(ctx context.Context, actor Actor, id string) (*models.Project, error) {
	p, err := s.projects.GetByID(ctx, id)
	if err != nil {
		return nil, mapNotFound(err, "проект не найден")
	}
	if !domain.CanEditProject(p, actor.ID, actor.Role) {
		return nil, apperr.Forbidden("изменять проект может только его автор или администратор")
	}
	return p, nil
}

func (s *ProjectService) Update(ctx context.Context, actor Actor, id string, in ProjectInput) (*models.Project, error) {
	p, err := s.editable(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if p.Status == models.ProjectCompleted || p.Status == models.ProjectCancelled {
		return nil, apperr.Unprocessable("завершённый или отменённый проект нельзя редактировать")
	}
	if err := s.applyInput(p, in); err != nil {
		return nil, err
	}
	if err := s.projects.Update(ctx, p); err != nil {
		return nil, mapNotFound(err, "проект не найден")
	}
	return s.Get(ctx, id)
}

func (s *ProjectService) Delete(ctx context.Context, actor Actor, id string) error {
	if _, err := s.editable(ctx, actor, id); err != nil {
		return err
	}
	return mapNotFound(s.projects.Delete(ctx, id), "проект не найден")
}

// ChangeStatus переводит проект в новый статус через машину состояний.
func (s *ProjectService) ChangeStatus(ctx context.Context, actor Actor, id, to string) (*models.Project, error) {
	p, err := s.editable(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if err := domain.CheckProjectTransition(p.Status, to); err != nil {
		return nil, err
	}
	if to == models.ProjectInProgress {
		team, err := s.team.Team(ctx, id)
		if err != nil {
			return nil, err
		}
		if len(team) == 0 {
			return nil, apperr.Unprocessable("нельзя начать работу: в команде пока нет участников")
		}
	}
	from := p.Status
	if err := s.projects.UpdateStatus(ctx, id, from, to); err != nil {
		return nil, apperr.Conflict("статус проекта уже изменился, обновите страницу")
	}
	updated, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	s.events.ProjectStatusChanged(ctx, updated, from)
	return updated, nil
}

type RequirementInput struct {
	Skill    string
	MinLevel int
	Weight   int
}

type RoleInput struct {
	Title        string
	Description  string
	HoursPerWeek int
	Slots        int
	Requirements []RequirementInput
}

// SaveRole создаёт (roleID == "") или изменяет роль проекта вместе с требованиями к навыкам.
func (s *ProjectService) SaveRole(ctx context.Context, actor Actor, projectID, roleID string, in RoleInput) (*models.ProjectRole, error) {
	p, err := s.editable(ctx, actor, projectID)
	if err != nil {
		return nil, err
	}
	if p.Status != models.ProjectDraft && p.Status != models.ProjectRecruiting {
		return nil, apperr.Unprocessable("роли можно менять только у черновика или во время набора команды")
	}
	role := &models.ProjectRole{
		ID: roleID, ProjectID: projectID, Title: strings.TrimSpace(in.Title),
		Description: strings.TrimSpace(in.Description), HoursPerWeek: in.HoursPerWeek, Slots: in.Slots,
	}
	if role.Title == "" {
		return nil, apperr.BadRequest("название роли обязательно")
	}
	if len(in.Requirements) == 0 {
		return nil, apperr.BadRequest("укажите хотя бы один требуемый навык для роли")
	}
	if roleID != "" {
		existing, err := s.projects.GetRole(ctx, roleID)
		if err != nil || existing.ProjectID != projectID {
			return nil, apperr.NotFound("роль не найдена")
		}
		if in.Slots < existing.Filled {
			return nil, apperr.Unprocessable(fmt.Sprintf("в роли уже %d участник(ов), мест не может быть меньше", existing.Filled))
		}
	}
	seen := map[int]bool{}
	for _, rq := range in.Requirements {
		if rq.MinLevel < 1 || rq.MinLevel > s.maxLevel {
			return nil, apperr.BadRequest(fmt.Sprintf("минимальный уровень навыка — от 1 до %d", s.maxLevel))
		}
		name := strings.TrimSpace(rq.Skill)
		if name == "" {
			return nil, apperr.BadRequest("укажите название навыка в требованиях")
		}
		skill, err := s.skills.EnsureSkill(ctx, name)
		if err != nil {
			return nil, err
		}
		if seen[skill.ID] {
			return nil, apperr.BadRequest("навык «" + skill.Name + "» указан дважды")
		}
		seen[skill.ID] = true
		role.Requirements = append(role.Requirements, models.RoleRequirement{
			SkillID: skill.ID, SkillName: skill.Name, MinLevel: rq.MinLevel, Weight: rq.Weight,
		})
	}
	if err := s.projects.SaveRole(ctx, role); err != nil {
		return nil, mapNotFound(err, "роль не найдена")
	}
	return s.projects.GetRole(ctx, role.ID)
}

func (s *ProjectService) DeleteRole(ctx context.Context, actor Actor, projectID, roleID string) error {
	p, err := s.editable(ctx, actor, projectID)
	if err != nil {
		return err
	}
	if p.Status != models.ProjectDraft && p.Status != models.ProjectRecruiting {
		return apperr.Unprocessable("роли можно удалять только у черновика или во время набора команды")
	}
	role, err := s.projects.GetRole(ctx, roleID)
	if err != nil || role.ProjectID != projectID {
		return apperr.NotFound("роль не найдена")
	}
	if role.Filled > 0 {
		return apperr.Unprocessable("в роли уже есть участники — сначала исключите их из команды")
	}
	return mapNotFound(s.projects.DeleteRole(ctx, projectID, roleID), "роль не найдена")
}
