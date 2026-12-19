// Autenticação por sessão: usuários ficam no Postgres (senha com bcrypt) e as
// sessões ativas em memória, referenciadas por um cookie HttpOnly.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	sessionCookie = "antibre_session"
	sessionTTL    = 7 * 24 * time.Hour
	maxLoginFails = 5
	loginLockout  = 30 * time.Second
	maxJSONBody   = 64 << 10
)

type session struct {
	user    string
	expires time.Time
}

type loginAttempts struct {
	count  int
	locked time.Time
}

// authState guarda sessões e tentativas de login em memória.
type authState struct {
	mu       sync.Mutex
	sessions map[string]session
	attempts map[string]*loginAttempts
}

func newAuthState() *authState {
	return &authState{
		sessions: make(map[string]session),
		attempts: make(map[string]*loginAttempts),
	}
}

func (s *authState) create(user string) string {
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		panic(err) // crypto/rand não falha na prática
	}
	value := hex.EncodeToString(token)
	s.mu.Lock()
	s.sessions[value] = session{user: user, expires: time.Now().Add(sessionTTL)}
	s.mu.Unlock()
	return value
}

func (s *authState) lookup(token string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.sessions[token]
	if !ok {
		return "", false
	}
	if time.Now().After(entry.expires) {
		delete(s.sessions, token)
		return "", false
	}
	return entry.user, true
}

func (s *authState) drop(token string) {
	s.mu.Lock()
	delete(s.sessions, token)
	s.mu.Unlock()
}

func (s *authState) locked(ip string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	attempts := s.attempts[ip]
	return attempts != nil && time.Now().Before(attempts.locked)
}

func (s *authState) fail(ip string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	attempts := s.attempts[ip]
	if attempts == nil {
		attempts = &loginAttempts{}
		s.attempts[ip] = attempts
	}
	attempts.count++
	if attempts.count >= maxLoginFails {
		attempts.count = 0
		attempts.locked = time.Now().Add(loginLockout)
	}
}

func (s *authState) clear(ip string) {
	s.mu.Lock()
	delete(s.attempts, ip)
	s.mu.Unlock()
}

// --- usuários no banco ---

func (a *App) countUsers(ctx context.Context) (int, error) {
	var n int
	err := a.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&n)
	return n, err
}

func (a *App) userExists(ctx context.Context, username string) (bool, error) {
	var n int
	err := a.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM users WHERE username = $1`, username).Scan(&n)
	return n > 0, err
}

func (a *App) createUser(ctx context.Context, username, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = a.db.ExecContext(ctx,
		`INSERT INTO users (username, password_hash) VALUES ($1, $2)`,
		username, string(hash))
	return err
}

func (a *App) listUsers(ctx context.Context) ([]string, error) {
	rows, err := a.db.QueryContext(ctx, `SELECT username FROM users ORDER BY username`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]string, 0)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		users = append(users, name)
	}
	return users, rows.Err()
}

func (a *App) deleteUser(ctx context.Context, username string) error {
	_, err := a.db.ExecContext(ctx, `DELETE FROM users WHERE username = $1`, username)
	return err
}

func (a *App) checkCredentials(ctx context.Context, username, password string) bool {
	var hash string
	err := a.db.QueryRowContext(ctx,
		`SELECT password_hash FROM users WHERE username = $1`, username).Scan(&hash)
	if err != nil {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// --- sessão e middlewares ---

func sessionToken(r *http.Request) string {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func (a *App) sessionUser(r *http.Request) (string, bool) {
	token := sessionToken(r)
	if token == "" {
		return "", false
	}
	return a.auth.lookup(token)
}

func (a *App) startSession(w http.ResponseWriter, user string) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    a.auth.create(user),
		Path:     "/",
		HttpOnly: true,
		Secure:   a.cfg.CookieSecure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   int(sessionTTL.Seconds()),
	})
}

func (a *App) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := a.sessionUser(r); !ok {
			http.Error(w, "não autenticado", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxJSONBody))
	if err := decoder.Decode(dst); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return false
	}
	return true
}

func validUsername(name string) bool {
	if len(name) < 1 || len(name) > 32 {
		return false
	}
	for _, char := range name {
		ok := char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' ||
			char >= '0' && char <= '9' || char == '.' || char == '_' || char == '-'
		if !ok {
			return false
		}
	}
	return true
}

// validPassword exige 8+ caracteres e respeita o limite do bcrypt.
func validPassword(password string) bool {
	return len(password) >= 8 && len(password) <= 72
}

// --- handlers ---

func (a *App) handleMe(w http.ResponseWriter, r *http.Request) {
	user, ok := a.sessionUser(r)
	response := map[string]any{"auth": ok}
	if ok {
		response["user"] = user
	} else {
		n, err := a.countUsers(r.Context())
		if err != nil {
			serverError(w, err)
			return
		}
		response["needsSetup"] = n == 0
	}
	writeJSON(w, http.StatusOK, response)
}

// handleSetup cria o primeiro usuário; só funciona enquanto não há nenhum.
func (a *App) handleSetup(w http.ResponseWriter, r *http.Request) {
	n, err := a.countUsers(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	if n > 0 {
		http.Error(w, "já existe usuário cadastrado", http.StatusConflict)
		return
	}

	var request struct {
		User     string `json:"user"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	request.User = strings.TrimSpace(request.User)
	if !validUsername(request.User) {
		http.Error(w, "usuário inválido (use letras, números, ponto, hífen ou _)", http.StatusBadRequest)
		return
	}
	if !validPassword(request.Password) {
		http.Error(w, "senha precisa ter de 8 a 72 caracteres", http.StatusBadRequest)
		return
	}
	if err := a.createUser(r.Context(), request.User, request.Password); err != nil {
		serverError(w, err)
		return
	}
	a.startSession(w, request.User)
	writeJSON(w, http.StatusOK, map[string]any{"auth": true, "user": request.User})
}

