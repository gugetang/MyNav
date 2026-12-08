// Package api implements the MyNav JSON API.
package api

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/gugetang/MyNav/internal/db"
)

const (
	sessionCookieName = "mynav_session"
	sessionTTL        = 14 * 24 * time.Hour
	maxBodyBytes      = 1 << 20  // 1 MiB for normal requests
	maxImportBytes    = 10 << 20 // 10 MiB for backup import
)

type Server struct {
	DB *db.DB
}

func NewServer(d *db.DB) *Server { return &Server{DB: d} }

type ctxKey string

const userCtxKey ctxKey = "user"

// ---- helpers ----

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, v any, maxBytes int64) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(v); err != nil {
		if errors.Is(err, io.EOF) {
			writeError(w, http.StatusBadRequest, "empty request body")
		} else {
			writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		}
		return false
	}
	return true
}

func currentUser(r *http.Request) *db.User {
	u, _ := r.Context().Value(userCtxKey).(*db.User)
	return u
}

// ---- auth ----

func newSessionToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (s *Server) tokenFromRequest(r *http.Request) string {
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
	}
	if c, err := r.Cookie(sessionCookieName); err == nil {
		return c.Value
	}
	return ""
}

func setSessionCookie(w http.ResponseWriter, token string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

// requireAuth rejects unauthenticated requests and injects the user into the
// request context.
func (s *Server) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := s.tokenFromRequest(r)
		if token == "" {
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		user, err := s.DB.GetSessionUser(token)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "invalid or expired session")
			return
		}
		ctx := context.WithValue(r.Context(), userCtxKey, user)
		next(w, r.WithContext(ctx))
	}
}

func (s *Server) needsSetup() bool {
	n, err := s.DB.UserCount()
	return err == nil && n == 0
}

// POST /api/v1/auth/setup
func (s *Server) handleSetup(w http.ResponseWriter, r *http.Request) {
	if !s.needsSetup() {
		writeError(w, http.StatusForbidden, "setup already completed")
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &req, maxBodyBytes) {
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if req.Username == "" || len(req.Username) > 32 {
		writeError(w, http.StatusBadRequest, "username must be 1-32 characters")
		return
	}
	if len(req.Password) < 6 {
		writeError(w, http.StatusBadRequest, "password must be at least 6 characters")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to hash password")
		return
	}
	if _, err := s.DB.CreateUser(req.Username, string(hash)); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create user")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// POST /api/v1/auth/login
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &req, maxBodyBytes) {
		return
	}
	user, err := s.DB.GetUserByUsername(strings.TrimSpace(req.Username))
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}
	token, err := newSessionToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create session")
		return
	}
	expiresAt := time.Now().Add(sessionTTL).Unix()
	if err := s.DB.CreateSession(token, user.ID, expiresAt); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create session")
		return
	}
	setSessionCookie(w, token, int(sessionTTL.Seconds()))
	writeJSON(w, http.StatusOK, map[string]string{"token": token, "username": user.Username})
}

// POST /api/v1/auth/logout
func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if token := s.tokenFromRequest(r); token != "" {
		_ = s.DB.DeleteSession(token)
	}
	setSessionCookie(w, "", -1)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// GET /api/v1/auth/me
func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	resp := map[string]any{"logged_in": false, "username": nil, "needs_setup": s.needsSetup()}
	if token := s.tokenFromRequest(r); token != "" {
		if user, err := s.DB.GetSessionUser(token); err == nil {
			resp["logged_in"] = true
			resp["username"] = user.Username
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

// ---- public data ----

// GET /api/v1/public/data
func (s *Server) handlePublicData(w http.ResponseWriter, r *http.Request) {
	groups, err := s.DB.ListPublicGroups()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load data")
		return
	}
	settings, err := s.DB.GetSettings()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load settings")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"groups":      groups,
		"settings":    settings,
		"needs_setup": s.needsSetup(),
	})
}

// ---- groups ----

// GET /api/v1/groups
func (s *Server) handleListGroups(w http.ResponseWriter, r *http.Request) {
	groups, err := s.DB.ListGroups()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list groups")
		return
	}
	writeJSON(w, http.StatusOK, groups)
}

