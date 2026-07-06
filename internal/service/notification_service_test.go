package service

import (
	"context"
	"errors"
	"testing"

	"github.com/faresh9/go-notify-api/internal/models"
	"github.com/faresh9/go-notify-api/internal/provider"
)

// fakeNotificationStore and fakeProvider are hand-written test doubles.
// Because Go interfaces are satisfied implicitly, any struct with the
// right methods can stand in for the real thing -- no mocking framework
// or jest.mock()-style module interception required.
type fakeNotificationStore struct {
	created      models.Notification
	updatedID    string
	updatedTo    models.NotificationStatus
	updateStatus error
}

func (f *fakeNotificationStore) Create(ctx context.Context, userID, title, message string) (models.Notification, error) {
	f.created = models.Notification{
		ID: "notif-1", UserID: userID, Title: title, Message: message, Status: models.StatusPending,
	}
	return f.created, nil
}

func (f *fakeNotificationStore) GetByID(ctx context.Context, id string) (models.Notification, error) {
	return models.Notification{}, nil
}

func (f *fakeNotificationStore) ListByUser(ctx context.Context, userID string) ([]models.Notification, error) {
	return nil, nil
}

func (f *fakeNotificationStore) UpdateStatus(ctx context.Context, id string, status models.NotificationStatus) error {
	f.updatedID = id
	f.updatedTo = status
	return f.updateStatus
}

func (f *fakeNotificationStore) MarkRead(ctx context.Context, id string) error { return nil }

type fakeProvider struct {
	sendErr error
}

func (f *fakeProvider) Send(ctx context.Context, n provider.Notification) error {
	return f.sendErr
}

func TestCreateAndSend_MarksSentOnSuccess(t *testing.T) {
	store := &fakeNotificationStore{}
	svc := &NotificationService{Store: store, Provider: &fakeProvider{}}

	n, err := svc.CreateAndSend(context.Background(), "user-1", "Title", "Message")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n.Status != models.StatusSent {
		t.Errorf("status = %q, want %q", n.Status, models.StatusSent)
	}
	if store.updatedTo != models.StatusSent {
		t.Errorf("store was updated with status %q, want %q", store.updatedTo, models.StatusSent)
	}
}

func TestCreateAndSend_MarksFailedOnProviderError(t *testing.T) {
	store := &fakeNotificationStore{}
	svc := &NotificationService{Store: store, Provider: &fakeProvider{sendErr: errors.New("boom")}}

	n, err := svc.CreateAndSend(context.Background(), "user-1", "Title", "Message")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n.Status != models.StatusFailed {
		t.Errorf("status = %q, want %q", n.Status, models.StatusFailed)
	}
}

func TestCreateAndSend_PropagatesStoreCreateError(t *testing.T) {
	// A store that fails on Create should short-circuit before ever
	// calling the provider.
	svc := &NotificationService{
		Store:    &erroringCreateStore{},
		Provider: &fakeProvider{},
	}

	_, err := svc.CreateAndSend(context.Background(), "user-1", "Title", "Message")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

type erroringCreateStore struct{ fakeNotificationStore }

func (e *erroringCreateStore) Create(ctx context.Context, userID, title, message string) (models.Notification, error) {
	return models.Notification{}, errors.New("db down")
}
