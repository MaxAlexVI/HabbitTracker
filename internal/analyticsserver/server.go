package analyticsserver

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"habittracker/internal/analytics"
	"habittracker/internal/habit"
)

type Server struct {
	analytics *analytics.Service
	mux       *http.ServeMux
}

func New(service *analytics.Service) *Server {
	server := &Server{analytics: service, mux: http.NewServeMux()}
	server.routes()
	return server
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.handleHealth)
	s.mux.HandleFunc("GET /api/summary", s.handleSummary)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"service": "analytics", "status": "ok"})
}

func (s *Server) handleSummary(w http.ResponseWriter, r *http.Request) {
	day, err := dateFromQuery(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid date"})
		return
	}
	summary, err := s.analytics.Summary(r.Context(), day)
	if err != nil {
		log.Printf("build summary: %v", err)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "habits service is unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func dateFromQuery(r *http.Request) (time.Time, error) {
	value := strings.TrimSpace(r.URL.Query().Get("date"))
	if value == "" {
		return habit.Today(), nil
	}
	return habit.ParseDate(value)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("encode response: %v", err)
	}
}
