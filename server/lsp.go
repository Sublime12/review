package server

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

type lspPositionRequest struct {
	File      string `json:"file"`
	Line      int    `json:"line"`
	Character int    `json:"character"`
}

func (s *Server) handleLSPStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, s.lspManager.Status())
}

func (s *Server) handleLSPHover(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeLSPPositionRequest(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	resp, err := s.lspManager.Hover(ctx, req.File, req.Line, req.Character)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleLSPDefinition(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeLSPPositionRequest(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	resp, err := s.lspManager.Definition(ctx, req.File, req.Line, req.Character)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleLSPTypeDefinition(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeLSPPositionRequest(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	resp, err := s.lspManager.TypeDefinition(ctx, req.File, req.Line, req.Character)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func decodeLSPPositionRequest(w http.ResponseWriter, r *http.Request) (lspPositionRequest, bool) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return lspPositionRequest{}, false
	}
	var req lspPositionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return lspPositionRequest{}, false
	}
	req.File = strings.TrimSpace(req.File)
	if req.File == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "file is required"})
		return lspPositionRequest{}, false
	}
	if req.Line < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "line must be >= 1"})
		return lspPositionRequest{}, false
	}
	if req.Character < 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "character must be >= 0"})
		return lspPositionRequest{}, false
	}
	return req, true
}
