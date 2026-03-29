package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/gothi/linear/src/internal/domain/apperror"
	"github.com/gothi/linear/src/internal/domain/entity"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// InviteRepo implements port.InviteRepository.
type InviteRepo struct {
	db *pgxpool.Pool
}

func NewInviteRepo(db *pgxpool.Pool) *InviteRepo {
	return &InviteRepo{db: db}
}

func (r *InviteRepo) Create(ctx context.Context, i *entity.Invite) error {
	if i.ID == "" {
		i.ID = uuid.New().String()
	}
	i.CreatedAt = time.Now().UTC()
	_, err := r.db.Exec(ctx, `
		INSERT INTO invites (id, workspace_id, email, role, token, invited_by, accepted_at, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		i.ID, i.WorkspaceID, i.Email, i.Role, i.Token, i.InvitedBy, i.AcceptedAt, i.ExpiresAt, i.CreatedAt,
	)
	return mapPgError(err, "invite.create")
}

func (r *InviteRepo) GetByToken(ctx context.Context, token string) (*entity.Invite, error) {
	i := &entity.Invite{}
	err := r.db.QueryRow(ctx, `
		SELECT id, workspace_id, email, role, token, invited_by, accepted_at, expires_at, created_at
		FROM invites WHERE token=$1`, token).
		Scan(&i.ID, &i.WorkspaceID, &i.Email, &i.Role, &i.Token, &i.InvitedBy, &i.AcceptedAt, &i.ExpiresAt, &i.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, fmt.Errorf("invite.getByToken: %w", err)
	}
	return i, nil
}

func (r *InviteRepo) GetByID(ctx context.Context, id string) (*entity.Invite, error) {
	i := &entity.Invite{}
	err := r.db.QueryRow(ctx, `
		SELECT id, workspace_id, email, role, token, invited_by, accepted_at, expires_at, created_at
		FROM invites WHERE id=$1`, id).
		Scan(&i.ID, &i.WorkspaceID, &i.Email, &i.Role, &i.Token, &i.InvitedBy, &i.AcceptedAt, &i.ExpiresAt, &i.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, fmt.Errorf("invite.getByID: %w", err)
	}
	return i, nil
}

func (r *InviteRepo) ListByWorkspace(ctx context.Context, workspaceID string) ([]*entity.Invite, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, workspace_id, email, role, token, invited_by, accepted_at, expires_at, created_at
		FROM invites WHERE workspace_id=$1 ORDER BY created_at DESC`, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("invite.listByWorkspace: %w", err)
	}
	defer rows.Close()
	var items []*entity.Invite
	for rows.Next() {
		i := &entity.Invite{}
		if err := rows.Scan(&i.ID, &i.WorkspaceID, &i.Email, &i.Role, &i.Token, &i.InvitedBy, &i.AcceptedAt, &i.ExpiresAt, &i.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

func (r *InviteRepo) Accept(ctx context.Context, token string) error {
	now := time.Now().UTC()
	_, err := r.db.Exec(ctx, `UPDATE invites SET accepted_at=$1 WHERE token=$2`, now, token)
	return mapPgError(err, "invite.accept")
}
