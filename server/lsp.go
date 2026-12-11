package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Sublime12/local_code_review/lsp"
)

type lspPositionRequest struct {
	File      string `json:"file"`
	Line      int    `json:"line"`
	Character int    `json:"character"`
}

type lspWarmupRequest struct {
	Files []string `json:"files,omitempty"`
}

func (s *Server) handleLSPStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	mgr := s.getLSPManager()
	if mgr == nil {
		writeJSON(w, http.StatusOK, lsp.StatusResponse{Servers: []lsp.ServerStatus{}})
		return
	}
	writeJSON(w, http.StatusOK, mgr.Status())
}

func (s *Server) handleLSPWarmup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req lspWarmupRequest
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
			return
		}
	}
	mgr := s.getLSPManager()
	if mgr == nil {
		writeJSON(w, http.StatusOK, lsp.StatusResponse{Servers: []lsp.ServerStatus{}})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	mgr.Warmup(ctx, req.Files)
	writeJSON(w, http.StatusOK, mgr.Status())
}

func (s *Server) handleLSPHover(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeLSPPositionRequest(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	mgr := s.getLSPManager()
	resp, err := mgr.Hover(ctx, req.File, req.Line, req.Character)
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

	mgr := s.getLSPManager()
	resp, err := mgr.Definition(ctx, req.File, req.Line, req.Character)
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

	mgr := s.getLSPManager()
	resp, err := mgr.TypeDefinition(ctx, req.File, req.Line, req.Character)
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
