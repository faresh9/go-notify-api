package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/faresh9/go-notify-api/internal/httputil"
	"github.com/faresh9/go-notify-api/internal/store"
)

type UserHandler struct {
	Store store.UserStore
}

type createUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Name == "" || req.Email == "" {
		httputil.Error(w, http.StatusBadRequest, "name and email are required")
		return
	}

	user, err := h.Store.Create(r.Context(), req.Name, req.Email)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "failed to create user")
		return
	}
	httputil.JSON(w, http.StatusCreated, user)
}

func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	user, err := h.Store.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httputil.Error(w, http.StatusNotFound, "user not found")
			return
		}
		httputil.Error(w, http.StatusInternalServerError, "failed to fetch user")
		return
	}
	httputil.JSON(w, http.StatusOK, user)
}
