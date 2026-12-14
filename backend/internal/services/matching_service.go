package services

import (
	"context"

	"github.com/edumatch/backend/internal/apperr"
	"github.com/edumatch/backend/internal/config"
	"github.com/edumatch/backend/internal/domain"
	"github.com/edumatch/backend/internal/matching"
	"github.com/edumatch/backend/internal/models"
)

type CandidateStore interface {
	Students(ctx context.Context, exclude []string) ([]models.User, error)
}

type PendingInvitations interface {
	ByProject(ctx context.Context, projectID string) ([]models.Invitation, error)
}

// MatchingService загружает данные из БД и передаёт их в чистый алгоритм matching.
type MatchingService struct {
	projects    *ProjectService
	candidates  CandidateStore
	skills      SkillStore
	invitations PendingInvitations
	cfg         config.MatchingConfig
}

func NewMatchingService(projects *ProjectService, candidates CandidateStore, skills SkillStore,
	invitations PendingInvitations, cfg config.MatchingConfig) *MatchingService {
	return &MatchingService{projects: projects, candidates: candidates, skills: skills, invitations: invitations, cfg: cfg}
}

func (s *MatchingService) weights() matching.Weights {
	return matching.Weights{
		MaxLevel: s.cfg.MaxLevel, UnverifiedFactor: s.cfg.UnverifiedFactor,
		BelowMinPenalty: s.cfg.BelowMinPenalty, HoursPenalty: s.cfg.HoursPenalty,
	}
}

// RankedCandidate — результат алгоритма плюс статус приглашения в этот проект.
type RankedCandidate struct {
	matching.Result
	InvitationStatus string `json:"invitation_status,omitempty"`
	InvitationRole   string `json:"invitation_role,omitempty"`
}

type RoleCandidates struct {
	Role       models.ProjectRole `json:"role"`
	Candidates []RankedCandidate  `json:"candidates"`
}

type TeamVariants struct {
	Variants []matching.Variant `json:"variants"`
	Notes    []string           `json:"notes"`
}

type matchInput struct {
	project    *models.Project
	roles      []matching.Role
	candidates []matching.Candidate
	pending    map[string]models.Invitation
}

func (s *MatchingService) load(ctx context.Context, actor Actor, projectID string) (*matchInput, error) {
	p, err := s.projects.Get(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if !domain.CanEditProject(p, actor.ID, actor.Role) {
		return nil, apperr.Forbidden("подбор кандидатов доступен только автору проекта")
	}
	exclude := []string{p.OwnerID}
	for _, m := range p.Team {
		exclude = append(exclude, m.UserID)
	}
	students, err := s.candidates.Students(ctx, exclude)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(students))
	for i, u := range students {
		ids[i] = u.ID
	}
	skills, err := s.skills.SkillsByUsers(ctx, ids)
	if err != nil {
		return nil, err
	}
	in := &matchInput{project: p, pending: map[string]models.Invitation{}}
	for _, u := range students {
		c := matching.Candidate{UserID: u.ID, Name: u.FullName, HoursPerWeek: u.HoursPerWeek, Skills: map[int]matching.CandidateSkill{}}
		for _, sk := range skills[u.ID] {
			c.Skills[sk.SkillID] = matching.CandidateSkill{Level: sk.Level, Verified: sk.Verified, Evidence: sk.EvidenceType}
		}
		in.candidates = append(in.candidates, c)
	}
	for _, r := range p.Roles {
		in.roles = append(in.roles, toMatchingRole(r))
	}
	invs, err := s.invitations.ByProject(ctx, projectID)
	if err != nil {
		return nil, err
	}
	for _, inv := range invs {
		if inv.Status == models.InvitationPending {
			in.pending[inv.UserID] = inv
		}
	}
	return in, nil
}

func toMatchingRole(r models.ProjectRole) matching.Role {
	mr := matching.Role{ID: r.ID, Title: r.Title, HoursPerWeek: r.HoursPerWeek, OpenSlots: r.Slots - r.Filled}
	for _, q := range r.Requirements {
		mr.Requirements = append(mr.Requirements, matching.Requirement{SkillID: q.SkillID, Skill: q.SkillName, MinLevel: q.MinLevel, Weight: q.Weight})
	}
	return mr
}

// Candidates — рейтинг кандидатов на каждую роль проекта (или на одну, если roleID задан).
func (s *MatchingService) Candidates(ctx context.Context, actor Actor, projectID, roleID string) ([]RoleCandidates, error) {
	in, err := s.load(ctx, actor, projectID)
	if err != nil {
		return nil, err
	}
	out := []RoleCandidates{}
	for i, role := range in.roles {
		if roleID != "" && role.ID != roleID {
			continue
		}
		ranked := matching.Rank(role, in.candidates, s.weights())
		if len(ranked) > s.cfg.CandidatesLimit {
			ranked = ranked[:s.cfg.CandidatesLimit]
		}
		rc := RoleCandidates{Role: in.project.Roles[i], Candidates: make([]RankedCandidate, 0, len(ranked))}
		for _, r := range ranked {
			c := RankedCandidate{Result: r}
			if inv, ok := in.pending[r.UserID]; ok {
				c.InvitationStatus, c.InvitationRole = inv.Status, inv.RoleTitle
			}
			rc.Candidates = append(rc.Candidates, c)
		}
		out = append(out, rc)
	}
	if roleID != "" && len(out) == 0 {
		return nil, apperr.NotFound("роль не найдена в этом проекте")
	}
	return out, nil
}

// Variants — несколько вариантов состава команды на свободные места.
func (s *MatchingService) Variants(ctx context.Context, actor Actor, projectID string) (*TeamVariants, error) {
	in, err := s.load(ctx, actor, projectID)
	if err != nil {
		return nil, err
	}
	if len(in.roles) == 0 {
		return &TeamVariants{Variants: []matching.Variant{}, Notes: []string{"у проекта ещё нет ролей"}}, nil
	}
	ranked := map[string][]matching.Result{}
	for _, role := range in.roles {
		ranked[role.ID] = matching.Rank(role, in.candidates, s.weights())
	}
	variants, notes := matching.BuildVariants(in.roles, ranked, matching.TeamOptions{
		Variants: s.cfg.TeamVariants, MinPercent: s.cfg.MinTeamMatchPercent,
	})
	return &TeamVariants{Variants: variants, Notes: orEmpty(notes)}, nil
}
