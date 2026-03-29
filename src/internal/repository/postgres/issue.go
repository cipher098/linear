package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gothi/linear/src/internal/domain/apperror"
	"github.com/gothi/linear/src/internal/domain/entity"
	"github.com/gothi/linear/src/internal/domain/port"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// IssueRepo implements port.IssueRepository.
type IssueRepo struct {
	db *pgxpool.Pool
}

func NewIssueRepo(db *pgxpool.Pool) *IssueRepo {
	return &IssueRepo{db: db}
}

func (r *IssueRepo) Create(ctx context.Context, i *entity.Issue) error {
	if i.ID == "" {
		i.ID = uuid.New().String()
	}
	now := time.Now().UTC()
	i.CreatedAt = now
	i.UpdatedAt = now
	// sequence_number and identifier are set by DB trigger
	_, err := r.db.Exec(ctx, `
		INSERT INTO issues (id, team_id, project_id, milestone_id, parent_id, title, description, status, priority, assignee_id, creator_id, estimate, due_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`,
		i.ID, i.TeamID, i.ProjectID, i.MilestoneID, i.ParentID,
		i.Title, i.Description, i.Status, i.Priority,
		i.AssigneeID, i.CreatorID, i.Estimate, i.DueDate,
		i.CreatedAt, i.UpdatedAt,
	)
	if err != nil {
		return mapPgError(err, "issue.create")
	}
	// reload to get trigger-set fields
	return r.db.QueryRow(ctx, `SELECT sequence_number, identifier FROM issues WHERE id=$1`, i.ID).
		Scan(&i.SequenceNumber, &i.Identifier)
}

func scanIssue(row interface {
	Scan(dest ...interface{}) error
}) (*entity.Issue, error) {
	i := &entity.Issue{}
	err := row.Scan(
		&i.ID, &i.TeamID, &i.ProjectID, &i.MilestoneID, &i.ParentID,
		&i.Identifier, &i.SequenceNumber,
		&i.Title, &i.Description, &i.Status, &i.Priority,
		&i.AssigneeID, &i.CreatorID, &i.Estimate, &i.DueDate,
		&i.CreatedAt, &i.UpdatedAt,
	)
	return i, err
}

const issueSelectCols = `id, team_id, project_id, milestone_id, parent_id, identifier, sequence_number,
	title, COALESCE(description,''), status, priority, assignee_id, creator_id, estimate, due_date, created_at, updated_at`

func (r *IssueRepo) GetByID(ctx context.Context, id string) (*entity.Issue, error) {
	row := r.db.QueryRow(ctx, `SELECT `+issueSelectCols+` FROM issues WHERE id=$1`, id)
	i, err := scanIssue(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, fmt.Errorf("issue.getByID: %w", err)
	}
	return i, nil
}

func (r *IssueRepo) ListByTeam(ctx context.Context, teamID string, filter port.IssueFilter) ([]*entity.Issue, int, error) {
	where := []string{"team_id = $1"}
	args := []interface{}{teamID}
	idx := 2

	if filter.Status != "" {
		where = append(where, fmt.Sprintf("status = $%d", idx))
		args = append(args, filter.Status)
		idx++
	}
	if filter.Priority != nil {
		where = append(where, fmt.Sprintf("priority = $%d", idx))
		args = append(args, *filter.Priority)
		idx++
	}
	if filter.Assignee != "" {
		where = append(where, fmt.Sprintf("assignee_id = $%d", idx))
		args = append(args, filter.Assignee)
		idx++
	}
	if filter.Project != "" {
		where = append(where, fmt.Sprintf("project_id = $%d", idx))
		args = append(args, filter.Project)
		idx++
	}
	if filter.Label != "" {
		where = append(where, fmt.Sprintf("id IN (SELECT issue_id FROM issue_labels WHERE label_id = $%d)", idx))
		args = append(args, filter.Label)
		idx++
	}
	if filter.Cycle != "" {
		where = append(where, fmt.Sprintf("id IN (SELECT issue_id FROM cycle_issues WHERE cycle_id = $%d)", idx))
		args = append(args, filter.Cycle)
		idx++
	}

	whereStr := strings.Join(where, " AND ")
	countQuery := `SELECT COUNT(*) FROM issues WHERE ` + whereStr
	var total int
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("issue.listByTeam count: %w", err)
	}

	limit := filter.Limit
	if limit == 0 {
		limit = 20
	}
	page := filter.Page
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * limit

	listArgs := append(args, limit, offset)
	query := fmt.Sprintf(`SELECT %s FROM issues WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		issueSelectCols, whereStr, idx, idx+1)

	rows, err := r.db.Query(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("issue.listByTeam: %w", err)
	}
	defer rows.Close()

	var issues []*entity.Issue
	for rows.Next() {
		i, err := scanIssue(rows)
		if err != nil {
			return nil, 0, err
		}
		issues = append(issues, i)
	}
	return issues, total, rows.Err()
}

func (r *IssueRepo) ListSubIssues(ctx context.Context, parentID string) ([]*entity.Issue, error) {
	rows, err := r.db.Query(ctx, `SELECT `+issueSelectCols+` FROM issues WHERE parent_id=$1 ORDER BY sequence_number`, parentID)
	if err != nil {
		return nil, fmt.Errorf("issue.listSubIssues: %w", err)
	}
	defer rows.Close()
	var issues []*entity.Issue
	for rows.Next() {
		i, err := scanIssue(rows)
		if err != nil {
			return nil, err
		}
		issues = append(issues, i)
	}
	return issues, rows.Err()
}

func (r *IssueRepo) Update(ctx context.Context, i *entity.Issue) error {
	i.UpdatedAt = time.Now().UTC()
	_, err := r.db.Exec(ctx, `
		UPDATE issues SET title=$1, description=$2, status=$3, priority=$4, assignee_id=$5,
		project_id=$6, milestone_id=$7, estimate=$8, due_date=$9, updated_at=$10 WHERE id=$11`,
		i.Title, i.Description, i.Status, i.Priority, i.AssigneeID,
		i.ProjectID, i.MilestoneID, i.Estimate, i.DueDate, i.UpdatedAt, i.ID)
	return mapPgError(err, "issue.update")
}

func (r *IssueRepo) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM issues WHERE id=$1`, id)
	return mapPgError(err, "issue.delete")
}

