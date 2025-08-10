package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type CheckPermissionRequest struct {
	SubjectID string         `json:"subjectID"`
	Action    string         `json:"action"`
	Resource  string         `json:"resource"`
	Context   map[string]any `json:"context"`
}

type AuthZHandler struct {
}

func NewAuthZHandler() *AuthZHandler {
	return &AuthZHandler{}
}

func (h *AuthZHandler) RegisterRoutes(router *chi.Mux) {
	r := chi.NewRouter()
	r.Post("/check", h.CheckPermission)
	router.Mount("/v1/authz", r)
}

// CheckPermission Performs an authorization check to determine if the subject of the provided token has permission to perform an action on a resource.
func (h *AuthZHandler) CheckPermission(w http.ResponseWriter, r *http.Request) {}
