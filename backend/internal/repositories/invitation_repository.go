package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/edumatch/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrRoleFull / ErrAlreadyMember — нарушения, обнаруженные внутри транзакции принятия.
var (
	ErrRoleFull      = errors.New("на роли не осталось мест")
	ErrAlreadyMember = errors.New("пользователь уже в команде")
	ErrStatusChanged = errors.New("статус уже изменился")
)

type InvitationRepository struct {
	db *pgxpool.Pool
}

func NewInvitationRepository(db *pgxpool.Pool) *InvitationRepository {
	return &InvitationRepository{db: db}
}

const invitationSelect = `SELECT i.id, i.project_id, p.title, p.owner_id, i.role_id, r.title, i.user_id, u.full_name,
	i.kind, i.status, i.message, i.created_at, i.responded_at
	FROM invitations i
	JOIN projects p ON p.id = i.project_id
	JOIN project_roles r ON r.id = i.role_id
	JOIN users u ON u.id = i.user_id`

func scanInvitation(row pgx.Row) (*models.Invitation, error) {
	var i models.Invitation
	err := row.Scan(&i.ID, &i.ProjectID, &i.ProjectTitle, &i.OwnerID, &i.RoleID, &i.RoleTitle, &i.UserID, &i.UserName,
		&i.Kind, &i.Status, &i.Message, &i.CreatedAt, &i.RespondedAt)
	if err != nil {
		return nil, notFound(err)
	}
	return &i, nil
}

func (r *InvitationRepository) list(ctx context.Context, where string, args ...any) ([]models.Invitation, error) {
	rows, err := r.db.Query(ctx, invitationSelect+" WHERE "+where+" ORDER BY i.created_at DESC", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Invitation
	for rows.Next() {
		inv, err := scanInvitation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *inv)
	}
	return orEmpty(out), rows.Err()
}

func (r *InvitationRepository) Create(ctx context.Context, inv *models.Invitation) error {
	return r.db.QueryRow(ctx, `INSERT INTO invitations (project_id, role_id, user_id, kind, message)
		VALUES ($1, $2, $3, $4, $5) RETURNING id`, inv.ProjectID, inv.RoleID, inv.UserID, inv.Kind, inv.Message).Scan(&inv.ID)
}

func (r *InvitationRepository) GetByID(ctx context.Context, id string) (*models.Invitation, error) {
	return scanInvitation(r.db.QueryRow(ctx, invitationSelect+" WHERE i.id = $1", id))
}

func (r *InvitationRepository) ByProject(ctx context.Context, projectID string) ([]models.Invitation, error) {
	return r.list(ctx, "i.project_id = $1", projectID)
}

func (r *InvitationRepository) ByUser(ctx context.Context, userID string) ([]models.Invitation, error) {
	return r.list(ctx, "i.user_id = $1", userID)
}

// PendingByUser — приглашения, ожидающие ответа студента (для Telegram /invites).
func (r *InvitationRepository) PendingByUser(ctx context.Context, userID string) ([]models.Invitation, error) {
	return r.list(ctx, "i.user_id = $1 AND i.status = 'pending' AND i.kind = 'invite'", userID)
}

// PendingOlderThan — приглашения без ответа дольше заданного времени (для напоминаний).
func (r *InvitationRepository) PendingOlderThan(ctx context.Context, before time.Time) ([]models.Invitation, error) {
	return r.list(ctx, "i.status = 'pending' AND i.kind = 'invite' AND i.created_at < $1", before)
}

// SetStatus меняет статус, только если приглашение ещё в статусе from.
func (r *InvitationRepository) SetStatus(ctx context.Context, id, from, to string) error {
	tag, err := r.db.Exec(ctx, `UPDATE invitations SET status=$1, responded_at=now() WHERE id=$2 AND status=$3`, to, id, from)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrStatusChanged
	}
	return err
}

// Accept в одной транзакции блокирует роль, проверяет свободное место и добавляет студента в команду.
// Блокировка строки роли (FOR UPDATE) не даёт двум одновременным принятиям занять одно место.
func (r *InvitationRepository) Accept(ctx context.Context, inv *models.Invitation) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var slots, filled int
	if err := tx.QueryRow(ctx, `SELECT slots FROM project_roles WHERE id=$1 FOR UPDATE`, inv.RoleID).Scan(&slots); err != nil {
		return notFound(err)
	}
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM team_members WHERE role_id=$1`, inv.RoleID).Scan(&filled); err != nil {
		return err
	}
	if filled >= slots {
		return ErrRoleFull
	}
	if _, err := tx.Exec(ctx, `INSERT INTO team_members (project_id, user_id, role_id) VALUES ($1, $2, $3)`,
		inv.ProjectID, inv.UserID, inv.RoleID); err != nil {
		if IsUniqueViolation(err) {
			return ErrAlreadyMember
		}
		return err
	}
	tag, err := tx.Exec(ctx, `UPDATE invitations SET status='accepted', responded_at=now() WHERE id=$1 AND status='pending'`, inv.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrStatusChanged
	}
	return tx.Commit(ctx)
}

// CancelPending отменяет все ожидающие приглашения проекта (когда набор закрыт).
func (r *InvitationRepository) CancelPending(ctx context.Context, projectID string) (int64, error) {
	tag, err := r.db.Exec(ctx, `UPDATE invitations SET status='cancelled', responded_at=now()
		WHERE project_id=$1 AND status='pending'`, projectID)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
