package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type RecoveryRequest struct {
	Email string `json:"email"`
}

type FulfillPasswordResetRequest struct {
	ResetToken  string `json:"resetToken"`
	NewPassword string `json:"newPassword"`
}

type AuthRecoveryHandler struct {
}

func NewAuthRecoveryHandler() *AuthRecoveryHandler {
	return &AuthRecoveryHandler{}
}

func (h *AuthRecoveryHandler) RegisterRoutes(router *chi.Mux) {
	r := chi.NewRouter()
	r.Post("/", h.RequestPasswordReset)
	r.Patch("/", h.FulfillPasswordReset)
	router.Mount("/v1/password-resets", r)
}

// RequestPasswordReset Initiates the password reset flow for an unauthenticated user by sending a token to their email.
func (h *AuthRecoveryHandler) RequestPasswordReset(w http.ResponseWriter, r *http.Request) {}

// FulfillPasswordReset Sets a new password using a valid token from the password reset email.
func (h *AuthRecoveryHandler) FulfillPasswordReset(w http.ResponseWriter, r *http.Request) {}
