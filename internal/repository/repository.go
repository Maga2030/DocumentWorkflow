// Package repository — слой доступа к данным: интерфейсы и реализации для PostgreSQL.
package repository

import (
	"context"

	"docflow/internal/models"
)

type UserRepository interface {
	Create(ctx context.Context, u *models.User) error
	GetByID(ctx context.Context, id int64) (models.User, error)
	GetByUsername(ctx context.Context, username string) (models.User, error)
	List(ctx context.Context) ([]models.User, error)
}

type DocumentRepository interface {
	Create(ctx context.Context, d *models.Document) error
	GetByID(ctx context.Context, id int64) (models.Document, error)
	// ListVisible возвращает документы автора и документы, где пользователь
	// назначен согласующим (кроме черновиков). Пустой status — без фильтра.
	ListVisible(ctx context.Context, userID int64, status string) ([]models.Document, error)
	Update(ctx context.Context, d *models.Document) error
	UpdateStatus(ctx context.Context, id int64, status string) error
	Delete(ctx context.Context, id int64) error
}

type StepRepository interface {
	// Add добавляет согласующего в конец маршрута; Order и ID заполняются.
	Add(ctx context.Context, s *models.ApprovalStep) error
	ListByDocument(ctx context.Context, documentID int64) ([]models.ApprovalStep, error)
	GetByID(ctx context.Context, id int64) (models.ApprovalStep, error)
	Delete(ctx context.Context, id int64) error
	// Decide атомарно сохраняет решение шага и новый статус документа.
	Decide(ctx context.Context, s *models.ApprovalStep, docStatus string) error
}
