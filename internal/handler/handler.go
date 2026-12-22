// Package handler — HTTP-слой: разбирает запрос, вызывает сервис, формирует ответ.
// Здесь нет ни SQL, ни бизнес-правил.
package handler

import (
	"fmt"
	"net/http"

	"docflow/internal/dto"
	"docflow/internal/httpx"
	"docflow/internal/middleware"
	"docflow/internal/service"
)

type Handler struct {
	auth  *service.AuthService
	users *service.UserService
	docs  *service.DocumentService
}

func New(a *service.AuthService, u *service.UserService, d *service.DocumentService) *Handler {
	return &Handler{a, u, d}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) error {
	var req dto.RegisterRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		return err
	}
	u, err := h.auth.Register(r.Context(), req)
	if err != nil {
		return err
	}
	w.Header().Set("Location", fmt.Sprintf("/api/users/%d", u.ID))
	httpx.WriteJSON(w, http.StatusCreated, u)
	return nil
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) error {
	var req dto.LoginRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		return err
	}
	t, err := h.auth.Login(r.Context(), req)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, t)
	return nil
}

func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) error {
	list, err := h.users.List(r.Context())
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, list)
	return nil
}

func (h *Handler) GetUser(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	u, err := h.users.Get(r.Context(), id)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, u)
	return nil
}

func (h *Handler) CreateDocument(w http.ResponseWriter, r *http.Request) error {
	var req dto.DocumentRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		return err
	}
	d, err := h.docs.Create(r.Context(), middleware.UserID(r.Context()), req)
	if err != nil {
		return err
	}
	w.Header().Set("Location", fmt.Sprintf("/api/documents/%d", d.ID))
	httpx.WriteJSON(w, http.StatusCreated, d)
	return nil
}

func (h *Handler) ListDocuments(w http.ResponseWriter, r *http.Request) error {
	list, err := h.docs.List(r.Context(), middleware.UserID(r.Context()), r.URL.Query().Get("status"))
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, list)
	return nil
}

func (h *Handler) GetDocument(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	d, err := h.docs.Get(r.Context(), middleware.UserID(r.Context()), id)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, d)
	return nil
}

func (h *Handler) UpdateDocument(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req dto.DocumentRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		return err
	}
	d, err := h.docs.Update(r.Context(), middleware.UserID(r.Context()), id, req)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, d)
	return nil
}

func (h *Handler) DeleteDocument(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	if err := h.docs.Delete(r.Context(), middleware.UserID(r.Context()), id); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handler) SubmitDocument(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	d, err := h.docs.Submit(r.Context(), middleware.UserID(r.Context()), id)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, d)
	return nil
}

func (h *Handler) AddStep(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	var req dto.AddStepRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		return err
	}
	s, err := h.docs.AddStep(r.Context(), middleware.UserID(r.Context()), id, req)
	if err != nil {
		return err
	}
	w.Header().Set("Location", fmt.Sprintf("/api/documents/%d/steps/%d", id, s.ID))
	httpx.WriteJSON(w, http.StatusCreated, s)
	return nil
}

func (h *Handler) ListSteps(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	steps, err := h.docs.ListSteps(r.Context(), middleware.UserID(r.Context()), id)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, steps)
	return nil
}

func (h *Handler) RemoveStep(w http.ResponseWriter, r *http.Request) error {
	docID, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	stepID, err := httpx.PathID(r, "stepId")
	if err != nil {
		return err
	}
	if err := h.docs.RemoveStep(r.Context(), middleware.UserID(r.Context()), docID, stepID); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handler) Decide(w http.ResponseWriter, r *http.Request) error {
	docID, err := httpx.PathID(r, "id")
	if err != nil {
		return err
	}
	stepID, err := httpx.PathID(r, "stepId")
	if err != nil {
		return err
	}
	var req dto.DecisionRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		return err
	}
	d, err := h.docs.Decide(r.Context(), middleware.UserID(r.Context()), docID, stepID, req)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, d)
	return nil
}
