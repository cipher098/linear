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

// TeamRepo implements port.TeamRepository.
type TeamRepo struct {
	db *pgxpool.Pool
}

func NewTeamRepo(db *pgxpool.Pool) *TeamRepo {
	return &TeamRepo{db: db}
}

func (r *TeamRepo) Create(ctx context.Context, t *entity.Team) error {
	if t.ID == "" {
		t.ID = uuid.New().String()
	}
	now := time.Now().UTC()
	t.CreatedAt = now
	t.UpdatedAt = now
	_, err := r.db.Exec(ctx, `
		INSERT INTO teams (id, workspace_id, name, identifier, description, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		t.ID, t.WorkspaceID, t.Name, t.Identifier, t.Description, t.CreatedAt, t.UpdatedAt,
	)
	return mapPgError(err, "team.create")
}

func (r *TeamRepo) GetByID(ctx context.Context, id string) (*entity.Team, error) {
	t := &entity.Team{}
	err := r.db.QueryRow(ctx, `
		SELECT id, workspace_id, name, identifier, COALESCE(description,''), created_at, updated_at
		FROM teams WHERE id=$1`, id).
		Scan(&t.ID, &t.WorkspaceID, &t.Name, &t.Identifier, &t.Description, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, fmt.Errorf("team.getByID: %w", err)
	}
	return t, nil
}

func (r *TeamRepo) GetByIdentifier(ctx context.Context, workspaceID, identifier string) (*entity.Team, error) {
	t := &entity.Team{}
	err := r.db.QueryRow(ctx, `
		SELECT id, workspace_id, name, identifier, COALESCE(description,''), created_at, updated_at
		FROM teams WHERE workspace_id=$1 AND identifier=$2`, workspaceID, identifier).
		Scan(&t.ID, &t.WorkspaceID, &t.Name, &t.Identifier, &t.Description, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, fmt.Errorf("team.getByIdentifier: %w", err)
	}
	return t, nil
}

func (r *TeamRepo) ListByWorkspace(ctx context.Context, workspaceID string) ([]*entity.Team, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, workspace_id, name, identifier, COALESCE(description,''), created_at, updated_at
		FROM teams WHERE workspace_id=$1 ORDER BY name`, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("team.listByWorkspace: %w", err)
	}
	defer rows.Close()
	var teams []*entity.Team
	for rows.Next() {
		t := &entity.Team{}
		if err := rows.Scan(&t.ID, &t.WorkspaceID, &t.Name, &t.Identifier, &t.Description, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		teams = append(teams, t)
	}
	return teams, rows.Err()
}

func (r *TeamRepo) Update(ctx context.Context, t *entity.Team) error {
	t.UpdatedAt = time.Now().UTC()
	_, err := r.db.Exec(ctx, `
		UPDATE teams SET name=$1, description=$2, updated_at=$3 WHERE id=$4`,
		t.Name, t.Description, t.UpdatedAt, t.ID)
	return mapPgError(err, "team.update")
}

func (r *TeamRepo) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM teams WHERE id=$1`, id)
	return mapPgError(err, "team.delete")
}

// TeamMemberRepo implements port.TeamMemberRepository.
type TeamMemberRepo struct {
	db *pgxpool.Pool
}

func NewTeamMemberRepo(db *pgxpool.Pool) *TeamMemberRepo {
	return &TeamMemberRepo{db: db}
}

func (r *TeamMemberRepo) Add(ctx context.Context, m *entity.TeamMember) error {
	m.CreatedAt = time.Now().UTC()
	_, err := r.db.Exec(ctx, `
		INSERT INTO team_members (team_id, user_id, role, created_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (team_id, user_id) DO UPDATE SET role = EXCLUDED.role`,
		m.TeamID, m.UserID, m.Role, m.CreatedAt,
	)
	return mapPgError(err, "teamMember.add")
}

func (r *TeamMemberRepo) Get(ctx context.Context, teamID, userID string) (*entity.TeamMember, error) {
	m := &entity.TeamMember{}
	err := r.db.QueryRow(ctx, `
		SELECT team_id, user_id, role, created_at
		FROM team_members WHERE team_id=$1 AND user_id=$2`, teamID, userID).
		Scan(&m.TeamID, &m.UserID, &m.Role, &m.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, fmt.Errorf("teamMember.get: %w", err)
	}
	return m, nil
}

func (r *TeamMemberRepo) List(ctx context.Context, teamID string) ([]*entity.TeamMember, error) {
	rows, err := r.db.Query(ctx, `
		SELECT team_id, user_id, role, created_at
		FROM team_members WHERE team_id=$1 ORDER BY created_at`, teamID)
	if err != nil {
		return nil, fmt.Errorf("teamMember.list: %w", err)
	}
	defer rows.Close()
	var members []*entity.TeamMember
	for rows.Next() {
		m := &entity.TeamMember{}
		if err := rows.Scan(&m.TeamID, &m.UserID, &m.Role, &m.CreatedAt); err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, rows.Err()
}

func (r *TeamMemberRepo) Remove(ctx context.Context, teamID, userID string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM team_members WHERE team_id=$1 AND user_id=$2`, teamID, userID)
	return mapPgError(err, "teamMember.remove")
}
