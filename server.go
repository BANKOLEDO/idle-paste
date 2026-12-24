package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

const maxPasteBytes = 100_000

const (
	minTTLSeconds = 60
	maxTTLSeconds = 30 * 24 * 3600
)

type server struct {
	store     *store
	templates *template.Template
}

type createRequest struct {
	Body          string `json:"body"`
	TTLSeconds    int    `json:"ttl_seconds"`
	BurnAfterRead bool   `json:"burn_after_read"`
}

type pageData struct {
	ID        string
	Body      string
	State     string
	Reason    string
	ShareURL  string
	ExpiresAt string
	Remaining string
	Burn      bool
}

func newHandler(pastes *store, files fs.FS) (http.Handler, error) {
	templates, err := template.New("").Funcs(template.FuncMap{
		"remaining": formatRemaining,
	}).ParseFS(files, "web/*.html")
	if err != nil {
		return nil, fmt.Errorf("parse page templates: %w", err)
	}
	assets, err := fs.Sub(files, "web/assets")
	if err != nil {
		return nil, fmt.Errorf("open web assets: %w", err)
	}
	app := &server{store: pastes, templates: templates}

	mux := http.NewServeMux()
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServer(http.FS(assets))))
	mux.HandleFunc("GET /", app.landing)
	mux.HandleFunc("GET /docs", app.docs)
	mux.HandleFunc("GET /new", app.newPaste)
	mux.HandleFunc("GET /l/{id}", app.linkPaste)
	mux.HandleFunc("GET /p/{id}", app.readPaste)
	mux.HandleFunc("POST /api/pastes", app.createPaste)
	mux.HandleFunc("POST /api/pastes/{id}/heartbeat", app.heartbeat)
	mux.HandleFunc("GET /api/pastes/{id}/link", app.linkJSON)
	mux.HandleFunc("GET /api/pastes/{id}", app.readJSON)
	return securityHeaders(corsHeaders(mux)), nil
}

