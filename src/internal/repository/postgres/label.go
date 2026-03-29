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

// LabelRepo implements port.LabelRepository.
type LabelRepo struct {
	db *pgxpool.Pool
}

func NewLabelRepo(db *pgxpool.Pool) *LabelRepo {
	return &LabelRepo{db: db}
}

func (r *LabelRepo) Create(ctx context.Context, l *entity.Label) error {
	if l.ID == "" {
		l.ID = uuid.New().String()
	}
	l.CreatedAt = time.Now().UTC()
	_, err := r.db.Exec(ctx, `
		INSERT INTO labels (id, workspace_id, name, color, created_at)
		VALUES ($1, $2, $3, $4, $5)`,
		l.ID, l.WorkspaceID, l.Name, l.Color, l.CreatedAt,
	)
	return mapPgError(err, "label.create")
}

func (r *LabelRepo) GetByID(ctx context.Context, id string) (*entity.Label, error) {
	l := &entity.Label{}
	err := r.db.QueryRow(ctx, `
		SELECT id, workspace_id, name, color, created_at FROM labels WHERE id=$1`, id).
		Scan(&l.ID, &l.WorkspaceID, &l.Name, &l.Color, &l.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, fmt.Errorf("label.getByID: %w", err)
	}
	return l, nil
}

func (r *LabelRepo) ListByWorkspace(ctx context.Context, workspaceID string) ([]*entity.Label, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, workspace_id, name, color, created_at FROM labels WHERE workspace_id=$1 ORDER BY name`, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("label.listByWorkspace: %w", err)
	}
	defer rows.Close()
	var labels []*entity.Label
	for rows.Next() {
		l := &entity.Label{}
		if err := rows.Scan(&l.ID, &l.WorkspaceID, &l.Name, &l.Color, &l.CreatedAt); err != nil {
			return nil, err
		}
		labels = append(labels, l)
	}
	return labels, rows.Err()
}

func (r *LabelRepo) Update(ctx context.Context, l *entity.Label) error {
	_, err := r.db.Exec(ctx, `UPDATE labels SET name=$1, color=$2 WHERE id=$3`, l.Name, l.Color, l.ID)
	return mapPgError(err, "label.update")
}

func (r *LabelRepo) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM labels WHERE id=$1`, id)
	return mapPgError(err, "label.delete")
}
