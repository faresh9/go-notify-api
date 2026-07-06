package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/faresh9/go-notify-api/internal/models"
)

type NotificationStore interface {
	Create(ctx context.Context, userID, title, message string) (models.Notification, error)
	GetByID(ctx context.Context, id string) (models.Notification, error)
	ListByUser(ctx context.Context, userID string) ([]models.Notification, error)
	UpdateStatus(ctx context.Context, id string, status models.NotificationStatus) error
	MarkRead(ctx context.Context, id string) error
}

type PostgresNotificationStore struct {
	db *sql.DB
}

func NewPostgresNotificationStore(db *sql.DB) *PostgresNotificationStore {
	return &PostgresNotificationStore{db: db}
}

func (s *PostgresNotificationStore) Create(ctx context.Context, userID, title, message string) (models.Notification, error) {
	const q = `
		INSERT INTO notifications (id, user_id, title, message, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, user_id, title, message, status, read_at, created_at`

	var n models.Notification
	err := s.db.QueryRowContext(ctx, q, uuid.NewString(), userID, title, message, models.StatusPending).
		Scan(&n.ID, &n.UserID, &n.Title, &n.Message, &n.Status, &n.ReadAt, &n.CreatedAt)
	if err != nil {
		return models.Notification{}, err
	}
	return n, nil
}

func (s *PostgresNotificationStore) GetByID(ctx context.Context, id string) (models.Notification, error) {
	const q = `SELECT id, user_id, title, message, status, read_at, created_at FROM notifications WHERE id = $1`

	var n models.Notification
	err := s.db.QueryRowContext(ctx, q, id).
		Scan(&n.ID, &n.UserID, &n.Title, &n.Message, &n.Status, &n.ReadAt, &n.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Notification{}, ErrNotFound
	}
	if err != nil {
		return models.Notification{}, err
	}
	return n, nil
}

func (s *PostgresNotificationStore) ListByUser(ctx context.Context, userID string) ([]models.Notification, error) {
	const q = `
		SELECT id, user_id, title, message, status, read_at, created_at
		FROM notifications
		WHERE user_id = $1
		ORDER BY created_at DESC`

	rows, err := s.db.QueryContext(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.Notification{}
	for rows.Next() {
		var n models.Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.Title, &n.Message, &n.Status, &n.ReadAt, &n.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, n)
	}
	return list, rows.Err()
}

func (s *PostgresNotificationStore) UpdateStatus(ctx context.Context, id string, status models.NotificationStatus) error {
	const q = `UPDATE notifications SET status = $1 WHERE id = $2`
	res, err := s.db.ExecContext(ctx, q, status, id)
	if err != nil {
		return err
	}
	return checkRowsAffected(res)
}

func (s *PostgresNotificationStore) MarkRead(ctx context.Context, id string) error {
	const q = `UPDATE notifications SET read_at = $1 WHERE id = $2`
	res, err := s.db.ExecContext(ctx, q, time.Now(), id)
	if err != nil {
		return err
	}
	return checkRowsAffected(res)
}

func checkRowsAffected(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
