package service

import (
	"context"
	"sort"
	"time"

	"docflow/internal/apperr"
	"docflow/internal/models"
)

// Фейковые репозитории в памяти — позволяют тестировать бизнес-логику без БД.

type fakeUsers struct {
	byID map[int64]models.User
	next int64
}

func newFakeUsers() *fakeUsers { return &fakeUsers{byID: map[int64]models.User{}} }

func (f *fakeUsers) Create(_ context.Context, u *models.User) error {
	for _, x := range f.byID {
		if x.Username == u.Username {
			return apperr.Conflict("username already exists")
		}
	}
	f.next++
	u.ID = f.next
	f.byID[u.ID] = *u
	return nil
}
func (f *fakeUsers) GetByID(_ context.Context, id int64) (models.User, error) {
	if u, ok := f.byID[id]; ok {
		return u, nil
	}
	return models.User{}, apperr.NotFound("user not found")
}
func (f *fakeUsers) GetByUsername(_ context.Context, name string) (models.User, error) {
	for _, u := range f.byID {
		if u.Username == name {
			return u, nil
		}
	}
	return models.User{}, apperr.NotFound("user not found")
}
func (f *fakeUsers) List(context.Context) ([]models.User, error) {
	out := []models.User{}
	for _, u := range f.byID {
		out = append(out, u)
	}
	return out, nil
}

type fakeStore struct {
	docs  map[int64]models.Document
	steps map[int64]models.ApprovalStep
	next  int64
}

func newFakeStore() *fakeStore {
	return &fakeStore{docs: map[int64]models.Document{}, steps: map[int64]models.ApprovalStep{}}
}

func (f *fakeStore) Create(_ context.Context, d *models.Document) error {
	f.next++
	d.ID, d.CreatedAt, d.UpdatedAt = f.next, time.Now(), time.Now()
	f.docs[d.ID] = *d
	return nil
}
func (f *fakeStore) GetByID(_ context.Context, id int64) (models.Document, error) {
	if d, ok := f.docs[id]; ok {
		return d, nil
	}
	return models.Document{}, apperr.NotFound("document not found")
}
func (f *fakeStore) ListVisible(_ context.Context, userID int64, status string) ([]models.Document, error) {
	out := []models.Document{}
	for _, d := range f.docs {
		if status != "" && d.Status != status {
			continue
		}
		visible := d.AuthorID == userID
		for _, s := range f.steps {
			if s.DocumentID == d.ID && s.ApproverID == userID && d.Status != models.StatusDraft {
				visible = true
			}
		}
		if visible {
			out = append(out, d)
		}
	}
	return out, nil
}
func (f *fakeStore) Update(_ context.Context, d *models.Document) error {
	f.docs[d.ID] = *d
	return nil
}
func (f *fakeStore) UpdateStatus(_ context.Context, id int64, st string) error {
	d := f.docs[id]
	d.Status = st
	f.docs[id] = d
	return nil
}
func (f *fakeStore) Delete(_ context.Context, id int64) error { delete(f.docs, id); return nil }

func (f *fakeStore) Add(_ context.Context, s *models.ApprovalStep) error {
	order := 1
	for _, x := range f.steps {
		if x.DocumentID == s.DocumentID {
			if x.ApproverID == s.ApproverID {
				return apperr.Conflict("approver already in route")
			}
			order++
		}
	}
	f.next++
	s.ID, s.Order, s.Decision = f.next, order, models.DecisionPending
	f.steps[s.ID] = *s
	return nil
}
func (f *fakeStore) ListByDocument(_ context.Context, docID int64) ([]models.ApprovalStep, error) {
	out := []models.ApprovalStep{}
	for _, s := range f.steps {
		if s.DocumentID == docID {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Order < out[j].Order })
	return out, nil
}
func (f *fakeStore) GetStepByID(id int64) (models.ApprovalStep, error) {
	if s, ok := f.steps[id]; ok {
		return s, nil
	}
	return models.ApprovalStep{}, apperr.NotFound("approval step not found")
}
func (f *fakeStore) DeleteStep(id int64) error { delete(f.steps, id); return nil }
func (f *fakeStore) Decide(_ context.Context, s *models.ApprovalStep, docStatus string) error {
	f.steps[s.ID] = *s
	return f.UpdateStatus(context.Background(), s.DocumentID, docStatus)
}

// fakeSteps подменяет имена методов шагов, которые конфликтуют с методами документов.
type fakeSteps struct{ *fakeStore }

func (f fakeSteps) GetByID(_ context.Context, id int64) (models.ApprovalStep, error) {
	return f.GetStepByID(id)
}
func (f fakeSteps) Delete(_ context.Context, id int64) error { return f.DeleteStep(id) }
