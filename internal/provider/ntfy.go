package provider

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"time"
)

// NtfyProvider sends push notifications through ntfy.sh (https://ntfy.sh),
// a free pub/sub push service: POSTing to https://ntfy.sh/<topic> delivers
// the message to anyone subscribed to that topic (via the ntfy app or a
// browser tab), no API key required.
type NtfyProvider struct {
	BaseURL string
	Topic   string
	Client  *http.Client
}

func NewNtfyProvider(baseURL, topic string) *NtfyProvider {
	return &NtfyProvider{
		BaseURL: baseURL,
		Topic:   topic,
		Client:  &http.Client{Timeout: 5 * time.Second},
	}
}

func (p *NtfyProvider) Send(ctx context.Context, n Notification) error {
	if p.Topic == "" {
		return fmt.Errorf("ntfy: no topic configured")
	}

	url := fmt.Sprintf("%s/%s", p.BaseURL, p.Topic)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBufferString(n.Message))
	if err != nil {
		return fmt.Errorf("ntfy: build request: %w", err)
	}
	req.Header.Set("Title", n.Title)
	req.Header.Set("Content-Type", "text/plain")

	resp, err := p.Client.Do(req)
	if err != nil {
		return fmt.Errorf("ntfy: send: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("ntfy: unexpected status %d", resp.StatusCode)
	}
	return nil
}
