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

// CycleRepo implements port.CycleRepository.
type CycleRepo struct {
	db *pgxpool.Pool
}

func NewCycleRepo(db *pgxpool.Pool) *CycleRepo {
	return &CycleRepo{db: db}
}

func (r *CycleRepo) Create(ctx context.Context, c *entity.Cycle) error {
	if c.ID == "" {
		c.ID = uuid.New().String()
	}
	now := time.Now().UTC()
	c.CreatedAt = now
	c.UpdatedAt = now
	_, err := r.db.Exec(ctx, `
		INSERT INTO cycles (id, team_id, number, name, description, start_date, end_date, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		c.ID, c.TeamID, c.Number, c.Name, c.Description, c.StartDate, c.EndDate, c.Status, c.CreatedAt, c.UpdatedAt,
	)
	return mapPgError(err, "cycle.create")
}

func (r *CycleRepo) GetByID(ctx context.Context, id string) (*entity.Cycle, error) {
	c := &entity.Cycle{}
	err := r.db.QueryRow(ctx, `
		SELECT id, team_id, number, name, COALESCE(description,''), start_date, end_date, status, created_at, updated_at
		FROM cycles WHERE id=$1`, id).
		Scan(&c.ID, &c.TeamID, &c.Number, &c.Name, &c.Description, &c.StartDate, &c.EndDate, &c.Status, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, fmt.Errorf("cycle.getByID: %w", err)
	}
	return c, nil
}

func (r *CycleRepo) ListByTeam(ctx context.Context, teamID string) ([]*entity.Cycle, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, team_id, number, name, COALESCE(description,''), start_date, end_date, status, created_at, updated_at
		FROM cycles WHERE team_id=$1 ORDER BY number DESC`, teamID)
	if err != nil {
		return nil, fmt.Errorf("cycle.listByTeam: %w", err)
	}
	defer rows.Close()
	var cycles []*entity.Cycle
	for rows.Next() {
		c := &entity.Cycle{}
		if err := rows.Scan(&c.ID, &c.TeamID, &c.Number, &c.Name, &c.Description, &c.StartDate, &c.EndDate, &c.Status, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		cycles = append(cycles, c)
	}
	return cycles, rows.Err()
}

func (r *CycleRepo) ListActiveByTeam(ctx context.Context, teamID string) ([]*entity.Cycle, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, team_id, number, name, COALESCE(description,''), start_date, end_date, status, created_at, updated_at
		FROM cycles WHERE team_id=$1 AND status='active'`, teamID)
	if err != nil {
		return nil, fmt.Errorf("cycle.listActiveByTeam: %w", err)
	}
	defer rows.Close()
	var cycles []*entity.Cycle
	for rows.Next() {
		c := &entity.Cycle{}
		if err := rows.Scan(&c.ID, &c.TeamID, &c.Number, &c.Name, &c.Description, &c.StartDate, &c.EndDate, &c.Status, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		cycles = append(cycles, c)
	}
	return cycles, rows.Err()
}

func (r *CycleRepo) Update(ctx context.Context, c *entity.Cycle) error {
	c.UpdatedAt = time.Now().UTC()
	_, err := r.db.Exec(ctx, `
		UPDATE cycles SET name=$1, description=$2, start_date=$3, end_date=$4, status=$5, updated_at=$6 WHERE id=$7`,
		c.Name, c.Description, c.StartDate, c.EndDate, c.Status, c.UpdatedAt, c.ID)
	return mapPgError(err, "cycle.update")
}

func (r *CycleRepo) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM cycles WHERE id=$1`, id)
	return mapPgError(err, "cycle.delete")
}

func (r *CycleRepo) HasOverlap(ctx context.Context, teamID string, start, end interface{}, excludeID string) (bool, error) {
	var count int
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM cycles
		WHERE team_id=$1
		  AND id != $2
		  AND status != 'completed'
		  AND (start_date, end_date) OVERLAPS ($3::date, $4::date)`,
		teamID, excludeID, start, end).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("cycle.hasOverlap: %w", err)
	}
	return count > 0, nil
}

func (r *CycleRepo) NextNumber(ctx context.Context, teamID string) (int, error) {
	var max int
	err := r.db.QueryRow(ctx, `SELECT COALESCE(MAX(number), 0) + 1 FROM cycles WHERE team_id=$1`, teamID).Scan(&max)
	if err != nil {
		return 0, fmt.Errorf("cycle.nextNumber: %w", err)
	}
	return max, nil
}

// CycleIssueRepo implements port.CycleIssueRepository.
type CycleIssueRepo struct {
	db *pgxpool.Pool
}

func NewCycleIssueRepo(db *pgxpool.Pool) *CycleIssueRepo {
	return &CycleIssueRepo{db: db}
}

func (r *CycleIssueRepo) Add(ctx context.Context, ci *entity.CycleIssue) error {
	ci.CreatedAt = time.Now().UTC()
	_, err := r.db.Exec(ctx, `
		INSERT INTO cycle_issues (cycle_id, issue_id, created_at) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
		ci.CycleID, ci.IssueID, ci.CreatedAt,
	)
	return mapPgError(err, "cycleIssue.add")
}

func (r *CycleIssueRepo) Remove(ctx context.Context, cycleID, issueID string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM cycle_issues WHERE cycle_id=$1 AND issue_id=$2`, cycleID, issueID)
	return mapPgError(err, "cycleIssue.remove")
}

func (r *CycleIssueRepo) ListByCycle(ctx context.Context, cycleID string) ([]*entity.CycleIssue, error) {
	rows, err := r.db.Query(ctx, `SELECT cycle_id, issue_id, created_at FROM cycle_issues WHERE cycle_id=$1`, cycleID)
	if err != nil {
		return nil, fmt.Errorf("cycleIssue.listByCycle: %w", err)
	}
	defer rows.Close()
	var items []*entity.CycleIssue
	for rows.Next() {
		ci := &entity.CycleIssue{}
		if err := rows.Scan(&ci.CycleID, &ci.IssueID, &ci.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, ci)
	}
	return items, rows.Err()
}

func (r *CycleIssueRepo) ListActiveCyclesForIssue(ctx context.Context, issueID string) ([]*entity.CycleIssue, error) {
	rows, err := r.db.Query(ctx, `
		SELECT ci.cycle_id, ci.issue_id, ci.created_at
		FROM cycle_issues ci
		INNER JOIN cycles c ON c.id = ci.cycle_id
		WHERE ci.issue_id=$1 AND c.status='active'`, issueID)
	if err != nil {
		return nil, fmt.Errorf("cycleIssue.listActiveCyclesForIssue: %w", err)
	}
	defer rows.Close()
	var items []*entity.CycleIssue
	for rows.Next() {
		ci := &entity.CycleIssue{}
		if err := rows.Scan(&ci.CycleID, &ci.IssueID, &ci.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, ci)
	}
	return items, rows.Err()
}
