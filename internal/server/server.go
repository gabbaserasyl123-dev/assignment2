package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/gabbaserasyl123-dev/assignment2/internal/model"
	"github.com/gabbaserasyl123-dev/assignment2/internal/store"
)

type Server struct {
	store    *store.Store[string, string]
	requests atomic.Int64
	started  time.Time
}

func New(s *store.Store[string, string]) *Server {
	return &Server{store: s, started: time.Now()}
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
	mux.HandleFunc("GET /stats", s.getStats)
	mux.HandleFunc("/data", methodNotAllowed)
	mux.HandleFunc("/data/{key}", methodNotAllowed)
	mux.HandleFunc("/stats", methodNotAllowed)
	mux.HandleFunc("/", notFound)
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

func (s *Server) Stats() model.Stats {
	return model.Stats{
		Requests:      s.requests.Load(),
		Keys:          len(s.store.Snapshot()),
		UptimeSeconds: int(time.Since(s.started).Seconds()),
	}
}

func (s *Server) getStats(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.Stats())
}

func methodNotAllowed(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusMethodNotAllowed, model.ErrorResponse{Error: "method not allowed"})
}

func notFound(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotFound, model.ErrorResponse{Error: "not found"})
}
