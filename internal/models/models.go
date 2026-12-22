// Package models описывает сущности предметной области (строки таблиц БД).
package models

import "time"

const (
	StatusDraft    = "draft"
	StatusInReview = "in_review"
	StatusApproved = "approved"
	StatusRejected = "rejected"

	DecisionPending  = "pending"
	DecisionApproved = "approved"
	DecisionRejected = "rejected"
)

type User struct {
	ID           int64
	Username     string
	PasswordHash string
	FullName     string
	CreatedAt    time.Time
}

type Document struct {
	ID        int64
	Title     string
	Content   string
	Status    string
	AuthorID  int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ApprovalStep — один согласующий в маршруте документа; шаги идут по Order.
type ApprovalStep struct {
	ID         int64
	DocumentID int64
	ApproverID int64
	Order      int
	Decision   string
	Comment    string
	DecidedAt  *time.Time
}
