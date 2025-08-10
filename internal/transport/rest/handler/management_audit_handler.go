package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type AuditManagementHandler struct {
}

func NewAuditManagementHandler() *AuditManagementHandler {
	return &AuditManagementHandler{}
}

func (h *AuditManagementHandler) RegisterRoutes(router *chi.Mux) {
	r := chi.NewRouter()
	r.Get("/", h.QueryAuditLogs)
	router.Mount("/v1/manage/audit-logs", r)
}

// QueryAuditLogs Allows administrators to query for security-relevant audit events.
func (h *AuditManagementHandler) QueryAuditLogs(w http.ResponseWriter, r *http.Request) {}
