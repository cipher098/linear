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

// NotificationRepo implements port.NotificationRepository.
type NotificationRepo struct {
	db *pgxpool.Pool
}

func NewNotificationRepo(db *pgxpool.Pool) *NotificationRepo {
	return &NotificationRepo{db: db}
}

func (r *NotificationRepo) Create(ctx context.Context, n *entity.Notification) error {
	if n.ID == "" {
		n.ID = uuid.New().String()
	}
	n.CreatedAt = time.Now().UTC()
	_, err := r.db.Exec(ctx, `
		INSERT INTO notifications (id, user_id, actor_id, type, issue_id, comment_id, read_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		n.ID, n.UserID, n.ActorID, n.Type, n.IssueID, n.CommentID, n.ReadAt, n.CreatedAt,
	)
	return mapPgError(err, "notification.create")
}

func (r *NotificationRepo) GetByID(ctx context.Context, id string) (*entity.Notification, error) {
	n := &entity.Notification{}
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, actor_id, type, issue_id, comment_id, read_at, created_at
		FROM notifications WHERE id=$1`, id).
		Scan(&n.ID, &n.UserID, &n.ActorID, &n.Type, &n.IssueID, &n.CommentID, &n.ReadAt, &n.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, fmt.Errorf("notification.getByID: %w", err)
	}
	return n, nil
}

func (r *NotificationRepo) ListByUser(ctx context.Context, userID string, onlyUnread bool) ([]*entity.Notification, error) {
	query := `SELECT id, user_id, actor_id, type, issue_id, comment_id, read_at, created_at
		FROM notifications WHERE user_id=$1`
	if onlyUnread {
		query += ` AND read_at IS NULL`
	}
	query += ` ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("notification.listByUser: %w", err)
	}
	defer rows.Close()
	var items []*entity.Notification
	for rows.Next() {
		n := &entity.Notification{}
		if err := rows.Scan(&n.ID, &n.UserID, &n.ActorID, &n.Type, &n.IssueID, &n.CommentID, &n.ReadAt, &n.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, n)
	}
	return items, rows.Err()
}

func (r *NotificationRepo) MarkRead(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `UPDATE notifications SET read_at=$1 WHERE id=$2`, time.Now().UTC(), id)
	return mapPgError(err, "notification.markRead")
}

func (r *NotificationRepo) MarkAllRead(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `UPDATE notifications SET read_at=$1 WHERE user_id=$2 AND read_at IS NULL`, time.Now().UTC(), userID)
	return mapPgError(err, "notification.markAllRead")
}
