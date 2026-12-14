// Package models — структуры данных, которыми обмениваются слои приложения.
package models

import "time"

const (
	RoleStudent = "student"
	RoleAuthor  = "author"
	RoleAdmin   = "admin"
)

type User struct {
	ID                   string    `json:"id"`
	Email                string    `json:"email,omitempty"`
	PasswordHash         string    `json:"-"`
	FullName             string    `json:"full_name"`
	Role                 string    `json:"role"`
	University           string    `json:"university"`
	Course               int       `json:"course"`
	AboutMe              string    `json:"about_me"`
	GithubURL            string    `json:"github_url"`
	PortfolioURL         string    `json:"portfolio_url"`
	HoursPerWeek         int       `json:"hours_per_week"`
	TelegramLinked       bool      `json:"telegram_linked"`
	TelegramChatID       *int64    `json:"-"`
	NotificationsEnabled bool      `json:"notifications_enabled"`
	CreatedAt            time.Time `json:"created_at"`

	Skills    []UserSkill     `json:"skills,omitempty"`
	Portfolio []PortfolioItem `json:"portfolio,omitempty"`
}

type Skill struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Способы подтверждения навыка.
const (
	EvidenceNone        = ""
	EvidenceGithub      = "github"
	EvidencePortfolio   = "portfolio"
	EvidenceCertificate = "certificate"
	EvidencePeerReview  = "peer_review"
)

type UserSkill struct {
	UserID       string     `json:"user_id,omitempty"`
	SkillID      int        `json:"skill_id"`
	SkillName    string     `json:"skill"`
	Level        int        `json:"level"`
	EvidenceType string     `json:"evidence_type"`
	EvidenceURL  string     `json:"evidence_url"`
	Verified     bool       `json:"verified"`
	VerifiedAt   *time.Time `json:"verified_at,omitempty"`
	UserName     string     `json:"user_name,omitempty"`
}

type PortfolioItem struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	Title       string    `json:"title"`
	URL         string    `json:"url"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

// Статусы проекта.
const (
	ProjectDraft      = "draft"
	ProjectRecruiting = "recruiting"
	ProjectInProgress = "in_progress"
	ProjectCompleted  = "completed"
	ProjectCancelled  = "cancelled"
)

type Project struct {
	ID          string     `json:"id"`
	OwnerID     string     `json:"owner_id"`
	OwnerName   string     `json:"owner_name"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	StartsOn    *time.Time `json:"starts_on"`
	Deadline    *time.Time `json:"deadline"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Roles []ProjectRole `json:"roles"`
	Team  []TeamMember  `json:"team,omitempty"`
}

type ProjectRole struct {
	ID           string            `json:"id"`
	ProjectID    string            `json:"project_id"`
	Title        string            `json:"title"`
	Description  string            `json:"description"`
	HoursPerWeek int               `json:"hours_per_week"`
	Slots        int               `json:"slots"`
	Filled       int               `json:"filled"`
	Requirements []RoleRequirement `json:"requirements"`
}

type RoleRequirement struct {
	SkillID   int    `json:"skill_id"`
	SkillName string `json:"skill"`
	MinLevel  int    `json:"min_level"`
	Weight    int    `json:"weight"`
}

type TeamMember struct {
	ProjectID string    `json:"project_id"`
	UserID    string    `json:"user_id"`
	FullName  string    `json:"full_name"`
	RoleID    string    `json:"role_id"`
	RoleTitle string    `json:"role_title"`
	JoinedAt  time.Time `json:"joined_at"`
}

type Message struct {
	ID        string    `json:"id"`
	ProjectID string    `json:"project_id"`
	UserID    string    `json:"user_id"`
	UserName  string    `json:"user_name"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// Приглашения и отклики.
const (
	KindInvite      = "invite"      // автор пригласил студента
	KindApplication = "application" // студент сам откликнулся

	InvitationPending   = "pending"
	InvitationAccepted  = "accepted"
	InvitationDeclined  = "declined"
	InvitationCancelled = "cancelled"
)

type Invitation struct {
	ID           string     `json:"id"`
	ProjectID    string     `json:"project_id"`
	ProjectTitle string     `json:"project_title"`
	OwnerID      string     `json:"owner_id"`
	RoleID       string     `json:"role_id"`
	RoleTitle    string     `json:"role_title"`
	UserID       string     `json:"user_id"`
	UserName     string     `json:"user_name"`
	Kind         string     `json:"kind"`
	Status       string     `json:"status"`
	Message      string     `json:"message"`
	CreatedAt    time.Time  `json:"created_at"`
	RespondedAt  *time.Time `json:"responded_at"`
}

type PeerReview struct {
	ID           string    `json:"id"`
	ProjectID    string    `json:"project_id"`
	ReviewerID   string    `json:"reviewer_id"`
	ReviewerName string    `json:"reviewer_name"`
	RevieweeID   string    `json:"reviewee_id"`
	RevieweeName string    `json:"reviewee_name"`
	SkillID      int       `json:"skill_id"`
	Skill        string    `json:"skill"`
	Score        int       `json:"score"`
	Comment      string    `json:"comment"`
	CreatedAt    time.Time `json:"created_at"`
}

// Уведомления.
const (
	NotificationPending = "pending"
	NotificationSent    = "sent"
	NotificationFailed  = "failed"
	NotificationSkipped = "skipped"
)

// Button — inline-кнопка Telegram: текст и данные обратного вызова.
type Button struct {
	Text string `json:"text"`
	Data string `json:"data"`
}

type Notification struct {
	ID            int64      `json:"id"`
	UserID        string     `json:"user_id"`
	UserName      string     `json:"user_name,omitempty"`
	Kind          string     `json:"kind"`
	Text          string     `json:"text"`
	Buttons       [][]Button `json:"buttons"`
	Status        string     `json:"status"`
	Attempts      int        `json:"attempts"`
	LastError     string     `json:"last_error"`
	NextAttemptAt time.Time  `json:"next_attempt_at"`
	CreatedAt     time.Time  `json:"created_at"`
	SentAt        *time.Time `json:"sent_at"`
	DedupeKey     *string    `json:"-"`

	// заполняются при выборке для отправки
	ChatID               *int64 `json:"-"`
	NotificationsEnabled bool   `json:"-"`
}