func corsHeaders(next http.Handler) http.Handler {
	allowed := os.Getenv("CORS_ORIGIN")
	if allowed == "" {
		allowed = "*"
	}
	origins := make(map[string]bool)
	for _, part := range strings.Split(allowed, ",") {
		if origin := strings.TrimSpace(part); origin != "" {
			origins[origin] = true
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origins["*"] {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		} else if origin != "" && origins[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Add("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self'; script-src 'self'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

func (s *server) landing(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	s.render(w, "index.html", pageData{})
}

func (s *server) docs(w http.ResponseWriter, _ *http.Request) {
	s.render(w, "docs.html", pageData{})
}

func (s *server) newPaste(w http.ResponseWriter, _ *http.Request) {
	s.render(w, "new.html", pageData{})
}

func (s *server) createPaste(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxPasteBytes*6+1024)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request createRequest
	if err := decoder.Decode(&request); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, "paste must be 100 KB or smaller", http.StatusRequestEntityTooLarge)
			return
		}
		writeError(w, "send a valid paste request", http.StatusBadRequest)
		return
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		writeError(w, "send one paste request", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(request.Body) == "" {
		writeError(w, "paste something first", http.StatusBadRequest)
		return
	}
	if len(request.Body) > maxPasteBytes {
		writeError(w, "paste must be 100 KB or smaller", http.StatusRequestEntityTooLarge)
		return
	}
	if request.TTLSeconds < minTTLSeconds || request.TTLSeconds > maxTTLSeconds {
		writeError(w, "choose an expiry between 1 minute and 30 days", http.StatusBadRequest)
		return
	}
	ttl := time.Duration(request.TTLSeconds) * time.Second
	id, err := s.store.create(request.Body, ttl, request.BurnAfterRead)
	if err != nil {
		log.Printf("create paste: %v", err)
		writeError(w, "could not save the paste", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(map[string]string{"url": "/l/" + id}); err != nil {
		log.Printf("write create response: %v", err)
	}
}

func (s *server) linkPaste(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	view, err := s.store.link(id)
	if errors.Is(err, errPasteNotFound) {
		s.render(w, "gone.html", pageData{
			ID:     id,
			State:  "gone",
			Reason: "this id never existed, or its 30-day stub already aged out and was deleted — either way there is no paste behind it. check the link for a truncated character.",
		})
		return
	}
	if err != nil {
		log.Printf("look up paste link %s: %v", id, err)
		http.Error(w, "could not open this link", http.StatusInternalServerError)
		return
	}
	if view.State == "expired" || view.State == "burnt" {
		s.render(w, "gone.html", pageData{ID: id, State: view.State, Reason: view.Reason})
		return
	}
	s.render(w, "link.html", pageData{
		ID:       id,
		ShareURL: "/p/" + id,
		Burn:     view.Burn,
	})
}

func (s *server) readPaste(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	view, err := s.store.open(id)
	if errors.Is(err, errPasteNotFound) {
		view = pasteView{ID: id, State: "gone", Reason: "this id never existed, or its 30-day stub already aged out and was deleted — either way there is no paste behind it. check the link for a truncated character."}
		s.render(w, "gone.html", pageData{ID: view.ID, State: view.State, Reason: view.Reason})
		return
	}
	if err != nil {
		log.Printf("open paste %s: %v", id, err)
		http.Error(w, "could not open this paste", http.StatusInternalServerError)
		return
	}
	if view.State == "expired" || view.State == "burnt" {
		s.render(w, "gone.html", pageData{ID: id, State: view.State, Reason: view.Reason})
		return
	}
	s.render(w, "read.html", pageData{
		ID:        id,
		Body:      view.Body,
		State:     view.State,
		ExpiresAt: view.ExpiresAt.Format(time.RFC3339),
		Remaining: formatRemaining(time.Until(view.ExpiresAt)),
		Burn:      view.Burn,
	})
}

func (s *server) heartbeat(w http.ResponseWriter, r *http.Request) {
	expiresAt, err := s.store.heartbeat(r.PathValue("id"))
	if errors.Is(err, errPasteNotFound) {
		writeError(w, "paste not found", http.StatusNotFound)
		return
	}
	if errors.Is(err, errPasteGone) {
		writeError(w, "this paste is gone", http.StatusGone)
		return
	}
	if err != nil {
		log.Printf("refresh paste: %v", err)
		writeError(w, "could not refresh paste", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{"expires_at": expiresAt.Format(time.RFC3339)}); err != nil {
		log.Printf("write heartbeat response: %v", err)
	}
}

func (s *server) linkJSON(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	view, err := s.store.link(id)
	if errors.Is(err, errPasteNotFound) {
		writeJSON(w, map[string]any{
			"state":  "gone",
			"reason": "this id never existed, or its 30-day stub already aged out and was deleted — either way there is no paste behind it. check the link for a truncated character.",
		})
		return
	}
	if err != nil {
		log.Printf("look up paste link %s: %v", id, err)
		writeError(w, "could not open this link", http.StatusInternalServerError)
		return
	}
	if view.State == "expired" || view.State == "burnt" {
		writeJSON(w, map[string]any{"state": view.State, "reason": view.Reason})
		return
	}
	writeJSON(w, map[string]any{
		"id":        id,
		"share_url": "/p/" + id,
		"state":     view.State,
		"burn":      view.Burn,
	})
}

func (s *server) readJSON(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	view, err := s.store.open(id)
	if errors.Is(err, errPasteNotFound) {
		writeJSON(w, map[string]any{
			"state":  "gone",
			"reason": "this id never existed, or its 30-day stub already aged out and was deleted — either way there is no paste behind it. check the link for a truncated character.",
		})
		return
	}
	if err != nil {
		log.Printf("open paste %s: %v", id, err)
		writeError(w, "could not open this paste", http.StatusInternalServerError)
		return
	}
	if view.State == "expired" || view.State == "burnt" {
		writeJSON(w, map[string]any{"state": view.State, "reason": view.Reason})
		return
	}
	writeJSON(w, map[string]any{
		"id":         id,
		"body":       view.Body,
		"state":      view.State,
		"expires_at": view.ExpiresAt.Format(time.RFC3339),
		"remaining":  formatRemaining(time.Until(view.ExpiresAt)),
		"burn":       view.Burn,
	})
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write JSON response: %v", err)
	}
}

func (s *server) render(w http.ResponseWriter, name string, data pageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := s.templates.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("render %s: %v", name, err)
		http.Error(w, "could not render page", http.StatusInternalServerError)
	}
}

func writeError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(map[string]string{"error": message}); err != nil {
		log.Printf("write API error: %v", err)
	}
}

func formatRemaining(duration time.Duration) string {
	if duration < time.Second {
		return "less than a minute"
	}
	minutes := int(duration.Round(time.Minute) / time.Minute)
	if minutes < 1 {
		minutes = 1
	}
	switch {
	case minutes < 60:
		return fmt.Sprintf("%dm", minutes)
	case minutes < 24*60:
		hours := minutes / 60
		if minutes%60 >= 30 {
			hours++
		}
		return fmt.Sprintf("%dh", hours)
	default:
		return "1d"
	}
}
