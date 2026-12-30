package server

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gabbaserasyl123-dev/assignment2/internal/model"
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

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /data", s.createPair)
	return mux
}

func (s *Server) createPair(w http.ResponseWriter, r *http.Request) {
	var p model.Pair
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeJSON(w, http.StatusBadRequest, model.ErrorResponse{Error: "invalid JSON"})
		return
	}
	if p.Key == "" || p.Value == "" {
		writeJSON(w, http.StatusBadRequest, model.ErrorResponse{Error: "key and value are required"})
		return
	}
	s.store.Set(p.Key, p.Value)
	writeJSON(w, http.StatusCreated, p)
}
