package handlers

import (
	"net/http"

	"github.com/faresh9/go-notify-api/internal/httputil"
)

func Health(w http.ResponseWriter, r *http.Request) {
	httputil.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
