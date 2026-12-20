package http_server

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"configcheck/internal/analyzer"
	"configcheck/internal/config"
	"configcheck/internal/model"
)

const maxBodyBytes = 10 << 20

type Server struct {
	analyzer *analyzer.Analyzer
}

func New(a *analyzer.Analyzer) *Server {
	return &Server{analyzer: a}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/check", s.handleCheck)
	mux.HandleFunc("/health", s.handleHealth)
	return mux
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok"}`))
}

func (s *Server) handleCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "read error: "+err.Error(), http.StatusBadRequest)
		return
	}

	if len(bytes.TrimSpace(data)) == 0 {
		http.Error(w, "empty body", http.StatusBadRequest)
		return
	}

	root, err := config.ParseAuto(data)
	if err != nil {
		http.Error(w, "parse error: "+err.Error(), http.StatusBadRequest)
		return
	}

	problems := s.analyzer.Analyze(root)
	if problems == nil {
		problems = []model.Problem{}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(problems)
}
