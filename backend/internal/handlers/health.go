package handlers

import "net/http"

// Health handles GET /api/health, used by Docker/orchestration health checks.
func Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
