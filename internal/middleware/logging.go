package middleware

import (
	"log"
	"net/http"
	"time"
)

// Logging wraps a handler the same way an Express middleware wraps `next`:
// it runs code before and after delegating to the next handler in the chain.
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}
