package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type ChallengeRequest struct {
	Type               string `json:"type"`
	IdentityProviderID string `json:"identityProviderID"` // email, phone, username
}

type ChallengeResponse struct {
	// An identifier for the challenge in progress.
	ChallengeID string `json:"challengeID"`
	// The challenge to be signed by a Passkey.
	Challenge string `json:"challenge"`
}

type ChallengeVerificationRequest struct {
	Type      string         `json:"type"`
	Token     string         `json:"token"`
	MfaToken  string         `json:"mfaToken"`
	Code      string         `json:"code"`
	Assertion map[string]any `json:"assertion"`
}

type ChallengeHandler struct {
}

func NewChallengeHandler() *ChallengeHandler {
	return &ChallengeHandler{}
}

func (h *ChallengeHandler) RegisterRoutes(router *chi.Mux) {
	r := chi.NewRouter()
	r.Post("/challenges", h.CreateNewAuthChallenge)
	r.Post("/verifications", h.VerifyAuthChallenge)
	router.Mount("/v1", r)
}

// CreateNewAuthChallenge Initiates a challenge-response flow.
func (h *ChallengeHandler) CreateNewAuthChallenge(w http.ResponseWriter, r *http.Request) {}

// VerifyAuthChallenge Completes a challenge-response flow by submitting a token, code, or signed assertion.
func (h *ChallengeHandler) VerifyAuthChallenge(w http.ResponseWriter, r *http.Request) {}
