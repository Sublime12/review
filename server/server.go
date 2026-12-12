package server

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/Sublime12/local_code_review/git"
	"github.com/Sublime12/local_code_review/lsp"
)

type Server struct {
	repoRoot    string
	defaultRef  string
	defaultMode string
	store       *CommentStore
	agent       *AgentManager
	sessions    *SessionStore
	feedbackMu  sync.Mutex
	lspMu       sync.RWMutex
	lspManager  *lsp.Manager
	webFS       embed.FS
}

func NewServer(repoRoot string, webFS embed.FS, defaultRef ...string) *Server {
	ref := ""
	if len(defaultRef) > 0 {
		ref = defaultRef[0]
	}
	srv := &Server{
		repoRoot:   repoRoot,
		defaultRef: ref,
		store:      NewCommentStore(),
		agent:      NewAgentManager(repoRoot),
		lspManager: lsp.NewManager(repoRoot),
		webFS:      webFS,
	}
	srv.initSessions()
	srv.lspManager.WarmupAsync(nil)
	return srv
}

func (s *Server) getLSPManager() *lsp.Manager {
	s.lspMu.RLock()
	defer s.lspMu.RUnlock()
	return s.lspManager
}

func (s *Server) SetLSPManager(m *lsp.Manager) {
	s.lspMu.Lock()
	prev := s.lspManager
	s.lspManager = m
	s.lspMu.Unlock()
	if prev != nil {
		prev.Close()
	}
	if m != nil {
		m.WarmupAsync(nil)
	}
}

func (s *Server) Close() {
	if mgr := s.getLSPManager(); mgr != nil {
		mgr.Close()
	}
}

func (s *Server) SetDefaultMode(mode string) {
	s.defaultMode = mode
}

// Handler configures and returns the HTTP request multiplexer
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/status", s.handleStatus)
	mux.HandleFunc("/api/diff", s.handleDiff)
	mux.HandleFunc("/api/context", s.handleContext)
	mux.HandleFunc("/api/codebase/files", s.handleCodebaseFiles)
	mux.HandleFunc("/api/codebase/file", s.handleCodebaseFile)
	mux.HandleFunc("/api/comments", s.handleComments)
	mux.HandleFunc("/api/export", s.handleExport)
	mux.HandleFunc("/api/clear", s.handleClear)
	mux.HandleFunc("/api/config", s.handleConfig)
	mux.HandleFunc("/api/agent/config", s.handleAgentConfig)
	mux.HandleFunc("/api/agent/sessions", s.handleAgentSessions)
	mux.HandleFunc("/api/agent/messages", s.handleAgentMessages)
	mux.HandleFunc("/api/agent/send", s.handleAgentSend)
	mux.HandleFunc("/api/agent/ask", s.handleAgentAsk)
	mux.HandleFunc("/api/sessions", s.handleSessions)
	mux.HandleFunc("/api/sessions/activate", s.handleSessionActivate)
	mux.HandleFunc("/api/feedback", s.handleFeedback)
	mux.HandleFunc("/api/lsp/status", s.handleLSPStatus)
	mux.HandleFunc("/api/lsp/warmup", s.handleLSPWarmup)
	mux.HandleFunc("/api/lsp/hover", s.handleLSPHover)
	mux.HandleFunc("/api/lsp/definition", s.handleLSPDefinition)
	mux.HandleFunc("/api/lsp/type-definition", s.handleLSPTypeDefinition)

	subFS, err := fs.Sub(s.webFS, "web")
	if err != nil {
		subFS = s.webFS
	} else if _, statErr := fs.Stat(subFS, "index.html"); statErr != nil {
		subFS = s.webFS
	}
	fileServer := http.FileServer(http.FS(subFS))
	mux.Handle("/", fileServer)

	return mux
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	branch := git.GetCurrentBranch()
	projectName := ""
	if s.repoRoot != "" {
		base := filepath.Base(filepath.Clean(s.repoRoot))
		if base != "" && base != "." && base != string(filepath.Separator) {
			projectName = base
		}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"repoRoot":    s.repoRoot,
		"projectName": projectName,
		"branch":      branch,
		"ref":         s.defaultRef,
		"mode":        s.defaultMode,
	})
}

