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

// MilestoneRepo implements port.MilestoneRepository.
type MilestoneRepo struct {
	db *pgxpool.Pool
}

func NewMilestoneRepo(db *pgxpool.Pool) *MilestoneRepo {
	return &MilestoneRepo{db: db}
}

func (r *MilestoneRepo) Create(ctx context.Context, m *entity.Milestone) error {
	if m.ID == "" {
		m.ID = uuid.New().String()
	}
	now := time.Now().UTC()
	m.CreatedAt = now
	m.UpdatedAt = now
	_, err := r.db.Exec(ctx, `
		INSERT INTO milestones (id, project_id, name, description, due_date, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		m.ID, m.ProjectID, m.Name, m.Description, m.DueDate, m.Status, m.CreatedAt, m.UpdatedAt,
	)
	return mapPgError(err, "milestone.create")
}

func (r *MilestoneRepo) GetByID(ctx context.Context, id string) (*entity.Milestone, error) {
	m := &entity.Milestone{}
	err := r.db.QueryRow(ctx, `
		SELECT id, project_id, name, COALESCE(description,''), due_date, status, created_at, updated_at
		FROM milestones WHERE id=$1`, id).
		Scan(&m.ID, &m.ProjectID, &m.Name, &m.Description, &m.DueDate, &m.Status, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, fmt.Errorf("milestone.getByID: %w", err)
	}
	return m, nil
}

func (r *MilestoneRepo) ListByProject(ctx context.Context, projectID string) ([]*entity.Milestone, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, project_id, name, COALESCE(description,''), due_date, status, created_at, updated_at
		FROM milestones WHERE project_id=$1 ORDER BY created_at`, projectID)
	if err != nil {
		return nil, fmt.Errorf("milestone.listByProject: %w", err)
	}
	defer rows.Close()
	var items []*entity.Milestone
	for rows.Next() {
		m := &entity.Milestone{}
		if err := rows.Scan(&m.ID, &m.ProjectID, &m.Name, &m.Description, &m.DueDate, &m.Status, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, m)
	}
	return items, rows.Err()
}

func (r *MilestoneRepo) Update(ctx context.Context, m *entity.Milestone) error {
	m.UpdatedAt = time.Now().UTC()
	_, err := r.db.Exec(ctx, `
		UPDATE milestones SET name=$1, description=$2, due_date=$3, status=$4, updated_at=$5 WHERE id=$6`,
		m.Name, m.Description, m.DueDate, m.Status, m.UpdatedAt, m.ID)
	return mapPgError(err, "milestone.update")
}

func (r *MilestoneRepo) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM milestones WHERE id=$1`, id)
	return mapPgError(err, "milestone.delete")
}
