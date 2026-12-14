package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/edumatch/backend/internal/apperr"
	"github.com/edumatch/backend/internal/models"
	"github.com/edumatch/backend/internal/repositories"
)

// SkillStore — справочник навыков и навыки студентов.
type SkillStore interface {
	SkillCatalog(ctx context.Context) ([]models.Skill, error)
	EnsureSkill(ctx context.Context, name string) (models.Skill, error)
	GetSkill(ctx context.Context, id int) (models.Skill, error)
	UpsertUserSkill(ctx context.Context, s models.UserSkill) error
	DeleteUserSkill(ctx context.Context, userID string, skillID int) error
	GetUserSkill(ctx context.Context, userID string, skillID int) (*models.UserSkill, error)
	VerifySkill(ctx context.Context, userID string, skillID, level int, evidenceType string) error
	RejectSkillEvidence(ctx context.Context, userID string, skillID int) error
	SkillsByUsers(ctx context.Context, userIDs []string) (map[string][]models.UserSkill, error)
	PendingVerifications(ctx context.Context) ([]models.UserSkill, error)
}

type PortfolioStore interface {
	Portfolio(ctx context.Context, userID string) ([]models.PortfolioItem, error)
	AddPortfolioItem(ctx context.Context, p *models.PortfolioItem) error
	UpdatePortfolioItem(ctx context.Context, p *models.PortfolioItem) error
	DeletePortfolioItem(ctx context.Context, userID, id string) error
}

type UserService struct {
	users     UserStore
	skills    SkillStore
	portfolio PortfolioStore
	maxLevel  int
	listLimit int
}

func NewUserService(users UserStore, skills SkillStore, portfolio PortfolioStore, maxLevel, listLimit int) *UserService {
	return &UserService{users: users, skills: skills, portfolio: portfolio, maxLevel: maxLevel, listLimit: listLimit}
}

// Profile возвращает пользователя вместе с навыками и портфолио.
// Email показывается только самому пользователю и администратору.
func (s *UserService) Profile(ctx context.Context, id, viewerID, viewerRole string) (*models.User, error) {
	u, err := s.users.GetByID(ctx, id)
	if err != nil {
		return nil, mapNotFound(err, "пользователь не найден")
	}
	skills, err := s.skills.SkillsByUsers(ctx, []string{id})
	if err != nil {
		return nil, err
	}
	u.Skills = orEmpty(skills[id])
	if u.Portfolio, err = s.portfolio.Portfolio(ctx, id); err != nil {
		return nil, err
	}
	if viewerID != id && viewerRole != models.RoleAdmin {
		u.Email = ""
	}
	return u, nil
}

type ProfileInput struct {
	FullName     string
	University   string
	Course       int
	AboutMe      string
	GithubURL    string
	PortfolioURL string
	HoursPerWeek int
}

func (s *UserService) UpdateProfile(ctx context.Context, id string, in ProfileInput) (*models.User, error) {
	u, err := s.users.GetByID(ctx, id)
	if err != nil {
		return nil, mapNotFound(err, "пользователь не найден")
	}
	u.FullName = strings.TrimSpace(in.FullName)
	u.University = strings.TrimSpace(in.University)
	u.Course = in.Course
	u.AboutMe = strings.TrimSpace(in.AboutMe)
	u.GithubURL = strings.TrimSpace(in.GithubURL)
	u.PortfolioURL = strings.TrimSpace(in.PortfolioURL)
	u.HoursPerWeek = in.HoursPerWeek
	if err := s.users.UpdateProfile(ctx, u); err != nil {
		return nil, err
	}
	return s.Profile(ctx, id, id, u.Role)
}

func (s *UserService) Search(ctx context.Context, f repositories.UserFilter) ([]models.User, error) {
	f.Query = strings.TrimSpace(f.Query)
	f.Skill = strings.TrimSpace(f.Skill)
	f.Limit = s.listLimit
	users, err := s.users.List(ctx, f)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(users))
	for i, u := range users {
		ids[i] = u.ID
	}
	skills, err := s.skills.SkillsByUsers(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i := range users {
		users[i].Skills = orEmpty(skills[users[i].ID])
		users[i].Email = ""
	}
	return users, nil
}

func (s *UserService) SkillCatalog(ctx context.Context) ([]models.Skill, error) {
	return s.skills.SkillCatalog(ctx)
}

type SkillInput struct {
	Skill        string
	Level        int
	EvidenceType string
	EvidenceURL  string
}