// IssueLabelRepo implements port.IssueLabelRepository.
type IssueLabelRepo struct {
	db *pgxpool.Pool
}

func NewIssueLabelRepo(db *pgxpool.Pool) *IssueLabelRepo {
	return &IssueLabelRepo{db: db}
}

func (r *IssueLabelRepo) Add(ctx context.Context, il *entity.IssueLabel) error {
	_, err := r.db.Exec(ctx, `INSERT INTO issue_labels (issue_id, label_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		il.IssueID, il.LabelID)
	return mapPgError(err, "issueLabel.add")
}

func (r *IssueLabelRepo) Remove(ctx context.Context, issueID, labelID string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM issue_labels WHERE issue_id=$1 AND label_id=$2`, issueID, labelID)
	return mapPgError(err, "issueLabel.remove")
}

func (r *IssueLabelRepo) ListByIssue(ctx context.Context, issueID string) ([]*entity.IssueLabel, error) {
	rows, err := r.db.Query(ctx, `SELECT issue_id, label_id FROM issue_labels WHERE issue_id=$1`, issueID)
	if err != nil {
		return nil, fmt.Errorf("issueLabel.listByIssue: %w", err)
	}
	defer rows.Close()
	var items []*entity.IssueLabel
	for rows.Next() {
		il := &entity.IssueLabel{}
		if err := rows.Scan(&il.IssueID, &il.LabelID); err != nil {
			return nil, err
		}
		items = append(items, il)
	}
	return items, rows.Err()
}

// IssueRelationRepo implements port.IssueRelationRepository.
type IssueRelationRepo struct {
	db *pgxpool.Pool
}

func NewIssueRelationRepo(db *pgxpool.Pool) *IssueRelationRepo {
	return &IssueRelationRepo{db: db}
}

func (r *IssueRelationRepo) Create(ctx context.Context, rel *entity.IssueRelation) error {
	if rel.ID == "" {
		rel.ID = uuid.New().String()
	}
	_, err := r.db.Exec(ctx, `
		INSERT INTO issue_relations (id, issue_id, related_issue_id, type) VALUES ($1, $2, $3, $4)`,
		rel.ID, rel.IssueID, rel.RelatedIssueID, rel.Type)
	return mapPgError(err, "issueRelation.create")
}

func (r *IssueRelationRepo) ListByIssue(ctx context.Context, issueID string) ([]*entity.IssueRelation, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, issue_id, related_issue_id, type FROM issue_relations
		WHERE issue_id=$1 OR related_issue_id=$1`, issueID)
	if err != nil {
		return nil, fmt.Errorf("issueRelation.listByIssue: %w", err)
	}
	defer rows.Close()
	var items []*entity.IssueRelation
	for rows.Next() {
		rel := &entity.IssueRelation{}
		if err := rows.Scan(&rel.ID, &rel.IssueID, &rel.RelatedIssueID, &rel.Type); err != nil {
			return nil, err
		}
		items = append(items, rel)
	}
	return items, rows.Err()
}

func (r *IssueRelationRepo) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM issue_relations WHERE id=$1`, id)
	return mapPgError(err, "issueRelation.delete")
}
