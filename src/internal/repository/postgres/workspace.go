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

// WorkspaceRepo implements port.WorkspaceRepository.
type WorkspaceRepo struct {
	db *pgxpool.Pool
}

func NewWorkspaceRepo(db *pgxpool.Pool) *WorkspaceRepo {
	return &WorkspaceRepo{db: db}
}

func (r *WorkspaceRepo) Create(ctx context.Context, w *entity.Workspace) error {
	if w.ID == "" {
		w.ID = uuid.New().String()
	}
	now := time.Now().UTC()
	w.CreatedAt = now
	w.UpdatedAt = now

	_, err := r.db.Exec(ctx, `
		INSERT INTO workspaces (id, name, slug, logo_url, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		w.ID, w.Name, w.Slug, w.LogoURL, w.CreatedBy, w.CreatedAt, w.UpdatedAt,
	)
	return mapPgError(err, "workspace.create")
}

func (r *WorkspaceRepo) GetByID(ctx context.Context, id string) (*entity.Workspace, error) {
	w := &entity.Workspace{}
	err := r.db.QueryRow(ctx, `
		SELECT id, name, slug, COALESCE(logo_url,''), created_by, created_at, updated_at
		FROM workspaces WHERE id = $1`, id).
		Scan(&w.ID, &w.Name, &w.Slug, &w.LogoURL, &w.CreatedBy, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, fmt.Errorf("workspace.getByID: %w", err)
	}
	return w, nil
}

func (r *WorkspaceRepo) GetBySlug(ctx context.Context, slug string) (*entity.Workspace, error) {
	w := &entity.Workspace{}
	err := r.db.QueryRow(ctx, `
		SELECT id, name, slug, COALESCE(logo_url,''), created_by, created_at, updated_at
		FROM workspaces WHERE slug = $1`, slug).
		Scan(&w.ID, &w.Name, &w.Slug, &w.LogoURL, &w.CreatedBy, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, fmt.Errorf("workspace.getBySlug: %w", err)
	}
	return w, nil
}

func (r *WorkspaceRepo) ListByUserID(ctx context.Context, userID string) ([]*entity.Workspace, error) {
	rows, err := r.db.Query(ctx, `
		SELECT w.id, w.name, w.slug, COALESCE(w.logo_url,''), w.created_by, w.created_at, w.updated_at
		FROM workspaces w
		INNER JOIN workspace_members wm ON wm.workspace_id = w.id
		WHERE wm.user_id = $1
		ORDER BY w.created_at DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("workspace.listByUser: %w", err)
	}
	defer rows.Close()

	var workspaces []*entity.Workspace
	for rows.Next() {
		w := &entity.Workspace{}
		if err := rows.Scan(&w.ID, &w.Name, &w.Slug, &w.LogoURL, &w.CreatedBy, &w.CreatedAt, &w.UpdatedAt); err != nil {
			return nil, fmt.Errorf("workspace.listByUser scan: %w", err)
		}
		workspaces = append(workspaces, w)
	}
	return workspaces, rows.Err()
}

func (r *WorkspaceRepo) Update(ctx context.Context, w *entity.Workspace) error {
	w.UpdatedAt = time.Now().UTC()
	_, err := r.db.Exec(ctx, `
		UPDATE workspaces SET name=$1, logo_url=$2, updated_at=$3 WHERE id=$4`,
		w.Name, w.LogoURL, w.UpdatedAt, w.ID,
	)
	return mapPgError(err, "workspace.update")
}

func (r *WorkspaceRepo) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM workspaces WHERE id=$1`, id)
	return mapPgError(err, "workspace.delete")
}

// WorkspaceMemberRepo implements port.WorkspaceMemberRepository.
type WorkspaceMemberRepo struct {
	db *pgxpool.Pool
}

func NewWorkspaceMemberRepo(db *pgxpool.Pool) *WorkspaceMemberRepo {
	return &WorkspaceMemberRepo{db: db}
}

func (r *WorkspaceMemberRepo) Add(ctx context.Context, m *entity.WorkspaceMember) error {
	m.CreatedAt = time.Now().UTC()
	_, err := r.db.Exec(ctx, `
		INSERT INTO workspace_members (workspace_id, user_id, role, created_at)
		VALUES ($1, $2, $3, $4)`,
		m.WorkspaceID, m.UserID, m.Role, m.CreatedAt,
	)
	return mapPgError(err, "workspaceMember.add")
}

func (r *WorkspaceMemberRepo) Get(ctx context.Context, workspaceID, userID string) (*entity.WorkspaceMember, error) {
	m := &entity.WorkspaceMember{}
	err := r.db.QueryRow(ctx, `
		SELECT workspace_id, user_id, role, created_at
		FROM workspace_members WHERE workspace_id=$1 AND user_id=$2`,
		workspaceID, userID).
		Scan(&m.WorkspaceID, &m.UserID, &m.Role, &m.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, fmt.Errorf("workspaceMember.get: %w", err)
	}
	return m, nil
}

func (r *WorkspaceMemberRepo) List(ctx context.Context, workspaceID string) ([]*entity.WorkspaceMember, error) {
	rows, err := r.db.Query(ctx, `
		SELECT workspace_id, user_id, role, created_at
		FROM workspace_members WHERE workspace_id=$1 ORDER BY created_at`, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("workspaceMember.list: %w", err)
	}
	defer rows.Close()
	var members []*entity.WorkspaceMember
	for rows.Next() {
		m := &entity.WorkspaceMember{}
		if err := rows.Scan(&m.WorkspaceID, &m.UserID, &m.Role, &m.CreatedAt); err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, rows.Err()
}

func (r *WorkspaceMemberRepo) UpdateRole(ctx context.Context, workspaceID, userID string, role entity.WorkspaceMemberRole) error {
	_, err := r.db.Exec(ctx, `
		UPDATE workspace_members SET role=$1 WHERE workspace_id=$2 AND user_id=$3`,
		role, workspaceID, userID)
	return mapPgError(err, "workspaceMember.updateRole")
}

func (r *WorkspaceMemberRepo) Remove(ctx context.Context, workspaceID, userID string) error {
	_, err := r.db.Exec(ctx, `
		DELETE FROM workspace_members WHERE workspace_id=$1 AND user_id=$2`,
		workspaceID, userID)
	return mapPgError(err, "workspaceMember.remove")
}
