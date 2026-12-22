package handler

import (
	"net/http"

	"docflow/internal/docs"
	"docflow/internal/httpx"
	"docflow/internal/middleware"
)

// Routes собирает маршрутизатор: публичные маршруты и маршруты под JWT.
func (h *Handler) Routes(tokens middleware.TokenParser) http.Handler {
	pub := http.NewServeMux()
	pub.HandleFunc("POST /api/auth/register", httpx.Wrap(h.Register))
	pub.HandleFunc("POST /api/auth/login", httpx.Wrap(h.Login))
	pub.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	pub.HandleFunc("GET /openapi.yaml", docs.Spec)
	pub.HandleFunc("GET /swagger", docs.UI)

	api := http.NewServeMux()
	api.HandleFunc("GET /api/users", httpx.Wrap(h.ListUsers))
	api.HandleFunc("GET /api/users/{id}", httpx.Wrap(h.GetUser))
	api.HandleFunc("POST /api/documents", httpx.Wrap(h.CreateDocument))
	api.HandleFunc("GET /api/documents", httpx.Wrap(h.ListDocuments))
	api.HandleFunc("GET /api/documents/{id}", httpx.Wrap(h.GetDocument))
	api.HandleFunc("PUT /api/documents/{id}", httpx.Wrap(h.UpdateDocument))
	api.HandleFunc("DELETE /api/documents/{id}", httpx.Wrap(h.DeleteDocument))
	api.HandleFunc("POST /api/documents/{id}/submit", httpx.Wrap(h.SubmitDocument))
	api.HandleFunc("POST /api/documents/{id}/steps", httpx.Wrap(h.AddStep))
	api.HandleFunc("GET /api/documents/{id}/steps", httpx.Wrap(h.ListSteps))
	api.HandleFunc("DELETE /api/documents/{id}/steps/{stepId}", httpx.Wrap(h.RemoveStep))
	api.HandleFunc("POST /api/documents/{id}/steps/{stepId}/decision", httpx.Wrap(h.Decide))
	protected := middleware.Auth(tokens, api)

	root := http.NewServeMux()
	root.Handle("/api/auth/", pub)
	root.Handle("/health", pub)
	root.Handle("/openapi.yaml", pub)
	root.Handle("/swagger", pub)
	root.Handle("/", protected)
	return middleware.Recover(middleware.Logging(root))
}
