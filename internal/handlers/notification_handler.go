package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/faresh9/go-notify-api/internal/httputil"
	"github.com/faresh9/go-notify-api/internal/service"
	"github.com/faresh9/go-notify-api/internal/store"
)

type NotificationHandler struct {
	Service *service.NotificationService
	Store   store.NotificationStore
}

type createNotificationRequest struct {
	UserID  string `json:"user_id"`
	Title   string `json:"title"`
	Message string `json:"message"`
}

func (h *NotificationHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createNotificationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.UserID == "" || req.Title == "" || req.Message == "" {
		httputil.Error(w, http.StatusBadRequest, "user_id, title and message are required")
		return
	}

	n, err := h.Service.CreateAndSend(r.Context(), req.UserID, req.Title, req.Message)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "failed to create notification")
		return
	}
	httputil.JSON(w, http.StatusCreated, n)
}

func (h *NotificationHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	n, err := h.Store.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httputil.Error(w, http.StatusNotFound, "notification not found")
			return
		}
		httputil.Error(w, http.StatusInternalServerError, "failed to fetch notification")
		return
	}
	httputil.JSON(w, http.StatusOK, n)
}

func (h *NotificationHandler) ListByUser(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("id")

	list, err := h.Store.ListByUser(r.Context(), userID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "failed to list notifications")
		return
	}
	httputil.JSON(w, http.StatusOK, list)
}

func (h *NotificationHandler) MarkRead(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if err := h.Store.MarkRead(r.Context(), id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httputil.Error(w, http.StatusNotFound, "notification not found")
			return
		}
		httputil.Error(w, http.StatusInternalServerError, "failed to update notification")
		return
	}
	httputil.JSON(w, http.StatusOK, map[string]string{"status": "read"})
}
