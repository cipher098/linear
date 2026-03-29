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

// CommentRepo implements port.CommentRepository.
type CommentRepo struct {
	db *pgxpool.Pool
}

func NewCommentRepo(db *pgxpool.Pool) *CommentRepo {
	return &CommentRepo{db: db}
}

func (r *CommentRepo) Create(ctx context.Context, c *entity.Comment) error {
	if c.ID == "" {
		c.ID = uuid.New().String()
	}
	now := time.Now().UTC()
	c.CreatedAt = now
	c.UpdatedAt = now
	_, err := r.db.Exec(ctx, `
		INSERT INTO comments (id, issue_id, user_id, body, parent_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		c.ID, c.IssueID, c.UserID, c.Body, c.ParentID, c.CreatedAt, c.UpdatedAt,
	)
	return mapPgError(err, "comment.create")
}

func (r *CommentRepo) GetByID(ctx context.Context, id string) (*entity.Comment, error) {
	c := &entity.Comment{}
	err := r.db.QueryRow(ctx, `
		SELECT id, issue_id, user_id, body, parent_id, created_at, updated_at FROM comments WHERE id=$1`, id).
		Scan(&c.ID, &c.IssueID, &c.UserID, &c.Body, &c.ParentID, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, fmt.Errorf("comment.getByID: %w", err)
	}
	return c, nil
}

func (r *CommentRepo) ListByIssue(ctx context.Context, issueID string) ([]*entity.Comment, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, issue_id, user_id, body, parent_id, created_at, updated_at
		FROM comments WHERE issue_id=$1 ORDER BY created_at`, issueID)
	if err != nil {
		return nil, fmt.Errorf("comment.listByIssue: %w", err)
	}
	defer rows.Close()
	var comments []*entity.Comment
	for rows.Next() {
		c := &entity.Comment{}
		if err := rows.Scan(&c.ID, &c.IssueID, &c.UserID, &c.Body, &c.ParentID, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	return comments, rows.Err()
}

func (r *CommentRepo) Update(ctx context.Context, c *entity.Comment) error {
	c.UpdatedAt = time.Now().UTC()
	_, err := r.db.Exec(ctx, `UPDATE comments SET body=$1, updated_at=$2 WHERE id=$3`, c.Body, c.UpdatedAt, c.ID)
	return mapPgError(err, "comment.update")
}

func (r *CommentRepo) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM comments WHERE id=$1`, id)
	return mapPgError(err, "comment.delete")
}
