package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type SubjectManagementHandler struct {
}

func NewSubjectManagementHandler() *SubjectManagementHandler {
	return &SubjectManagementHandler{}
}

func (h *SubjectManagementHandler) RegisterRoutes(router *chi.Mux) {
	r := chi.NewRouter()
	r.Get("/{subjectId}/roles", h.ListSubjectRoles)
	r.Put("/{subjectId}/roles", h.SetRolesForSubject)
	r.Get("/{subjectId}/overrides", h.ListSubjectPermissionsOverrides)
	r.Post("/{subjectId}/overrides", h.CreateSubjectPermissionsOverrides)
	router.Mount("/v1/manage/subjects", r)
}

// ListSubjectRoles Lists all roles assigned to a subject.
func (h *SubjectManagementHandler) ListSubjectRoles(w http.ResponseWriter, r *http.Request) {}

// SetRolesForSubject Sets the roles for a subject.
func (h *SubjectManagementHandler) SetRolesForSubject(w http.ResponseWriter, r *http.Request) {}

// ListSubjectPermissionsOverrides Lists all permission overrides for a subject.
func (h *SubjectManagementHandler) ListSubjectPermissionsOverrides(w http.ResponseWriter, r *http.Request) {
}

// CreateSubjectPermissionsOverrides Creates a new permission override for a subject.
func (h *SubjectManagementHandler) CreateSubjectPermissionsOverrides(w http.ResponseWriter, r *http.Request) {
}
