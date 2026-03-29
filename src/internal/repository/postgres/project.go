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

// ProjectRepo implements port.ProjectRepository.
type ProjectRepo struct {
	db *pgxpool.Pool
}

func NewProjectRepo(db *pgxpool.Pool) *ProjectRepo {
	return &ProjectRepo{db: db}
}

func (r *ProjectRepo) Create(ctx context.Context, p *entity.Project) error {
	if p.ID == "" {
		p.ID = uuid.New().String()
	}
	now := time.Now().UTC()
	p.CreatedAt = now
	p.UpdatedAt = now
	_, err := r.db.Exec(ctx, `
		INSERT INTO projects (id, workspace_id, team_id, name, description, status, lead_id, target_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		p.ID, p.WorkspaceID, p.TeamID, p.Name, p.Description, p.Status, p.LeadID, p.TargetDate, p.CreatedAt, p.UpdatedAt,
	)
	return mapPgError(err, "project.create")
}

func (r *ProjectRepo) GetByID(ctx context.Context, id string) (*entity.Project, error) {
	p := &entity.Project{}
	err := r.db.QueryRow(ctx, `
		SELECT id, workspace_id, team_id, name, COALESCE(description,''), status, lead_id, target_date, created_at, updated_at
		FROM projects WHERE id=$1`, id).
		Scan(&p.ID, &p.WorkspaceID, &p.TeamID, &p.Name, &p.Description, &p.Status, &p.LeadID, &p.TargetDate, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, fmt.Errorf("project.getByID: %w", err)
	}
	return p, nil
}

func (r *ProjectRepo) ListByWorkspace(ctx context.Context, workspaceID string) ([]*entity.Project, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, workspace_id, team_id, name, COALESCE(description,''), status, lead_id, target_date, created_at, updated_at
		FROM projects WHERE workspace_id=$1 ORDER BY created_at DESC`, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("project.listByWorkspace: %w", err)
	}
	defer rows.Close()
	var projects []*entity.Project
	for rows.Next() {
		p := &entity.Project{}
		if err := rows.Scan(&p.ID, &p.WorkspaceID, &p.TeamID, &p.Name, &p.Description, &p.Status, &p.LeadID, &p.TargetDate, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}
	return projects, rows.Err()
}

func (r *ProjectRepo) Update(ctx context.Context, p *entity.Project) error {
	p.UpdatedAt = time.Now().UTC()
	_, err := r.db.Exec(ctx, `
		UPDATE projects SET name=$1, description=$2, status=$3, lead_id=$4, target_date=$5, updated_at=$6 WHERE id=$7`,
		p.Name, p.Description, p.Status, p.LeadID, p.TargetDate, p.UpdatedAt, p.ID)
	return mapPgError(err, "project.update")
}

func (r *ProjectRepo) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM projects WHERE id=$1`, id)
	return mapPgError(err, "project.delete")
}

// ProjectMemberRepo implements port.ProjectMemberRepository.
type ProjectMemberRepo struct {
	db *pgxpool.Pool
}

func NewProjectMemberRepo(db *pgxpool.Pool) *ProjectMemberRepo {
	return &ProjectMemberRepo{db: db}
}

func (r *ProjectMemberRepo) Add(ctx context.Context, m *entity.ProjectMember) error {
	m.CreatedAt = time.Now().UTC()
	_, err := r.db.Exec(ctx, `
		INSERT INTO project_members (project_id, user_id, created_at) VALUES ($1, $2, $3)
		ON CONFLICT DO NOTHING`,
		m.ProjectID, m.UserID, m.CreatedAt,
	)
	return mapPgError(err, "projectMember.add")
}

func (r *ProjectMemberRepo) List(ctx context.Context, projectID string) ([]*entity.ProjectMember, error) {
	rows, err := r.db.Query(ctx, `
		SELECT project_id, user_id, created_at FROM project_members WHERE project_id=$1`, projectID)
	if err != nil {
		return nil, fmt.Errorf("projectMember.list: %w", err)
	}
	defer rows.Close()
	var members []*entity.ProjectMember
	for rows.Next() {
		m := &entity.ProjectMember{}
		if err := rows.Scan(&m.ProjectID, &m.UserID, &m.CreatedAt); err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, rows.Err()
}

func (r *ProjectMemberRepo) Remove(ctx context.Context, projectID, userID string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM project_members WHERE project_id=$1 AND user_id=$2`, projectID, userID)
	return mapPgError(err, "projectMember.remove")
}
