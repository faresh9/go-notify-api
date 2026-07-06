//go:build integration

// Integration tests only compile/run with `go test -tags=integration`.
// They hit a real Postgres instance (see docker-compose.yml / CI workflow)
// to verify the SQL itself, not just the Go around it.
package store

import (
	"context"
	"database/sql"
	"os"
	"testing"

	"github.com/faresh9/go-notify-api/internal/database"
	"github.com/faresh9/go-notify-api/internal/models"
)

func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://notify:notify@localhost:5433/notifydb?sslmode=disable"
	}

	db, err := database.Connect(dsn)
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	if err := database.Migrate(context.Background(), db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	t.Cleanup(func() {
		db.Exec("TRUNCATE notifications, users CASCADE")
		db.Close()
	})

	return db
}

func TestPostgresUserStore_CreateAndGet(t *testing.T) {
	db := setupTestDB(t)
	s := NewPostgresUserStore(db)
	ctx := context.Background()

	created, err := s.Create(ctx, "Ada Lovelace", "ada@example.com")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expected generated ID, got empty string")
	}

	fetched, err := s.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if fetched.Email != "ada@example.com" {
		t.Errorf("Email = %q, want ada@example.com", fetched.Email)
	}
}

func TestPostgresUserStore_GetByID_NotFound(t *testing.T) {
	db := setupTestDB(t)
	s := NewPostgresUserStore(db)

	_, err := s.GetByID(context.Background(), "00000000-0000-0000-0000-000000000000")
	if err != ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestPostgresUserStore_Create_DuplicateEmail(t *testing.T) {
	db := setupTestDB(t)
	s := NewPostgresUserStore(db)
	ctx := context.Background()

	if _, err := s.Create(ctx, "Ada", "dup@example.com"); err != nil {
		t.Fatalf("first Create: %v", err)
	}
	if _, err := s.Create(ctx, "Ada Again", "dup@example.com"); err == nil {
		t.Fatal("expected unique constraint violation, got nil error")
	}
}

func TestPostgresNotificationStore_FullLifecycle(t *testing.T) {
	db := setupTestDB(t)
	users := NewPostgresUserStore(db)
	notifs := NewPostgresNotificationStore(db)
	ctx := context.Background()

	user, err := users.Create(ctx, "Grace Hopper", "grace@example.com")
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	n, err := notifs.Create(ctx, user.ID, "Welcome", "Hello Grace")
	if err != nil {
		t.Fatalf("create notification: %v", err)
	}
	if n.Status != models.StatusPending {
		t.Errorf("initial status = %q, want pending", n.Status)
	}

	if err := notifs.UpdateStatus(ctx, n.ID, models.StatusSent); err != nil {
		t.Fatalf("UpdateStatus: %v", err)
	}

	updated, err := notifs.GetByID(ctx, n.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if updated.Status != models.StatusSent {
		t.Errorf("status after update = %q, want sent", updated.Status)
	}

	if err := notifs.MarkRead(ctx, n.ID); err != nil {
		t.Fatalf("MarkRead: %v", err)
	}
	read, err := notifs.GetByID(ctx, n.ID)
	if err != nil {
		t.Fatalf("GetByID after MarkRead: %v", err)
	}
	if read.ReadAt == nil {
		t.Error("expected ReadAt to be set after MarkRead")
	}

	list, err := notifs.ListByUser(ctx, user.ID)
	if err != nil {
		t.Fatalf("ListByUser: %v", err)
	}
	if len(list) != 1 {
		t.Errorf("ListByUser returned %d items, want 1", len(list))
	}
}

func TestPostgresNotificationStore_MarkRead_NotFound(t *testing.T) {
	db := setupTestDB(t)
	notifs := NewPostgresNotificationStore(db)

	err := notifs.MarkRead(context.Background(), "00000000-0000-0000-0000-000000000000")
	if err != ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}
