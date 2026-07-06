package handlers

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/faresh9/go-notify-api/internal/models"
	"github.com/faresh9/go-notify-api/internal/provider"
	"github.com/faresh9/go-notify-api/internal/service"
	"github.com/faresh9/go-notify-api/internal/store"
)

type fakeNotifStore struct {
	createFn       func(ctx context.Context, userID, title, message string) (models.Notification, error)
	getByIDFn      func(ctx context.Context, id string) (models.Notification, error)
	listByUserFn   func(ctx context.Context, userID string) ([]models.Notification, error)
	updateStatusFn func(ctx context.Context, id string, status models.NotificationStatus) error
	markReadFn     func(ctx context.Context, id string) error
}

func (f *fakeNotifStore) Create(ctx context.Context, userID, title, message string) (models.Notification, error) {
	return f.createFn(ctx, userID, title, message)
}
func (f *fakeNotifStore) GetByID(ctx context.Context, id string) (models.Notification, error) {
	return f.getByIDFn(ctx, id)
}
func (f *fakeNotifStore) ListByUser(ctx context.Context, userID string) ([]models.Notification, error) {
	return f.listByUserFn(ctx, userID)
}
func (f *fakeNotifStore) UpdateStatus(ctx context.Context, id string, status models.NotificationStatus) error {
	return f.updateStatusFn(ctx, id, status)
}
func (f *fakeNotifStore) MarkRead(ctx context.Context, id string) error {
	return f.markReadFn(ctx, id)
}

type fakeSendProvider struct{ err error }

func (f *fakeSendProvider) Send(ctx context.Context, n provider.Notification) error { return f.err }

func TestNotificationHandler_Create(t *testing.T) {
	fakeStore := &fakeNotifStore{
		createFn: func(ctx context.Context, userID, title, message string) (models.Notification, error) {
			return models.Notification{ID: "n1", UserID: userID, Title: title, Message: message, Status: models.StatusPending}, nil
		},
		updateStatusFn: func(ctx context.Context, id string, status models.NotificationStatus) error {
			return nil
		},
	}
	h := &NotificationHandler{
		Service: &service.NotificationService{Store: fakeStore, Provider: &fakeSendProvider{}},
		Store:   fakeStore,
	}

	body := `{"user_id":"u1","title":"Hi","message":"there"}`
	req := httptest.NewRequest(http.MethodPost, "/notifications", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusCreated, rec.Body.String())
	}
}

func TestNotificationHandler_Create_MissingFields(t *testing.T) {
	h := &NotificationHandler{Store: &fakeNotifStore{}}

	req := httptest.NewRequest(http.MethodPost, "/notifications", bytes.NewBufferString(`{"user_id":"u1"}`))
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestNotificationHandler_MarkRead_NotFound(t *testing.T) {
	h := &NotificationHandler{
		Store: &fakeNotifStore{
			markReadFn: func(ctx context.Context, id string) error { return store.ErrNotFound },
		},
	}

	req := httptest.NewRequest(http.MethodPatch, "/notifications/missing/read", nil)
	req.SetPathValue("id", "missing")
	rec := httptest.NewRecorder()

	h.MarkRead(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestNotificationHandler_ListByUser(t *testing.T) {
	h := &NotificationHandler{
		Store: &fakeNotifStore{
			listByUserFn: func(ctx context.Context, userID string) ([]models.Notification, error) {
				return []models.Notification{{ID: "n1", UserID: userID}}, nil
			},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/users/u1/notifications", nil)
	req.SetPathValue("id", "u1")
	rec := httptest.NewRecorder()

	h.ListByUser(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}
