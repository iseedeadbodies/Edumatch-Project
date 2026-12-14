package services

import (
	"context"
	"math"
	"strconv"
	"strings"

	"github.com/edumatch/backend/internal/apperr"
	"github.com/edumatch/backend/internal/config"
	"github.com/edumatch/backend/internal/domain"
	"github.com/edumatch/backend/internal/models"
	"github.com/edumatch/backend/internal/repositories"
)

type ReviewStore interface {
	Create(ctx context.Context, rv *models.PeerReview) error
	ByProject(ctx context.Context, projectID string) ([]models.PeerReview, error)
	Stats(ctx context.Context, userID string, skillID int) (float64, int, error)
}

type ReviewService struct {
	reviews  ReviewStore
	projects *ProjectService
	skills   SkillStore
	cfg      config.ReviewConfig
	maxScore int
}

func NewReviewService(reviews ReviewStore, projects *ProjectService, skills SkillStore, cfg config.ReviewConfig, maxScore int) *ReviewService {
	return &ReviewService{reviews: reviews, projects: projects, skills: skills, cfg: cfg, maxScore: maxScore}
}

// ReviewTask — что участник ещё может оценить.
type ReviewTask struct {
	RevieweeID   string `json:"reviewee_id"`
	RevieweeName string `json:"reviewee_name"`
	RoleTitle    string `json:"role_title"`
	SkillID      int    `json:"skill_id"`
	Skill        string `json:"skill"`
}

type ProjectReviews struct {
	CanReview bool                `json:"can_review"`
	Pending   []ReviewTask        `json:"pending"`
	Reviews   []models.PeerReview `json:"reviews"`
}

type ReviewResult struct {
	Review         models.PeerReview `json:"review"`
	SkillConfirmed bool              `json:"skill_confirmed"`
	AverageScore   float64           `json:"average_score"`
	ReviewsCount   int               `json:"reviews_count"`
}

func memberIDs(p *models.Project) []string {
	ids := make([]string, 0, len(p.Team))
	for _, m := range p.Team {
		ids = append(ids, m.UserID)
	}
	return ids
}

// roleSkills — навыки, требовавшиеся на роли участника (их и оценивают).
func roleSkills(p *models.Project, userID string) (models.TeamMember, []models.RoleRequirement) {
	for _, m := range p.Team {
		if m.UserID != userID {
			continue
		}
		for _, r := range p.Roles {
			if r.ID == m.RoleID {
				return m, r.Requirements
			}
		}
		return m, nil
	}
	return models.TeamMember{}, nil
}

func (s *ReviewService) ForProject(ctx context.Context, actor Actor, projectID string) (*ProjectReviews, error) {
	p, err := s.projects.Get(ctx, projectID)
	if err != nil {
		return nil, err
	}
	all, err := s.reviews.ByProject(ctx, projectID)
	if err != nil {
		return nil, err
	}
	done := map[string]bool{}
	for _, r := range all {
		if r.ReviewerID == actor.ID {
			done[r.RevieweeID+"|"+itoa(r.SkillID)] = true
		}
	}
	res := &ProjectReviews{Reviews: all, Pending: []ReviewTask{}}
	isParticipant := actor.ID == p.OwnerID
	for _, id := range memberIDs(p) {
		if id == actor.ID {
			isParticipant = true
		}
	}
	res.CanReview = isParticipant && p.Status == models.ProjectCompleted
	if !res.CanReview {
		return res, nil
	}
	for _, m := range p.Team {
		if m.UserID == actor.ID {
			continue
		}
		_, reqs := roleSkills(p, m.UserID)
		for _, q := range reqs {
			if !done[m.UserID+"|"+itoa(q.SkillID)] {
				res.Pending = append(res.Pending, ReviewTask{RevieweeID: m.UserID, RevieweeName: m.FullName,
					RoleTitle: m.RoleTitle, SkillID: q.SkillID, Skill: q.SkillName})
			}
		}
	}
	return res, nil
}

// Submit сохраняет оценку и, если набрано достаточно хороших оценок, подтверждает навык.
// После подтверждения навык засчитывается в подборе без понижающего множителя.
func (s *ReviewService) Submit(ctx context.Context, actor Actor, projectID, revieweeID string, skillID, score int, comment string) (*ReviewResult, error) {
	p, err := s.projects.Get(ctx, projectID)
	if err != nil {
		return nil, err
	}
	_, reqs := roleSkills(p, revieweeID)
	allowed := make([]int, 0, len(reqs))
	for _, q := range reqs {
		allowed = append(allowed, q.SkillID)
	}
	if err := domain.CheckPeerReview(domain.ReviewCheck{
		ProjectStatus: p.Status, ProjectOwner: p.OwnerID, Members: memberIDs(p),
		ReviewerID: actor.ID, RevieweeID: revieweeID, SkillID: skillID, AllowedSkills: allowed,
		Score: score, MaxScore: s.maxScore,
	}); err != nil {
		return nil, err
	}
	rv := &models.PeerReview{ProjectID: projectID, ReviewerID: actor.ID, RevieweeID: revieweeID,
		SkillID: skillID, Score: score, Comment: strings.TrimSpace(comment)}
	if err := s.reviews.Create(ctx, rv); err != nil {
		if repositories.IsUniqueViolation(err) {
			return nil, apperr.Conflict("вы уже оценили этот навык у этого участника — повторная оценка запрещена")
		}
		return nil, err
	}
	avg, count, err := s.reviews.Stats(ctx, revieweeID, skillID)
	if err != nil {
		return nil, err
	}
	res := &ReviewResult{Review: *rv, AverageScore: math.Round(avg*10) / 10, ReviewsCount: count}
	if domain.SkillConfirmedByReviews(avg, count, s.cfg.ConfirmMinScore, s.cfg.ConfirmMinCount) {
		level := int(math.Round(avg))
		if err := s.skills.VerifySkill(ctx, revieweeID, skillID, level, models.EvidencePeerReview); err != nil {
			return nil, err
		}
		res.SkillConfirmed = true
	}
	return res, nil
}

func itoa(n int) string { return strconv.Itoa(n) }
