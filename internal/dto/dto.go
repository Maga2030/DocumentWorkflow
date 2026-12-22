// Package dto содержит модели запросов и ответов API, отделённые от сущностей БД.
package dto

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"docflow/internal/apperr"
	"docflow/internal/models"
)

var usernameRe = regexp.MustCompile(`^[a-zA-Z0-9_]{3,50}$`)

type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	FullName string `json:"full_name"`
}

func (r *RegisterRequest) Validate() error {
	r.FullName = strings.TrimSpace(r.FullName)
	switch {
	case !usernameRe.MatchString(r.Username):
		return apperr.Validation("username: 3-50 латинских букв, цифр или _")
	case len(r.Password) < 8 || len(r.Password) > 72:
		return apperr.Validation("password: от 8 до 72 байт")
	case r.FullName == "" || utf8.RuneCountInString(r.FullName) > 150:
		return apperr.Validation("full_name: от 1 до 150 символов")
	}
	return nil
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

type UserResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	FullName string `json:"full_name"`
}

func NewUserResponse(u models.User) UserResponse {
	return UserResponse{ID: u.ID, Username: u.Username, FullName: u.FullName}
}

type DocumentRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

func (r *DocumentRequest) Validate() error {
	r.Title = strings.TrimSpace(r.Title)
	if r.Title == "" || utf8.RuneCountInString(r.Title) > 200 {
		return apperr.Validation("title: от 1 до 200 символов")
	}
	if utf8.RuneCountInString(r.Content) > 100000 {
		return apperr.Validation("content: не более 100000 символов")
	}
	return nil
}

type AddStepRequest struct {
	ApproverID int64 `json:"approver_id"`
}

func (r *AddStepRequest) Validate() error {
	if r.ApproverID <= 0 {
		return apperr.Validation("approver_id: положительное число")
	}
	return nil
}

type DecisionRequest struct {
	Decision string `json:"decision"`
	Comment  string `json:"comment"`
}

func (r *DecisionRequest) Validate() error {
	r.Comment = strings.TrimSpace(r.Comment)
	switch r.Decision {
	case models.DecisionApproved:
	case models.DecisionRejected:
		if r.Comment == "" {
			return apperr.Validation("comment: при отклонении укажите причину")
		}
	default:
		return apperr.Validation("decision: approved или rejected")
	}
	return nil
}

type StepResponse struct {
	ID         int64      `json:"id"`
	ApproverID int64      `json:"approver_id"`
	Order      int        `json:"order"`
	Decision   string     `json:"decision"`
	Comment    string     `json:"comment,omitempty"`
	DecidedAt  *time.Time `json:"decided_at,omitempty"`
}

func NewStepResponse(s models.ApprovalStep) StepResponse {
	return StepResponse{s.ID, s.ApproverID, s.Order, s.Decision, s.Comment, s.DecidedAt}
}

func NewStepResponses(steps []models.ApprovalStep) []StepResponse {
	out := make([]StepResponse, 0, len(steps))
	for _, s := range steps {
		out = append(out, NewStepResponse(s))
	}
	return out
}

type DocumentResponse struct {
	ID        int64          `json:"id"`
	Title     string         `json:"title"`
	Content   string         `json:"content"`
	Status    string         `json:"status"`
	AuthorID  int64          `json:"author_id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	Steps     []StepResponse `json:"steps,omitempty"`
}

func NewDocumentResponse(d models.Document, steps []models.ApprovalStep) DocumentResponse {
	r := DocumentResponse{d.ID, d.Title, d.Content, d.Status, d.AuthorID, d.CreatedAt, d.UpdatedAt, nil}
	if len(steps) > 0 {
		r.Steps = NewStepResponses(steps)
	}
	return r
}
