package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Sublime12/local_code_review/git"
)

const SessionsFileName = "sessions.json"

var (
	errSessionNotFound  = errors.New("session not found")
	errSessionWrongRepo = errors.New("cannot activate session from another repository")
	sessionIDCounter    uint64
)

type Session struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	RepoRoot    string    `json:"repoRoot"`
	Branch      string    `json:"branch"`
	Ref         string    `json:"ref"`
	Mode        string    `json:"mode"`
	Comments    []Comment `json:"comments"`
	ViewedFiles []string  `json:"viewedFiles"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type SessionView struct {
	Session
	IsCurrentRepo bool   `json:"isCurrentRepo"`
	ProjectName   string `json:"projectName"`
}

type sessionsFileData struct {
	Version      int               `json:"version"`
	ActiveByRepo map[string]string `json:"activeByRepo"`
	Sessions     []Session         `json:"sessions"`
}

type SessionStore struct {
	mu           sync.RWMutex
	filePath     string
	activeByRepo map[string]string
	sessions     map[string]Session
}

func SessionsFilePath() (string, error) {
	baseDir := os.Getenv("REVIEW_CONFIG_DIR")
	if baseDir == "" {
		var err error
		baseDir, err = os.UserConfigDir()
		if err != nil {
			return "", err
		}
	}
	return filepath.Join(baseDir, ConfigAppDirName, SessionsFileName), nil
}

func NewSessionStore(filePath string) *SessionStore {
	store := &SessionStore{
		filePath:     filePath,
		activeByRepo: make(map[string]string),
		sessions:     make(map[string]Session),
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	store.loadFromDiskLocked()
	return store
}

func normalizeRepoRoot(repoRoot string) string {
	trimmed := strings.TrimSpace(repoRoot)
	if trimmed == "" {
		return ""
	}
	return filepath.Clean(trimmed)
}

func generateSessionID() string {
	seq := atomic.AddUint64(&sessionIDCounter, 1)
	return fmt.Sprintf("sess-%d-%d", time.Now().UnixNano(), seq)
}

func normalizeViewedFiles(files []string) []string {
	if len(files) == 0 {
		return []string{}
	}
	seen := make(map[string]struct{}, len(files))
	result := make([]string, 0, len(files))
	for _, f := range files {
		if f == "" {
			continue
		}
		if _, ok := seen[f]; ok {
			continue
		}
		seen[f] = struct{}{}
		result = append(result, f)
	}
	sort.Strings(result)
	return result
}

func cloneSession(s Session) Session {
	comments := make([]Comment, len(s.Comments))
	for i, c := range s.Comments {
		if len(c.Snippet) > 0 {
			snippetCopy := make([]git.CodeLine, len(c.Snippet))
			copy(snippetCopy, c.Snippet)
			c.Snippet = snippetCopy
		}
		comments[i] = c
	}
	s.Comments = comments
	s.ViewedFiles = normalizeViewedFiles(s.ViewedFiles)
	return s
}

func makeSessionView(s Session, currentRepoRoot string) SessionView {
	normCurrent := normalizeRepoRoot(currentRepoRoot)
	normSession := normalizeRepoRoot(s.RepoRoot)
	projectName := filepath.Base(normSession)
	if projectName == "" || projectName == "." || projectName == string(filepath.Separator) {
		projectName = normSession
	}
	return SessionView{
		Session:       cloneSession(s),
		IsCurrentRepo: normCurrent != "" && normSession == normCurrent,
		ProjectName:   projectName,
	}
}

func (st *SessionStore) loadFromDiskLocked() {
	if st.filePath == "" {
		return
	}
	data, err := os.ReadFile(st.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			st.activeByRepo = make(map[string]string)
			st.sessions = make(map[string]Session)
		}
		return
	}

	var parsed sessionsFileData
	if err := json.Unmarshal(data, &parsed); err != nil {
		return
	}

	sessions := make(map[string]Session, len(parsed.Sessions))
	for _, s := range parsed.Sessions {
		if s.ID == "" {
			continue
		}
		s.RepoRoot = normalizeRepoRoot(s.RepoRoot)
		sessions[s.ID] = cloneSession(s)
	}

	activeByRepo := make(map[string]string, len(parsed.ActiveByRepo))
	for repo, id := range parsed.ActiveByRepo {
		normRepo := normalizeRepoRoot(repo)
		if _, exists := sessions[id]; exists && normRepo != "" {
			activeByRepo[normRepo] = id
		}
	}

	st.sessions = sessions
	st.activeByRepo = activeByRepo
}

func (st *SessionStore) saveToDiskLocked() error {
	if st.filePath == "" {
		return nil
	}
	dir := filepath.Dir(st.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	list := st.sortedSessionsLocked("")
	payload := sessionsFileData{
		Version:      1,
		ActiveByRepo: st.activeByRepo,
		Sessions:     list,
	}

	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmpFile, err := os.CreateTemp(dir, "sessions-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()
	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		_ = os.Remove(tmpPath)
		return err
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	if err := os.Chmod(tmpPath, 0644); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, st.filePath); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

func (st *SessionStore) sortedSessionsLocked(repoFilter string) []Session {
	normFilter := normalizeRepoRoot(repoFilter)
	list := make([]Session, 0, len(st.sessions))
	for _, s := range st.sessions {
		if normFilter != "" && normalizeRepoRoot(s.RepoRoot) != normFilter {
			continue
		}
		list = append(list, cloneSession(s))
	}
	sort.Slice(list, func(i, j int) bool {
		if !list[i].UpdatedAt.Equal(list[j].UpdatedAt) {
			return list[i].UpdatedAt.After(list[j].UpdatedAt)
		}
		if !list[i].CreatedAt.Equal(list[j].CreatedAt) {
			return list[i].CreatedAt.After(list[j].CreatedAt)
		}
		return list[i].ID < list[j].ID
	})
	return list
}

func (st *SessionStore) ensureActiveForRepoLocked(repoRoot, branch, ref, mode string) (Session, bool) {
	normRepo := normalizeRepoRoot(repoRoot)
	if activeID, ok := st.activeByRepo[normRepo]; ok {
		if sess, exists := st.sessions[activeID]; exists && normalizeRepoRoot(sess.RepoRoot) == normRepo {
			return cloneSession(sess), false
		}
	}

	repoSessions := st.sortedSessionsLocked(normRepo)
	if len(repoSessions) > 0 {
		chosen := repoSessions[0]
		st.activeByRepo[normRepo] = chosen.ID
		return cloneSession(chosen), true
	}

	now := time.Now()
	sess := Session{
		ID:          generateSessionID(),
		Name:        "Default",
		RepoRoot:    normRepo,
		Branch:      branch,
		Ref:         ref,
		Mode:        mode,
		Comments:    []Comment{},
		ViewedFiles: []string{},
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	st.sessions[sess.ID] = cloneSession(sess)
	st.activeByRepo[normRepo] = sess.ID
	return cloneSession(sess), true
}

func (st *SessionStore) EnsureActiveForRepo(repoRoot, branch, ref, mode string) (Session, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.loadFromDiskLocked()
	sess, changed := st.ensureActiveForRepoLocked(repoRoot, branch, ref, mode)
	if changed {
		if err := st.saveToDiskLocked(); err != nil {
			return sess, err
		}
	}
	return sess, nil
}

func (st *SessionStore) ActiveID(repoRoot string) string {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.loadFromDiskLocked()
	return st.activeByRepo[normalizeRepoRoot(repoRoot)]
}

func (st *SessionStore) List(repoFilter string) []Session {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.loadFromDiskLocked()
	return st.sortedSessionsLocked(repoFilter)
}

func (st *SessionStore) Create(repoRoot, name, branch, ref, mode string, activate bool) (Session, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.loadFromDiskLocked()

	normRepo := normalizeRepoRoot(repoRoot)
	trimmedName := strings.TrimSpace(name)
	if trimmedName == "" {
		existing := st.sortedSessionsLocked(normRepo)
		trimmedName = fmt.Sprintf("Session %d", len(existing)+1)
	}

	now := time.Now()
	sess := Session{
		ID:          generateSessionID(),
		Name:        trimmedName,
		RepoRoot:    normRepo,
		Branch:      branch,
		Ref:         ref,
		Mode:        mode,
		Comments:    []Comment{},
		ViewedFiles: []string{},
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	st.sessions[sess.ID] = cloneSession(sess)
	if activate || st.activeByRepo[normRepo] == "" {
		st.activeByRepo[normRepo] = sess.ID
	}
	if err := st.saveToDiskLocked(); err != nil {
		return Session{}, err
	}
	return cloneSession(sess), nil
}

type SessionUpdate struct {
	Name        *string
	Branch      *string
	Ref         *string
	Mode        *string
	Comments    *[]Comment
	ViewedFiles *[]string
}

func (st *SessionStore) Update(id string, patch SessionUpdate) (Session, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.loadFromDiskLocked()

	sess, ok := st.sessions[id]
	if !ok {
		return Session{}, errSessionNotFound
	}
	if patch.Name != nil {
		trimmed := strings.TrimSpace(*patch.Name)
		if trimmed != "" {
			sess.Name = trimmed
		}
	}
	if patch.Branch != nil && *patch.Branch != "" {
		sess.Branch = *patch.Branch
	}
	if patch.Ref != nil {
		sess.Ref = *patch.Ref
	}
	if patch.Mode != nil {
		sess.Mode = *patch.Mode
	}
	if patch.Comments != nil {
		sess.Comments = *patch.Comments
	}
	if patch.ViewedFiles != nil {
		sess.ViewedFiles = normalizeViewedFiles(*patch.ViewedFiles)
	}
	sess.UpdatedAt = time.Now()
	st.sessions[id] = cloneSession(sess)

	if err := st.saveToDiskLocked(); err != nil {
		return Session{}, err
	}
	return cloneSession(sess), nil
}

func (st *SessionStore) SyncCommentsForRepo(repoRoot, branch, ref, mode string, comments []Comment) error {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.loadFromDiskLocked()

	sess, _ := st.ensureActiveForRepoLocked(repoRoot, branch, ref, mode)
	sess.Comments = comments
	if branch != "" {
		sess.Branch = branch
	}
	sess.UpdatedAt = time.Now()
	st.sessions[sess.ID] = cloneSession(sess)
	return st.saveToDiskLocked()
}

func (st *SessionStore) Activate(repoRoot, id string) (Session, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.loadFromDiskLocked()

	sess, ok := st.sessions[id]
	if !ok {
		return Session{}, errSessionNotFound
	}
	normRepo := normalizeRepoRoot(repoRoot)
	if normalizeRepoRoot(sess.RepoRoot) != normRepo {
		return Session{}, errSessionWrongRepo
	}

	st.activeByRepo[normRepo] = sess.ID
	if err := st.saveToDiskLocked(); err != nil {
		return Session{}, err
	}
	return cloneSession(sess), nil
}

func (st *SessionStore) Delete(repoRoot, id, branch, ref, mode string) (Session, bool, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.loadFromDiskLocked()

	sess, ok := st.sessions[id]
	if !ok {
		return Session{}, false, errSessionNotFound
	}

	normRepo := normalizeRepoRoot(repoRoot)
	sessRepo := normalizeRepoRoot(sess.RepoRoot)
	wasActiveForCurrentRepo := sessRepo == normRepo && st.activeByRepo[normRepo] == id

	delete(st.sessions, id)
	if st.activeByRepo[sessRepo] == id {
		delete(st.activeByRepo, sessRepo)
	}

	var active Session
	if wasActiveForCurrentRepo {
		active, _ = st.ensureActiveForRepoLocked(normRepo, branch, ref, mode)
	} else if activeID, exists := st.activeByRepo[normRepo]; exists {
		if current, found := st.sessions[activeID]; found {
			active = cloneSession(current)
		}
	}

	if err := st.saveToDiskLocked(); err != nil {
		return Session{}, wasActiveForCurrentRepo, err
	}
	return active, wasActiveForCurrentRepo, nil
}

func (s *Server) initSessions() {
	path, err := SessionsFilePath()
	if err != nil {
		s.sessions = NewSessionStore("")
		return
	}
	s.sessions = NewSessionStore(path)
	branch := git.GetCurrentBranch()
	sess, err := s.sessions.EnsureActiveForRepo(s.repoRoot, branch, s.defaultRef, s.defaultMode)
	if err == nil && len(sess.Comments) > 0 {
		s.store.ReplaceAll(sess.Comments)
	}
}

func (s *Server) syncActiveSessionComments() {
	if s.sessions == nil {
		return
	}
	branch := git.GetCurrentBranch()
	_ = s.sessions.SyncCommentsForRepo(s.repoRoot, branch, s.defaultRef, s.defaultMode, s.store.List())
}

type sessionUpsertRequest struct {
	ID          string    `json:"id,omitempty"`
	Name        string    `json:"name,omitempty"`
	Ref         *string   `json:"ref,omitempty"`
	Mode        *string   `json:"mode,omitempty"`
	ViewedFiles *[]string `json:"viewedFiles,omitempty"`
	Activate    *bool     `json:"activate,omitempty"`
}

func (s *Server) handleSessions(w http.ResponseWriter, r *http.Request) {
	if s.sessions == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "session store not initialized"})
		return
	}

	switch r.Method {
	case http.MethodGet:
		branch := git.GetCurrentBranch()
		active, _ := s.sessions.EnsureActiveForRepo(s.repoRoot, branch, s.defaultRef, s.defaultMode)
		repoFilter := r.URL.Query().Get("repo")
		list := s.sessions.List(repoFilter)
		views := make([]SessionView, 0, len(list))
		for _, sess := range list {
			views = append(views, makeSessionView(sess, s.repoRoot))
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"activeSessionId": active.ID,
			"currentRepoRoot": normalizeRepoRoot(s.repoRoot),
			"sessions":        views,
		})

	case http.MethodPost:
		var req sessionUpsertRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid session payload"})
			return
		}

		branch := git.GetCurrentBranch()
		if req.ID == "" {
			activate := true
			if req.Activate != nil {
				activate = *req.Activate
			}
			ref := s.defaultRef
			if req.Ref != nil {
				ref = *req.Ref
			}
			mode := s.defaultMode
			if req.Mode != nil {
				mode = *req.Mode
			}
			created, err := s.sessions.Create(s.repoRoot, req.Name, branch, ref, mode, activate)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
			if activate {
				s.store.Clear()
			}
			writeJSON(w, http.StatusOK, map[string]interface{}{
				"session":         makeSessionView(created, s.repoRoot),
				"activeSessionId": s.sessions.ActiveID(s.repoRoot),
			})
			return
		}

		patch := SessionUpdate{
			Ref:         req.Ref,
			Mode:        req.Mode,
			ViewedFiles: req.ViewedFiles,
		}
		if req.Name != "" {
			name := req.Name
			patch.Name = &name
		}
		if branch != "" {
			patch.Branch = &branch
		}

		updated, err := s.sessions.Update(req.ID, patch)
		if err != nil {
			if errors.Is(err, errSessionNotFound) {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"session":         makeSessionView(updated, s.repoRoot),
			"activeSessionId": s.sessions.ActiveID(s.repoRoot),
		})

	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		if id == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id parameter required"})
			return
		}
		branch := git.GetCurrentBranch()
		active, wasActive, err := s.sessions.Delete(s.repoRoot, id, branch, s.defaultRef, s.defaultMode)
		if err != nil {
			if errors.Is(err, errSessionNotFound) {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if wasActive {
			s.store.ReplaceAll(active.Comments)
		}
		resp := map[string]interface{}{
			"success":         true,
			"activeSessionId": s.sessions.ActiveID(s.repoRoot),
		}
		if active.ID != "" {
			resp["session"] = makeSessionView(active, s.repoRoot)
		}
		writeJSON(w, http.StatusOK, resp)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleSessionActivate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.sessions == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "session store not initialized"})
		return
	}

	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.ID) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "session id is required"})
		return
	}

	activated, err := s.sessions.Activate(s.repoRoot, strings.TrimSpace(req.ID))
	if err != nil {
		switch {
		case errors.Is(err, errSessionNotFound):
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		case errors.Is(err, errSessionWrongRepo):
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		default:
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return
	}

	s.store.ReplaceAll(activated.Comments)
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"session":         makeSessionView(activated, s.repoRoot),
		"activeSessionId": activated.ID,
	})
}
