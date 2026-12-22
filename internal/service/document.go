package service

import (
	"context"

	"docflow/internal/apperr"
	"docflow/internal/dto"
	"docflow/internal/models"
	"docflow/internal/repository"
)

type DocumentService struct {
	docs  repository.DocumentRepository
	steps repository.StepRepository
	users repository.UserRepository
}

func NewDocumentService(d repository.DocumentRepository, s repository.StepRepository, u repository.UserRepository) *DocumentService {
	return &DocumentService{d, s, u}
}

func (s *DocumentService) Create(ctx context.Context, userID int64, req dto.DocumentRequest) (dto.DocumentResponse, error) {
	if err := req.Validate(); err != nil {
		return dto.DocumentResponse{}, err
	}
	d := models.Document{Title: req.Title, Content: req.Content, Status: models.StatusDraft, AuthorID: userID}
	if err := s.docs.Create(ctx, &d); err != nil {
		return dto.DocumentResponse{}, err
	}
	return dto.NewDocumentResponse(d, nil), nil
}

func (s *DocumentService) List(ctx context.Context, userID int64, status string) ([]dto.DocumentResponse, error) {
	if status != "" && !validStatus(status) {
		return nil, apperr.Validation("status: draft, in_review, approved или rejected")
	}
	docs, err := s.docs.ListVisible(ctx, userID, status)
	if err != nil {
		return nil, err
	}
	out := make([]dto.DocumentResponse, 0, len(docs))
	for _, d := range docs {
		out = append(out, dto.NewDocumentResponse(d, nil))
	}
	return out, nil
}

func (s *DocumentService) Get(ctx context.Context, userID, id int64) (dto.DocumentResponse, error) {
	d, steps, err := s.loadVisible(ctx, userID, id)
	if err != nil {
		return dto.DocumentResponse{}, err
	}
	return dto.NewDocumentResponse(d, steps), nil
}

func (s *DocumentService) Update(ctx context.Context, userID, id int64, req dto.DocumentRequest) (dto.DocumentResponse, error) {
	if err := req.Validate(); err != nil {
		return dto.DocumentResponse{}, err
	}
	d, err := s.authorDraft(ctx, userID, id)
	if err != nil {
		return dto.DocumentResponse{}, err
	}
	d.Title, d.Content = req.Title, req.Content
	if err := s.docs.Update(ctx, &d); err != nil {
		return dto.DocumentResponse{}, err
	}
	return dto.NewDocumentResponse(d, nil), nil
}

func (s *DocumentService) Delete(ctx context.Context, userID, id int64) error {
	if _, err := s.authorDraft(ctx, userID, id); err != nil {
		return err
	}
	return s.docs.Delete(ctx, id)
}

// AddStep добавляет согласующего в конец маршрута черновика.
func (s *DocumentService) AddStep(ctx context.Context, userID, docID int64, req dto.AddStepRequest) (dto.StepResponse, error) {
	if err := req.Validate(); err != nil {
		return dto.StepResponse{}, err
	}
	if _, err := s.authorDraft(ctx, userID, docID); err != nil {
		return dto.StepResponse{}, err
	}
	if req.ApproverID == userID {
		return dto.StepResponse{}, apperr.Validation("автор не может согласовывать собственный документ")
	}
	if _, err := s.users.GetByID(ctx, req.ApproverID); err != nil {
		return dto.StepResponse{}, err
	}
	step := models.ApprovalStep{DocumentID: docID, ApproverID: req.ApproverID}
	if err := s.steps.Add(ctx, &step); err != nil {
		return dto.StepResponse{}, err
	}
	return dto.NewStepResponse(step), nil
}

func (s *DocumentService) ListSteps(ctx context.Context, userID, docID int64) ([]dto.StepResponse, error) {
	_, steps, err := s.loadVisible(ctx, userID, docID)
	if err != nil {
		return nil, err
	}
	return dto.NewStepResponses(steps), nil
}

func (s *DocumentService) RemoveStep(ctx context.Context, userID, docID, stepID int64) error {
	if _, err := s.authorDraft(ctx, userID, docID); err != nil {
		return err
	}
	step, err := s.steps.GetByID(ctx, stepID)
	if err != nil {
		return err
	}
	if step.DocumentID != docID {
		return apperr.NotFound("approval step not found")
	}
	return s.steps.Delete(ctx, stepID)
}

