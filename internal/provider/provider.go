package provider

import "context"

// Notification is the minimal payload a Provider needs to deliver a push
// notification. It is intentionally decoupled from models.Notification so
// providers never depend on storage/DB concerns.
type Notification struct {
	Title   string
	Message string
}

// Provider abstracts a third-party delivery channel (push, email, SMS, ...).
// Swapping providers (e.g. ntfy.sh -> Firebase Cloud Messaging) means adding
// a new implementation, not touching handlers or storage.
type Provider interface {
	Send(ctx context.Context, n Notification) error
}
