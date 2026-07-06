package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"

	"github.com/faresh9/go-notify-api/internal/models"
)

type UserStore interface {
	Create(ctx context.Context, name, email string) (models.User, error)
	GetByID(ctx context.Context, id string) (models.User, error)
}

type PostgresUserStore struct {
	db *sql.DB
}

func NewPostgresUserStore(db *sql.DB) *PostgresUserStore {
	return &PostgresUserStore{db: db}
}

func (s *PostgresUserStore) Create(ctx context.Context, name, email string) (models.User, error) {
	const q = `
		INSERT INTO users (id, name, email)
		VALUES ($1, $2, $3)
		RETURNING id, name, email, created_at`

	var u models.User
	err := s.db.QueryRowContext(ctx, q, uuid.NewString(), name, email).
		Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)
	if err != nil {
		return models.User{}, err
	}
	return u, nil
}

func (s *PostgresUserStore) GetByID(ctx context.Context, id string) (models.User, error) {
	const q = `SELECT id, name, email, created_at FROM users WHERE id = $1`

	var u models.User
	err := s.db.QueryRowContext(ctx, q, id).Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return models.User{}, ErrNotFound
	}
	if err != nil {
		return models.User{}, err
	}
	return u, nil
}
