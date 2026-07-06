package provider

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNtfyProvider_Send_Success(t *testing.T) {
	var gotMethod, gotPath, gotTitle, gotBody string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotTitle = r.Header.Get("Title")
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	p := NewNtfyProvider(server.URL, "test-topic")
	err := p.Send(context.Background(), Notification{Title: "Hello", Message: "World"})
	if err != nil {
		t.Fatalf("Send returned error: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/test-topic" {
		t.Errorf("path = %q, want /test-topic", gotPath)
	}
	if gotTitle != "Hello" {
		t.Errorf("Title header = %q, want Hello", gotTitle)
	}
	if gotBody != "World" {
		t.Errorf("body = %q, want World", gotBody)
	}
}

func TestNtfyProvider_Send_ServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	p := NewNtfyProvider(server.URL, "test-topic")
	err := p.Send(context.Background(), Notification{Title: "Hello", Message: "World"})
	if err == nil {
		t.Fatal("expected error for 500 response, got nil")
	}
}

func TestNtfyProvider_Send_NoTopic(t *testing.T) {
	p := NewNtfyProvider("https://ntfy.sh", "")
	err := p.Send(context.Background(), Notification{Title: "Hello", Message: "World"})
	if err == nil {
		t.Fatal("expected error when topic is empty, got nil")
	}
}
