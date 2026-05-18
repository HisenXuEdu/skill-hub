package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/hisen/skill-hub/internal/scanner"
)

// Server serves the web UI and REST API.
type Server struct {
	Scanner *scanner.Scanner
	Port    int
}

// New creates a Server.
func New(sc *scanner.Scanner, port int) *Server {
	return &Server{Scanner: sc, Port: port}
}

// Start registers routes and starts HTTP.
func (s *Server) Start() error {
	mux := http.NewServeMux()

	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/api/skills", s.handleSkills)
	mux.HandleFunc("/api/bindings", s.handleBindings)

	addr := fmt.Sprintf(":%d", s.Port)
	log.Printf("skill-hub listening on http://localhost%s", addr)
	return http.ListenAndServe(addr, mux)
}

// handleIndex serves the single-page HTML.
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, pageHTML)
}

// handleSkills returns all skills with bindings (GET /api/skills).
func (s *Server) handleSkills(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	skills, err := s.Scanner.Scan()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, skills)
}

// handleBindings handles DELETE /api/bindings?path=<symlink_path>.
func (s *Server) handleBindings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	symlinkPath := r.URL.Query().Get("path")
	if symlinkPath == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing 'path' parameter"})
		return
	}

	if err := s.Scanner.RemoveBinding(symlinkPath); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"ok": "binding removed"})
}

// writeJSON encodes v as JSON and writes it to the response.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		log.Printf("json encode error: %v", err)
	}
}