// POST /api/v1/groups
func (s *Server) handleCreateGroup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &req, maxBodyBytes) {
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || len(req.Name) > 64 {
		writeError(w, http.StatusBadRequest, "name must be 1-64 characters")
		return
	}
	g, err := s.DB.CreateGroup(req.Name)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create group")
		return
	}
	writeJSON(w, http.StatusCreated, g)
}

func pathID(r *http.Request, name string) (int64, bool) {
	v := r.PathValue(name)
	id, err := strconv.ParseInt(v, 10, 64)
	return id, err == nil && id > 0
}

// PUT /api/v1/groups/{id}
func (s *Server) handleUpdateGroup(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid group id")
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &req, maxBodyBytes) {
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || len(req.Name) > 64 {
		writeError(w, http.StatusBadRequest, "name must be 1-64 characters")
		return
	}
	g, err := s.DB.UpdateGroup(id, req.Name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "group not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to update group")
		return
	}
	writeJSON(w, http.StatusOK, g)
}

// DELETE /api/v1/groups/{id}
func (s *Server) handleDeleteGroup(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid group id")
		return
	}
	if err := s.DB.DeleteGroup(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "group not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to delete group")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// POST /api/v1/groups/order
func (s *Server) handleReorderGroups(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs []int64 `json:"ids"`
	}
	if !decodeJSON(w, r, &req, maxBodyBytes) {
		return
	}
	if len(req.IDs) == 0 {
		writeError(w, http.StatusBadRequest, "ids must not be empty")
		return
	}
	if err := s.DB.ReorderGroups(req.IDs); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// ---- sites ----

// GET /api/v1/sites
func (s *Server) handleListSites(w http.ResponseWriter, r *http.Request) {
	sites, err := s.DB.ListSites()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list sites")
		return
	}
	writeJSON(w, http.StatusOK, sites)
}