// SaveSkill добавляет или изменяет навык студента. Подтверждение через peer review
// нельзя поставить вручную — оно появляется только по итогам оценок команды.
func (s *UserService) SaveSkill(ctx context.Context, userID string, in SkillInput) error {
	name := strings.TrimSpace(in.Skill)
	if name == "" {
		return apperr.BadRequest("укажите название навыка")
	}
	if in.Level < 1 || in.Level > s.maxLevel {
		return apperr.BadRequest(fmt.Sprintf("уровень навыка должен быть от 1 до %d", s.maxLevel))
	}
	switch in.EvidenceType {
	case models.EvidenceNone:
		in.EvidenceURL = ""
	case models.EvidenceGithub, models.EvidencePortfolio, models.EvidenceCertificate:
		if !strings.HasPrefix(in.EvidenceURL, "http://") && !strings.HasPrefix(in.EvidenceURL, "https://") {
			return apperr.BadRequest("для подтверждения приложите ссылку (http:// или https://)")
		}
	case models.EvidencePeerReview:
		return apperr.BadRequest("подтверждение peer review выставляется автоматически по оценкам команды")
	default:
		return apperr.BadRequest("неизвестный способ подтверждения навыка")
	}
	skill, err := s.skills.EnsureSkill(ctx, name)
	if err != nil {
		return err
	}
	if existing, err := s.skills.GetUserSkill(ctx, userID, skill.ID); err == nil &&
		existing.EvidenceType == models.EvidencePeerReview && existing.Verified && in.EvidenceType == models.EvidenceNone {
		// уровень можно менять, но подтверждение командой не теряется при простом сохранении
		in.EvidenceType = models.EvidencePeerReview
	}
	return s.skills.UpsertUserSkill(ctx, models.UserSkill{
		UserID: userID, SkillID: skill.ID, Level: in.Level, EvidenceType: in.EvidenceType, EvidenceURL: in.EvidenceURL,
	})
}

func (s *UserService) DeleteSkill(ctx context.Context, userID string, skillID int) error {
	return mapNotFound(s.skills.DeleteUserSkill(ctx, userID, skillID), "навык не найден в профиле")
}

func (s *UserService) PendingVerifications(ctx context.Context) ([]models.UserSkill, error) {
	return s.skills.PendingVerifications(ctx)
}

// ReviewEvidence — куратор принимает или отклоняет доказательство навыка.
func (s *UserService) ReviewEvidence(ctx context.Context, userID string, skillID int, approve bool) error {
	us, err := s.skills.GetUserSkill(ctx, userID, skillID)
	if err != nil {
		return mapNotFound(err, "навык не найден")
	}
	if us.EvidenceType == models.EvidenceNone {
		return apperr.Unprocessable("к навыку не приложено подтверждение")
	}
	if approve {
		return s.skills.VerifySkill(ctx, userID, skillID, us.Level, us.EvidenceType)
	}
	return s.skills.RejectSkillEvidence(ctx, userID, skillID)
}

func (s *UserService) ChangeRole(ctx context.Context, adminID, userID, role string) error {
	if role != models.RoleStudent && role != models.RoleAuthor && role != models.RoleAdmin {
		return apperr.BadRequest("неизвестная роль")
	}
	if adminID == userID && role != models.RoleAdmin {
		return apperr.Unprocessable("нельзя снять роль администратора с самого себя")
	}
	return mapNotFound(s.users.UpdateRole(ctx, userID, role), "пользователь не найден")
}

func (s *UserService) SetNotifications(ctx context.Context, userID string, enabled bool) error {
	return s.users.SetNotifications(ctx, userID, enabled)
}

// ---- портфолио ----

func (s *UserService) AddPortfolio(ctx context.Context, p *models.PortfolioItem) error {
	return s.portfolio.AddPortfolioItem(ctx, p)
}

func (s *UserService) UpdatePortfolio(ctx context.Context, p *models.PortfolioItem) error {
	return mapNotFound(s.portfolio.UpdatePortfolioItem(ctx, p), "работа в портфолио не найдена")
}

func (s *UserService) DeletePortfolio(ctx context.Context, userID, id string) error {
	return mapNotFound(s.portfolio.DeletePortfolioItem(ctx, userID, id), "работа в портфолио не найдена")
}

// mapNotFound превращает ErrNotFound репозитория в понятную 404-ошибку.
func mapNotFound(err error, msg string) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return apperr.NotFound(msg)
	}
	return err
}

func orEmpty[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
