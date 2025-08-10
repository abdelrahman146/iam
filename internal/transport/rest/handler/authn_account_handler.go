package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type UpdatePasswordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

type AddNewAuthFactorRequest struct {
	Type string `json:"type"`
}

type AddNewAuthFactorResponse struct {
	ID   string `json:"id"`
	Type string `json:"type"` // totp, passkey
	// A URI to be rendered as a QR code for TOTP setup.
	TotpProvisioningUrl string `json:"totpProvisioningUrl"`
	// The options object for a navigator.credentials.create() call
	PasskeyCreationOptions map[string]any `json:"passkeyCreationOptions"`
}

type VerifyAndActivateAuthFactorRequest struct {
	FactorID string `json:"factorId"`
	Type     string `json:"type"` // magic_link, passkey_login, mfa
	// The token from a magic link URL.
	Token string `json:"token"`
	// The temporary token from a primary auth step, required for MFA.
	MfaToken         string         `json:"mfaToken"`
	Code             string         `json:"code"`
	PasskeyAssertion map[string]any `json:"passkeyAssertion"` // The signed assertion from a Passkey login.
}

type AuthFactorResponse struct {
	ID        string `json:"id"`
	Type      string `json:"type"`   // password, totp, passkey, oauth_google
	Status    string `json:"status"` // verified, pending_verification
	CreatedAt string `json:"createdAt"`
}

type AccountHandler struct {
}

func NewAccountHandler() *AccountHandler {
	return &AccountHandler{}
}

func (h *AccountHandler) RegisterRoutes(router *chi.Mux) {
	r := chi.NewRouter()
	r.Patch("/password", h.UpdatePassword)
	r.Get("/factors", h.ListMyAuthFactors)
	r.Post("/factors", h.AddNewAuthFactor)
	r.Post("/factors/{factorId}/verify", h.VerifyAndActivateAuthFactor)
	r.Delete("/factors/{factorId}", h.DeleteAuthFactor)
	router.Mount("/v1/account", r)
}

// UpdatePassword Allows an authenticated user to change their own password.
func (h *AccountHandler) UpdatePassword(w http.ResponseWriter, r *http.Request) {}

// ListMyAuthFactors Lists all authentication factors (e.g., password, TOTP, passkeys) configured for the user's account.
func (h *AccountHandler) ListMyAuthFactors(w http.ResponseWriter, r *http.Request) {}

// AddNewAuthFactor Initiates the process of adding a new authentication factor. For TOTP, this returns a secret/QR code. For Passkey, it returns a registration challenge.
func (h *AccountHandler) AddNewAuthFactor(w http.ResponseWriter, r *http.Request) {}

// VerifyAndActivateAuthFactor Completes the addition of a factor by submitting a verification code (TOTP) or a signed challenge (Passkey).
func (h *AccountHandler) VerifyAndActivateAuthFactor(w http.ResponseWriter, r *http.Request) {}

// DeleteAuthFactor Removes an authentication factor from the user's account.
func (h *AccountHandler) DeleteAuthFactor(w http.ResponseWriter, r *http.Request) {}