type siteRequest struct {
	GroupID     int64  `json:"group_id"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
}

func (s *Server) validateSiteInput(req *siteRequest) string {
	req.Title = strings.TrimSpace(req.Title)
	req.URL = strings.TrimSpace(req.URL)
	req.Description = strings.TrimSpace(req.Description)
	req.Icon = strings.TrimSpace(req.Icon)
	if req.GroupID <= 0 {
		return "group_id is required"
	}
	if req.Title == "" || len(req.Title) > 128 {
		return "title must be 1-128 characters"
	}
	if req.URL == "" || len(req.URL) > 2048 {
		return "url must be 1-2048 characters"
	}
	u, err := url.Parse(req.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "url must be a valid http(s) URL"
	}
	if len(req.Description) > 512 {
		return "description must be at most 512 characters"
	}
	if len(req.Icon) > 2048 {
		return "icon must be at most 2048 characters"
	}
	if _, err := s.DB.GetGroup(req.GroupID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "group does not exist"
		}
		return "failed to check group"
	}
	return ""
}

// POST /api/v1/sites
func (s *Server) handleCreateSite(w http.ResponseWriter, r *http.Request) {
	var req siteRequest
	if !decodeJSON(w, r, &req, maxBodyBytes) {
		return
	}
	if msg := s.validateSiteInput(&req); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	site, err := s.DB.CreateSite(req.GroupID, req.Title, req.URL, req.Description, req.Icon)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create site")
		return
	}
	writeJSON(w, http.StatusCreated, site)
}

// PUT /api/v1/sites/{id}
func (s *Server) handleUpdateSite(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid site id")
		return
	}
	var req siteRequest
	if !decodeJSON(w, r, &req, maxBodyBytes) {
		return
	}
	if msg := s.validateSiteInput(&req); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	site, err := s.DB.UpdateSite(id, req.GroupID, req.Title, req.URL, req.Description, req.Icon)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "site not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to update site")
		return
	}
	writeJSON(w, http.StatusOK, site)
}

// DELETE /api/v1/sites/{id}
func (s *Server) handleDeleteSite(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid site id")
		return
	}
	if err := s.DB.DeleteSite(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "site not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to delete site")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// POST /api/v1/sites/order
func (s *Server) handleReorderSites(w http.ResponseWriter, r *http.Request) {
	var req struct {
		GroupID int64   `json:"group_id"`
		IDs     []int64 `json:"ids"`
	}
	if !decodeJSON(w, r, &req, maxBodyBytes) {
		return
	}
	if req.GroupID <= 0 || len(req.IDs) == 0 {
		writeError(w, http.StatusBadRequest, "group_id and ids are required")
		return
	}
	if _, err := s.DB.GetGroup(req.GroupID); err != nil {
		writeError(w, http.StatusBadRequest, "group does not exist")
		return
	}
	if err := s.DB.ReorderSites(req.GroupID, req.IDs); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// ---- settings ----

// GET /api/v1/settings
func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := s.DB.GetSettings()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load settings")
		return
	}
	writeJSON(w, http.StatusOK, settings)
}

// PUT /api/v1/settings
func (s *Server) handleUpdateSettings(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IconStyle *string `json:"icon_style"`
		Theme     *string `json:"theme"`
	}
	if !decodeJSON(w, r, &req, maxBodyBytes) {
		return
	}
	if req.IconStyle != nil && !db.ValidIconStyle(*req.IconStyle) {
		writeError(w, http.StatusBadRequest, "icon_style must be square or rect")
		return
	}
	if req.Theme != nil && !db.ValidTheme(*req.Theme) {
		writeError(w, http.StatusBadRequest, "theme must be system, light or dark")
		return
	}
	settings, err := s.DB.SetSettings(req.IconStyle, req.Theme)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save settings")
		return
	}
	writeJSON(w, http.StatusOK, settings)
}

// ---- backup ----

// GET /api/v1/backup/export
func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	b, err := s.DB.Export()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to export backup")
		return
	}
	filename := fmt.Sprintf("mynav-backup-%s.json", time.Now().Format("20060102-150405"))
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(b)
}

// POST /api/v1/backup/import
func (s *Server) handleImport(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxImportBytes)
	var b db.Backup
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if err := s.DB.Import(&b); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// RegisterRoutes mounts all API routes on mux.
func (s *Server) RegisterRoutes(mux *http.ServeMux) {
	// Public.
	mux.HandleFunc("GET /api/v1/public/data", s.handlePublicData)
	mux.HandleFunc("POST /api/v1/auth/setup", s.handleSetup)
	mux.HandleFunc("POST /api/v1/auth/login", s.handleLogin)
	mux.HandleFunc("POST /api/v1/auth/logout", s.handleLogout)
	mux.HandleFunc("GET /api/v1/auth/me", s.handleMe)

	// Groups (auth required).
	mux.HandleFunc("GET /api/v1/groups", s.requireAuth(s.handleListGroups))
	mux.HandleFunc("POST /api/v1/groups", s.requireAuth(s.handleCreateGroup))
	mux.HandleFunc("PUT /api/v1/groups/{id}", s.requireAuth(s.handleUpdateGroup))
	mux.HandleFunc("DELETE /api/v1/groups/{id}", s.requireAuth(s.handleDeleteGroup))
	mux.HandleFunc("POST /api/v1/groups/order", s.requireAuth(s.handleReorderGroups))

	// Sites (auth required).
	mux.HandleFunc("GET /api/v1/sites", s.requireAuth(s.handleListSites))
	mux.HandleFunc("POST /api/v1/sites", s.requireAuth(s.handleCreateSite))
	mux.HandleFunc("PUT /api/v1/sites/{id}", s.requireAuth(s.handleUpdateSite))
	mux.HandleFunc("DELETE /api/v1/sites/{id}", s.requireAuth(s.handleDeleteSite))
	mux.HandleFunc("POST /api/v1/sites/order", s.requireAuth(s.handleReorderSites))

	// Settings (auth required).
	mux.HandleFunc("GET /api/v1/settings", s.requireAuth(s.handleGetSettings))
	mux.HandleFunc("PUT /api/v1/settings", s.requireAuth(s.handleUpdateSettings))

	// Backup (auth required).
	mux.HandleFunc("GET /api/v1/backup/export", s.requireAuth(s.handleExport))
	mux.HandleFunc("POST /api/v1/backup/import", s.requireAuth(s.handleImport))
}