// Submit отправляет черновик на согласование: draft -> in_review.
func (s *DocumentService) Submit(ctx context.Context, userID, id int64) (dto.DocumentResponse, error) {
	d, err := s.authorDraft(ctx, userID, id)
	if err != nil {
		return dto.DocumentResponse{}, err
	}
	steps, err := s.steps.ListByDocument(ctx, id)
	if err != nil {
		return dto.DocumentResponse{}, err
	}
	if len(steps) == 0 {
		return dto.DocumentResponse{}, apperr.Validation("добавьте хотя бы одного согласующего")
	}
	if err := s.docs.UpdateStatus(ctx, id, models.StatusInReview); err != nil {
		return dto.DocumentResponse{}, err
	}
	d.Status = models.StatusInReview
	return dto.NewDocumentResponse(d, steps), nil
}

// Decide — решение согласующего. Шаги идут строго по порядку маршрута;
// отклонение любым согласующим завершает согласование, одобрение последним — тоже.
func (s *DocumentService) Decide(ctx context.Context, userID, docID, stepID int64, req dto.DecisionRequest) (dto.DocumentResponse, error) {
	if err := req.Validate(); err != nil {
		return dto.DocumentResponse{}, err
	}
	d, err := s.docs.GetByID(ctx, docID)
	if err != nil {
		return dto.DocumentResponse{}, err
	}
	steps, err := s.steps.ListByDocument(ctx, docID)
	if err != nil {
		return dto.DocumentResponse{}, err
	}
	idx := -1
	for i, st := range steps {
		if st.ID == stepID {
			idx = i
		}
	}
	if idx < 0 {
		return dto.DocumentResponse{}, apperr.NotFound("approval step not found")
	}
	step := &steps[idx]
	if step.ApproverID != userID {
		return dto.DocumentResponse{}, apperr.Forbidden("этот шаг назначен другому согласующему")
	}
	if d.Status != models.StatusInReview {
		return dto.DocumentResponse{}, apperr.Conflict("документ не находится на согласовании")
	}
	if step.Decision != models.DecisionPending {
		return dto.DocumentResponse{}, apperr.Conflict("решение по шагу уже принято")
	}
	for _, prev := range steps[:idx] {
		if prev.Decision == models.DecisionPending {
			return dto.DocumentResponse{}, apperr.Conflict("очередь согласования ещё не дошла до вас")
		}
	}

	step.Decision, step.Comment = req.Decision, req.Comment
	newStatus := models.StatusInReview
	switch {
	case req.Decision == models.DecisionRejected:
		newStatus = models.StatusRejected
	case idx == len(steps)-1:
		newStatus = models.StatusApproved
	}
	if err := s.steps.Decide(ctx, step, newStatus); err != nil {
		return dto.DocumentResponse{}, err
	}
	d.Status = newStatus
	return dto.NewDocumentResponse(d, steps), nil
}

// loadVisible возвращает документ с маршрутом, если он доступен пользователю.
// Чужие документы скрываются под 404, чтобы не раскрывать их существование.
func (s *DocumentService) loadVisible(ctx context.Context, userID, id int64) (models.Document, []models.ApprovalStep, error) {
	d, err := s.docs.GetByID(ctx, id)
	if err != nil {
		return d, nil, err
	}
	steps, err := s.steps.ListByDocument(ctx, id)
	if err != nil {
		return d, nil, err
	}
	if d.AuthorID == userID {
		return d, steps, nil
	}
	if d.Status != models.StatusDraft {
		for _, st := range steps {
			if st.ApproverID == userID {
				return d, steps, nil
			}
		}
	}
	return d, nil, apperr.NotFound("document not found")
}

// authorDraft загружает документ и проверяет: пользователь — автор, статус — draft.
func (s *DocumentService) authorDraft(ctx context.Context, userID, id int64) (models.Document, error) {
	d, _, err := s.loadVisible(ctx, userID, id)
	if err != nil {
		return d, err
	}
	if d.AuthorID != userID {
		return d, apperr.Forbidden("только автор может изменять документ")
	}
	if d.Status != models.StatusDraft {
		return d, apperr.Conflict("документ уже отправлен на согласование")
	}
	return d, nil
}

func validStatus(s string) bool {
	switch s {
	case models.StatusDraft, models.StatusInReview, models.StatusApproved, models.StatusRejected:
		return true
	}
	return false
}
