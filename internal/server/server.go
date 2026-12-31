package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync/atomic"

	"github.com/gabbaserasyl123-dev/assignment2/internal/model"
	"github.com/gabbaserasyl123-dev/assignment2/internal/store"
)

type Server struct {
	store    *store.Store[string, string]
	requests atomic.Int64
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
	mux.HandleFunc("GET /data", s.listPairs)
	mux.HandleFunc("GET /data/{key}", s.getPair)
	mux.HandleFunc("DELETE /data/{key}", s.deletePair)
	return s.countRequests(mux)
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

func (s *Server) listPairs(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.Snapshot())
}

func (s *Server) getPair(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	value, ok := s.store.Get(key)
	if !ok {
		msg := fmt.Sprintf("key %s not found", key)
		writeJSON(w, http.StatusNotFound, model.ErrorResponse{Error: msg})
		return
	}
	writeJSON(w, http.StatusOK, model.Pair{Key: key, Value: value})
}

func (s *Server) deletePair(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if !s.store.Delete(key) {
		msg := fmt.Sprintf("key %s not found", key)
		writeJSON(w, http.StatusNotFound, model.ErrorResponse{Error: msg})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"deleted": key})
}

func (s *Server) countRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests.Add(1)
		next.ServeHTTP(w, r)
	})
}
