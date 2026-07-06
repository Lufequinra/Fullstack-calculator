// Package middleware contains cross-cutting HTTP middleware (CORS, logging).
package middleware

import "net/http"

// CORS allows the frontend (served from a different origin in development)
// to call the API. In production this should be tightened to a specific
// origin via environment configuration rather than "*".
func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
