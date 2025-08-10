package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type ProviderCallbackRequest struct {
	Code         string `json:"code"`
	State        string `json:"state"`
	SamlResponse string `json:"samlResponse"`
}

type ProviderHandler struct {
}

func NewProviderHandler() *ProviderHandler {
	return &ProviderHandler{}
}

func (h *ProviderHandler) RegisterRoutes(router *chi.Mux) {
	r := chi.NewRouter()
	r.Get("/{provider}/login", h.RedirectToExternalProvider)
	r.Post("/{provider}/callback", h.HandleProviderCallback)
	router.Mount("/v1/providers", r)
}

// RedirectToExternalProvider Initiates a login flow by redirecting the user to a third-party identity provider (e.g., Google, Okta).
func (h *ProviderHandler) RedirectToExternalProvider(w http.ResponseWriter, r *http.Request) {}

// HandleProviderCallback The callback endpoint where the external provider sends the authorization code (OAuth) or assertion (SAML) after successful authentication.
func (h *ProviderHandler) HandleProviderCallback(w http.ResponseWriter, r *http.Request) {}
