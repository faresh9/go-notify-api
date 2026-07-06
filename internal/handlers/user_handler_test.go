package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/faresh9/go-notify-api/internal/models"
	"github.com/faresh9/go-notify-api/internal/store"
)

// fakeUserStore lets each test plug in only the behavior it needs via
// function fields, instead of a full hand-written struct per scenario.
type fakeUserStore struct {
	createFn  func(ctx context.Context, name, email string) (models.User, error)
	getByIDFn func(ctx context.Context, id string) (models.User, error)
}

func (f *fakeUserStore) Create(ctx context.Context, name, email string) (models.User, error) {
	return f.createFn(ctx, name, email)
}

func (f *fakeUserStore) GetByID(ctx context.Context, id string) (models.User, error) {
	return f.getByIDFn(ctx, id)
}

func TestUserHandler_Create(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		store      *fakeUserStore
		wantStatus int
	}{
		{
			name: "success",
			body: `{"name":"Ada","email":"ada@example.com"}`,
			store: &fakeUserStore{
				createFn: func(ctx context.Context, name, email string) (models.User, error) {
					return models.User{ID: "u1", Name: name, Email: email}, nil
				},
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "missing fields",
			body:       `{"name":""}`,
			store:      &fakeUserStore{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid json",
			body:       `not-json`,
			store:      &fakeUserStore{},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &UserHandler{Store: tt.store}
			req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(tt.body))
			rec := httptest.NewRecorder()

			h.Create(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d (body: %s)", rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}
}

func TestUserHandler_GetByID_NotFound(t *testing.T) {
	h := &UserHandler{
		Store: &fakeUserStore{
			getByIDFn: func(ctx context.Context, id string) (models.User, error) {
				return models.User{}, store.ErrNotFound
			},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/users/missing", nil)
	req.SetPathValue("id", "missing")
	rec := httptest.NewRecorder()

	h.GetByID(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestUserHandler_GetByID_Success(t *testing.T) {
	h := &UserHandler{
		Store: &fakeUserStore{
			getByIDFn: func(ctx context.Context, id string) (models.User, error) {
				return models.User{ID: id, Name: "Ada", Email: "ada@example.com"}, nil
			},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/users/u1", nil)
	req.SetPathValue("id", "u1")
	rec := httptest.NewRecorder()

	h.GetByID(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got models.User
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.ID != "u1" {
		t.Errorf("ID = %q, want u1", got.ID)
	}
}
