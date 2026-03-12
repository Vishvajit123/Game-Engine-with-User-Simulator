package api

import (
	"encoding/json"
	"log"
	"net/http"

	"game/engine"
	"game/model"
)

type Server struct {
	Engine *engine.GameEngine
}

func NewServer(e *engine.GameEngine) *Server {
	return &Server{Engine: e}
}

func (s *Server) SubmitHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var resp model.UserResponse
	if err := json.NewDecoder(r.Body).Decode(&resp); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	s.Engine.ResponseChan <- resp

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
}

func (s *Server) Start() {
	mux := http.NewServeMux()
	mux.HandleFunc("/submit", s.SubmitHandler)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
	})

	log.Println("API server listening on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