func (s *Server) handleDiff(w http.ResponseWriter, r *http.Request) {
	mode := r.URL.Query().Get("mode")
	ref := r.URL.Query().Get("ref")
	if ref == "" && !r.URL.Query().Has("ref") {
		ref = s.defaultRef
	}
	contextStr := r.URL.Query().Get("context")

	contextLines := 3
	if cVal, err := strconv.Atoi(contextStr); err == nil && cVal >= 0 {
		contextLines = cVal
	}

	diffText, err := git.GetDiff(mode, ref, contextLines)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	fileLines := git.GetDiffFileLines(s.repoRoot, diffText)
	if len(fileLines) > 0 {
		if mgr := s.getLSPManager(); mgr != nil {
			diffFiles := make([]string, 0, len(fileLines))
			for f := range fileLines {
				diffFiles = append(diffFiles, f)
			}
			mgr.WarmupAsync(diffFiles)
		}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"diff":      diffText,
		"mode":      mode,
		"ref":       ref,
		"context":   contextLines,
		"fileLines": fileLines,
	})
}

func (s *Server) handleContext(w http.ResponseWriter, r *http.Request) {
	filePath := r.URL.Query().Get("file")
	startStr := r.URL.Query().Get("start")
	endStr := r.URL.Query().Get("end")
	lineStr := r.URL.Query().Get("line")
	radiusStr := r.URL.Query().Get("radius")

	if filePath != "" && startStr == "" && endStr == "" && lineStr == "" {
		total, err := git.GetFileLineCount(s.repoRoot, filePath)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"file":       filePath,
			"totalLines": total,
		})
		return
	}

	if (startStr != "") != (endStr != "") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "both start and end are required"})
		return
	}

	if filePath != "" && startStr != "" && endStr != "" {
		startLine, err1 := strconv.Atoi(startStr)
		endLine, err2 := strconv.Atoi(endStr)
		if err1 != nil || err2 != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid start or end line number"})
			return
		}
		lines, total, err := git.GetLineRange(s.repoRoot, filePath, startLine, endLine)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"file":       filePath,
			"start":      startLine,
			"end":        endLine,
			"totalLines": total,
			"context":    lines,
		})
		return
	}

	if filePath == "" || lineStr == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "file and line are required"})
		return
	}

	line, err := strconv.Atoi(lineStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid line number"})
		return
	}

	radius := 2
	if rVal, err := strconv.Atoi(radiusStr); err == nil && rVal > 0 {
		radius = rVal
	}

	lines, err := git.GetLineContext(s.repoRoot, filePath, line, radius)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"file":    filePath,
		"line":    line,
		"context": lines,
	})
}

func (s *Server) handleComments(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		comments := s.store.List()
		writeJSON(w, http.StatusOK, comments)

	case http.MethodPost:
		var c Comment
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid comment body"})
			return
		}

		c.Text = strings.TrimSpace(c.Text)
		if c.Text == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "comment text is required"})
			return
		}
		if c.Line < 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "line must be >= 0"})
			return
		}
		if c.FilePath == "" {
			c.Line = 0
		}

		if c.FilePath != "" && c.Line > 0 && len(c.Snippet) == 0 {
			lines, _ := git.GetLineContext(s.repoRoot, c.FilePath, c.Line, 2)
			c.Snippet = lines
		}

		s.store.AddOrUpdate(&c)
		s.syncActiveSessionComments()
		writeJSON(w, http.StatusOK, c)

	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		if id == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id parameter required"})
			return
		}
		s.store.Delete(id)
		s.syncActiveSessionComments()
		writeJSON(w, http.StatusOK, map[string]bool{"success": true})

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		SaveToFile bool   `json:"saveToFile"`
		Filename   string `json:"filename"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	prompt := s.store.GeneratePrompt()

	if req.SaveToFile {
		err := s.store.SaveToFile(s.repoRoot, req.Filename)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"prompt": prompt,
		"count":  len(s.store.List()),
		"saved":  req.SaveToFile,
	})
}

func (s *Server) handleClear(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s.store.Clear()
	s.syncActiveSessionComments()
	writeJSON(w, http.StatusOK, map[string]bool{"success": true})
}

func (s *Server) handleCodebaseFiles(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	files, err := git.ListRepoFiles(s.repoRoot)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if files == nil {
		files = []string{}
	}
	if len(files) > 0 {
		if mgr := s.getLSPManager(); mgr != nil {
			mgr.WarmupAsync(files)
		}
	}
	fileLines, binaryFiles, totalLines := git.SummarizeRepoFiles(s.repoRoot, files)
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"files":       files,
		"fileLines":   fileLines,
		"binaryFiles": binaryFiles,
		"totalLines":  totalLines,
	})
}

func (s *Server) handleCodebaseFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	filePath := r.URL.Query().Get("path")
	if filePath == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "path parameter is required"})
		return
	}

	lines, isBinary, err := git.GetFileContent(s.repoRoot, filePath)
	if err != nil {
		status := http.StatusBadRequest
		if os.IsNotExist(err) {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	if lines == nil {
		lines = []git.CodeLine{}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"path":       filePath,
		"binary":     isBinary,
		"lines":      lines,
		"totalLines": len(lines),
	})
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
