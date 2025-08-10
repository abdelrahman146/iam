package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type CreateSessionRequest struct {
	GrantType    string `json:"grantType"` // password, refresh_token, api_key
	Email        string `json:"email"`
	Password     string `json:"password"`
	RefreshToken string `json:"refreshToken"`
	ApiKey       string `json:"apiKey"`
}

type AuthResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	ExpiresIn    int    `json:"expiresIn"`
	MfaRequired  bool   `json:"mfaRequired"`
	MfaToken     string `json:"mfaToken"`
}

type SessionResponse struct {
	ID        string `json:"id"`
	IpAddress string `json:"ipAddress"`
	UserAgent string `json:"userAgent"`
	CreatedAt string `json:"createdAt"`
	ExpiresAt string `json:"expiresAt"`
}

type SessionHandler struct {
}

func NewSessionHandler() *SessionHandler {
	return &SessionHandler{}
}

func (h *SessionHandler) RegisterRoutes(router *chi.Mux) {
	r := chi.NewRouter()
	r.Post("/", h.CreateSession)
	r.Get("/", h.ListActiveSessions)
	r.Delete("/current", h.RevokeCurrentSession)
	r.Delete("/{sessionId}", h.RevokeSession)
	router.Mount("/v1/sessions", r)
}

// CreateSession The primary endpoint for creating a new session (logging in). The grantType determines the authentication method.
func (h *SessionHandler) CreateSession(w http.ResponseWriter, r *http.Request) {}

// ListActiveSessions For the currently authenticated user, retrieves a list of all their active sessions (e.g., logged-in devices).
func (h *SessionHandler) ListActiveSessions(w http.ResponseWriter, r *http.Request) {}

// RevokeCurrentSession Invalidates the refresh token associated with the JWT used for authentication, effectively logging out the current session.
func (h *SessionHandler) RevokeCurrentSession(w http.ResponseWriter, r *http.Request) {}

// RevokeSession Allows a user to remotely log out another one of their sessions (e.g., a lost device).
func (h *SessionHandler) RevokeSession(w http.ResponseWriter, r *http.Request) {}
