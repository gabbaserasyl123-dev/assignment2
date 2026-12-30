package server

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gabbaserasyl123-dev/assignment2/internal/store"
)

type Server struct {
	store *store.Store[string, string]
}

func New(s *store.Store[string, string]) *Server {
	return &Server{store: s}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Println("write response:", err)
	}
}
