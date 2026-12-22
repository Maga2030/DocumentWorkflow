package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/lib/pq"

	"docflow/internal/apperr"
	"docflow/internal/models"
)

// mapErr переводит ошибки PostgreSQL в ошибки приложения;
// детали БД клиенту не раскрываются.
func mapErr(err error, notFound, conflict string) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return apperr.NotFound(notFound)
	}
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		switch pqErr.Code {
		case "23505":
			return apperr.Conflict(conflict)
		case "23503":
			return apperr.NotFound(notFound)
		}
	}
	return err
}

// ---------- users ----------

type UserRepo struct{ db *sql.DB }

func NewUserRepo(db *sql.DB) *UserRepo { return &UserRepo{db} }

const userCols = `id, username, password_hash, full_name, created_at`

func scanUser(row interface{ Scan(...any) error }) (u models.User, err error) {
	err = row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.FullName, &u.CreatedAt)
	return u, err
}

func (r *UserRepo) Create(ctx context.Context, u *models.User) error {
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO users (username, password_hash, full_name) VALUES ($1, $2, $3) RETURNING id, created_at`,
		u.Username, u.PasswordHash, u.FullName).Scan(&u.ID, &u.CreatedAt)
	return mapErr(err, "user not found", "username already exists")
}

func (r *UserRepo) GetByID(ctx context.Context, id int64) (models.User, error) {
	u, err := scanUser(r.db.QueryRowContext(ctx, `SELECT `+userCols+` FROM users WHERE id = $1`, id))
	return u, mapErr(err, "user not found", "")
}

func (r *UserRepo) GetByUsername(ctx context.Context, username string) (models.User, error) {
	u, err := scanUser(r.db.QueryRowContext(ctx, `SELECT `+userCols+` FROM users WHERE username = $1`, username))
	return u, mapErr(err, "user not found", "")
}

func (r *UserRepo) List(ctx context.Context) ([]models.User, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT `+userCols+` FROM users ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// ---------- documents ----------

type DocumentRepo struct{ db *sql.DB }

func NewDocumentRepo(db *sql.DB) *DocumentRepo { return &DocumentRepo{db} }

const docCols = `id, title, content, status, author_id, created_at, updated_at`

func scanDoc(row interface{ Scan(...any) error }) (d models.Document, err error) {
	err = row.Scan(&d.ID, &d.Title, &d.Content, &d.Status, &d.AuthorID, &d.CreatedAt, &d.UpdatedAt)
	return d, err
}

func (r *DocumentRepo) Create(ctx context.Context, d *models.Document) error {
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO documents (title, content, status, author_id) VALUES ($1, $2, $3, $4)
		 RETURNING id, created_at, updated_at`,
		d.Title, d.Content, d.Status, d.AuthorID).Scan(&d.ID, &d.CreatedAt, &d.UpdatedAt)
	return mapErr(err, "author not found", "document already exists")
}

func (r *DocumentRepo) GetByID(ctx context.Context, id int64) (models.Document, error) {
	d, err := scanDoc(r.db.QueryRowContext(ctx, `SELECT `+docCols+` FROM documents WHERE id = $1`, id))
	return d, mapErr(err, "document not found", "")
}

func (r *DocumentRepo) ListVisible(ctx context.Context, userID int64, status string) ([]models.Document, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+docCols+` FROM documents d
		 WHERE (d.author_id = $1 OR (d.status <> 'draft' AND EXISTS
		        (SELECT 1 FROM approval_steps s WHERE s.document_id = d.id AND s.approver_id = $1)))
		   AND ($2 = '' OR d.status = $2)
		 ORDER BY d.id DESC`, userID, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Document{}
	for rows.Next() {
		d, err := scanDoc(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *DocumentRepo) Update(ctx context.Context, d *models.Document) error {
	err := r.db.QueryRowContext(ctx,
		`UPDATE documents SET title = $1, content = $2, updated_at = now() WHERE id = $3 RETURNING updated_at`,
		d.Title, d.Content, d.ID).Scan(&d.UpdatedAt)
	return mapErr(err, "document not found", "")
}

func (r *DocumentRepo) UpdateStatus(ctx context.Context, id int64, status string) error {
	res, err := r.db.ExecContext(ctx, `UPDATE documents SET status = $1, updated_at = now() WHERE id = $2`, status, id)
	return affected(res, err, "document not found")
}

func (r *DocumentRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM documents WHERE id = $1`, id)
	return affected(res, err, "document not found")
}

func affected(res sql.Result, err error, notFound string) error {
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return apperr.NotFound(notFound)
	}
	return nil
}

// ---------- approval steps ----------

type StepRepo struct{ db *sql.DB }

func NewStepRepo(db *sql.DB) *StepRepo { return &StepRepo{db} }

const stepCols = `id, document_id, approver_id, step_order, decision, comment, decided_at`

func scanStep(row interface{ Scan(...any) error }) (s models.ApprovalStep, err error) {
	var decided sql.NullTime
	err = row.Scan(&s.ID, &s.DocumentID, &s.ApproverID, &s.Order, &s.Decision, &s.Comment, &decided)
	if decided.Valid {
		s.DecidedAt = &decided.Time
	}
	return s, err
}

func (r *StepRepo) Add(ctx context.Context, s *models.ApprovalStep) error {
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO approval_steps (document_id, approver_id, step_order)
		 SELECT $1, $2, COALESCE(MAX(step_order), 0) + 1 FROM approval_steps WHERE document_id = $1
		 RETURNING id, step_order, decision`,
		s.DocumentID, s.ApproverID).Scan(&s.ID, &s.Order, &s.Decision)
	return mapErr(err, "document or approver not found", "approver already in route")
}

func (r *StepRepo) ListByDocument(ctx context.Context, documentID int64) ([]models.ApprovalStep, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+stepCols+` FROM approval_steps WHERE document_id = $1 ORDER BY step_order`, documentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.ApprovalStep
	for rows.Next() {
		s, err := scanStep(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *StepRepo) GetByID(ctx context.Context, id int64) (models.ApprovalStep, error) {
	s, err := scanStep(r.db.QueryRowContext(ctx, `SELECT `+stepCols+` FROM approval_steps WHERE id = $1`, id))
	return s, mapErr(err, "approval step not found", "")
}

func (r *StepRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM approval_steps WHERE id = $1`, id)
	return affected(res, err, "approval step not found")
}

func (r *StepRepo) Decide(ctx context.Context, s *models.ApprovalStep, docStatus string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	err = tx.QueryRowContext(ctx,
		`UPDATE approval_steps SET decision = $1, comment = $2, decided_at = now()
		 WHERE id = $3 AND decision = 'pending' RETURNING decided_at`,
		s.Decision, s.Comment, s.ID).Scan(&s.DecidedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return apperr.Conflict("decision has already been made")
	}
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE documents SET status = $1, updated_at = now() WHERE id = $2`, docStatus, s.DocumentID); err != nil {
		return err
	}
	return tx.Commit()
}