func (a *App) handleLogin(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r)
	if a.auth.locked(ip) {
		http.Error(w, "muitas tentativas; aguarde um pouco", http.StatusTooManyRequests)
		return
	}

	var request struct {
		User     string `json:"user"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	request.User = strings.TrimSpace(request.User)
	if request.User == "" || request.Password == "" {
		http.Error(w, "usuário e senha são obrigatórios", http.StatusBadRequest)
		return
	}
	if !a.checkCredentials(r.Context(), request.User, request.Password) {
		a.auth.fail(ip)
		http.Error(w, "usuário ou senha inválidos", http.StatusUnauthorized)
		return
	}

	a.auth.clear(ip)
	a.startSession(w, request.User)
	writeJSON(w, http.StatusOK, map[string]any{"auth": true, "user": request.User})
}

func (a *App) handleLogout(w http.ResponseWriter, r *http.Request) {
	if token := sessionToken(r); token != "" {
		a.auth.drop(token)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   a.cfg.CookieSecure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
	})
	writeJSON(w, http.StatusOK, map[string]any{"auth": false})
}

func (a *App) handleUsersList(w http.ResponseWriter, r *http.Request) {
	users, err := a.listUsers(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, users)
}

func (a *App) handleUsersCreate(w http.ResponseWriter, r *http.Request) {
	var request struct {
		User     string `json:"user"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	request.User = strings.TrimSpace(request.User)
	if !validUsername(request.User) {
		http.Error(w, "usuário inválido (use letras, números, ponto, hífen ou _)", http.StatusBadRequest)
		return
	}
	if !validPassword(request.Password) {
		http.Error(w, "senha precisa ter de 8 a 72 caracteres", http.StatusBadRequest)
		return
	}
	exists, err := a.userExists(r.Context(), request.User)
	if err != nil {
		serverError(w, err)
		return
	}
	if exists {
		http.Error(w, "usuário já existe", http.StatusConflict)
		return
	}
	if err := a.createUser(r.Context(), request.User, request.Password); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *App) handleUsersDelete(w http.ResponseWriter, r *http.Request) {
	var request struct {
		User string `json:"user"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	current, _ := a.sessionUser(r)
	if request.User == current {
		http.Error(w, "não é possível excluir o usuário logado", http.StatusBadRequest)
		return
	}
	n, err := a.countUsers(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	if n <= 1 {
		http.Error(w, "é preciso manter pelo menos um usuário", http.StatusBadRequest)
		return
	}
	if err := a.deleteUser(r.Context(), request.User); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
