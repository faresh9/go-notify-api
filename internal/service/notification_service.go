package service

import (
	"context"

	"github.com/faresh9/go-notify-api/internal/models"
	"github.com/faresh9/go-notify-api/internal/provider"
	"github.com/faresh9/go-notify-api/internal/store"
)

// NotificationService owns the business rule that ties persistence to
// delivery: every notification is written to the DB first (so it exists
// even if delivery fails), then handed to the Provider, then its status
// is updated to reflect what actually happened.
//
// In production this send step would go through a queue (as our BullMQ
// setup at work does) so a slow/down provider can't block the request or
// get lost on a crash. It's kept synchronous here to keep the demo's
// moving parts to a minimum.
type NotificationService struct {
	Store    store.NotificationStore
	Provider provider.Provider
}

func (s *NotificationService) CreateAndSend(ctx context.Context, userID, title, message string) (models.Notification, error) {
	n, err := s.Store.Create(ctx, userID, title, message)
	if err != nil {
		return models.Notification{}, err
	}

	status := models.StatusSent
	if err := s.Provider.Send(ctx, provider.Notification{Title: title, Message: message}); err != nil {
		status = models.StatusFailed
	}

	if err := s.Store.UpdateStatus(ctx, n.ID, status); err != nil {
		return models.Notification{}, err
	}

	n.Status = status
	return n, nil
}
