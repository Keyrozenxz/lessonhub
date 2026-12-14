package http

import (
	"encoding/json"
	"net/http"

	"github.com/Keyrozenxz/lessonhub/internal/workspace"
)

type healthResponse struct {
	Status string `json:"status"`
}

func NewRouter(workspaceHandler *workspace.Handler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler)
	workspaceHandler.RegisterRoutes(mux)

	return mux
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(healthResponse{Status: "ok"})
}
