package middleware

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

const validAPIKey = "secretKey123"

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.Header.Get("X-API-Key")
		if apiKey != validAPIKey {
			w.Header().Set("Content-type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, `{"error": "unauthorized"}`)
			return
		}
		next.ServeHTTP(w, r)
	})
}
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		startTime := time.Now()

		log.Printf("%s %s started", r.Method, r.URL.Path)

		next.ServeHTTP(w, r)

		log.Printf("%s %s finished in %v", r.Method, r.URL.Path, time.Since(startTime))
	})
}
