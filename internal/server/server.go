package server

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"habittracker/internal/apierr"
	"habittracker/internal/habit"
	"habittracker/internal/store"
)

type Server struct {
	store        *store.Store
	staticFiles  fs.FS
	analyticsURL string
	httpClient   *http.Client
	mux          *http.ServeMux
}

func New(store *store.Store, staticFiles fs.FS, analyticsURL string) *Server {
	server := &Server{
		store:        store,
		staticFiles:  staticFiles,
		analyticsURL: strings.TrimRight(analyticsURL, "/"),
		httpClient:   &http.Client{Timeout: 4 * time.Second},
		mux:          http.NewServeMux(),
	}
	server.routes()
	return server
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.handleHealth)
	s.mux.HandleFunc("GET /api/habits", s.handleListHabits)
	s.mux.HandleFunc("POST /api/habits", s.handleCreateHabit)
	s.mux.HandleFunc("GET /api/summary", s.handleSummaryProxy)
	s.mux.HandleFunc("/api/habits/", s.handleHabitAction)
	s.mux.HandleFunc("/", s.handleStatic)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"service": "habits", "status": "ok"})
}

func (s *Server) handleListHabits(w http.ResponseWriter, r *http.Request) {
	day, err := dateFromQuery(r)
	if err != nil {
		writeError(w, apierr.BadRequest("invalid date"))
		return
	}
	writeJSON(w, http.StatusOK, s.store.ListHabits(day))
}

func (s *Server) handleCreateHabit(w http.ResponseWriter, r *http.Request) {
	var input habit.Habit
	if err := decodeJSON(r.Body, &input); err != nil {
		writeError(w, apierr.BadRequest("invalid request body"))
		return
	}
	item, err := s.store.CreateHabit(input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) handleSummaryProxy(w http.ResponseWriter, r *http.Request) {
	if s.analyticsURL == "" {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "analytics service is not configured"})
		return
	}

	target, err := url.Parse(s.analyticsURL + "/api/summary")
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "analytics service URL is invalid"})
		return
	}
	target.RawQuery = r.URL.RawQuery

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, target.String(), nil)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "analytics request failed"})
		return
	}
	resp, err := s.httpClient.Do(req)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "analytics service is unavailable"})
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	if _, err := io.Copy(w, resp.Body); err != nil {
		log.Printf("proxy analytics response: %v", err)
	}
}

func (s *Server) handleHabitAction(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/habits/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		writeError(w, apierr.NotFound("habit not found"))
		return
	}
	id := parts[0]

	switch {
	case r.Method == http.MethodPut && len(parts) == 1:
		s.handleUpdateHabit(w, r, id)
	case r.Method == http.MethodDelete && len(parts) == 1:
		s.handleDeleteHabit(w, id)
	case r.Method == http.MethodPost && len(parts) == 2 && parts[1] == "checkins":
		s.handleSetCheckin(w, r, id)
	default:
		writeError(w, apierr.NotFound("route not found"))
	}
}

func (s *Server) handleUpdateHabit(w http.ResponseWriter, r *http.Request, id string) {
	var input habit.Habit
	if err := decodeJSON(r.Body, &input); err != nil {
		writeError(w, apierr.BadRequest("invalid request body"))
		return
	}
	item, err := s.store.UpdateHabit(id, input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleDeleteHabit(w http.ResponseWriter, id string) {
	if err := s.store.DeleteHabit(id); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleSetCheckin(w http.ResponseWriter, r *http.Request, id string) {
	var input habit.Checkin
	if err := decodeJSON(r.Body, &input); err != nil {
		writeError(w, apierr.BadRequest("invalid request body"))
		return
	}
	item, err := s.store.SetCheckin(id, input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeError(w, apierr.NotFound("route not found"))
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/")
	if path == "" {
		path = "index.html"
	}
	http.ServeFileFS(w, r, s.staticFiles, "static/"+path)
}

func decodeJSON(body io.Reader, target any) error {
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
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

func writeError(w http.ResponseWriter, err error) {
	var appErr apierr.Error
	if errors.As(err, &appErr) {
		writeJSON(w, appErr.Status, map[string]string{"error": appErr.Message})
		return
	}
	log.Printf("internal error: %v", err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
}
