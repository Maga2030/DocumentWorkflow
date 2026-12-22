package service

import (
	"context"
	"testing"

	"docflow/internal/apperr"
	"docflow/internal/dto"
	"docflow/internal/models"
)

type env struct {
	svc            *DocumentService
	store          *fakeStore
	author, a1, a2 int64
	ctx            context.Context
}

func newEnv(t *testing.T) *env {
	t.Helper()
	users, store := newFakeUsers(), newFakeStore()
	ids := make([]int64, 3)
	for i, n := range []string{"author", "approver1", "approver2"} {
		u := models.User{Username: n}
		if err := users.Create(context.Background(), &u); err != nil {
			t.Fatal(err)
		}
		ids[i] = u.ID
	}
	return &env{NewDocumentService(store, fakeSteps{store}, users), store, ids[0], ids[1], ids[2], context.Background()}
}

func wantKind(t *testing.T, err error, kind apperr.Kind) {
	t.Helper()
	e, ok := apperr.As(err)
	if !ok || e.Kind != kind {
		t.Fatalf("ожидалась ошибка вида %v, получено %v", kind, err)
	}
}

// documentWithRoute создаёт черновик с двумя согласующими.
func (e *env) documentWithRoute(t *testing.T) (docID int64, steps []dto.StepResponse) {
	t.Helper()
	d, err := e.svc.Create(e.ctx, e.author, dto.DocumentRequest{Title: "Приказ"})
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range []int64{e.a1, e.a2} {
		if _, err := e.svc.AddStep(e.ctx, e.author, d.ID, dto.AddStepRequest{ApproverID: a}); err != nil {
			t.Fatal(err)
		}
	}
	steps, _ = e.svc.ListSteps(e.ctx, e.author, d.ID)
	return d.ID, steps
}

func TestCreateValidation(t *testing.T) {
	e := newEnv(t)
	_, err := e.svc.Create(e.ctx, e.author, dto.DocumentRequest{Title: "   "})
	wantKind(t, err, apperr.KindValidation)
}

func TestSubmitWithoutStepsFails(t *testing.T) {
	e := newEnv(t)
	d, _ := e.svc.Create(e.ctx, e.author, dto.DocumentRequest{Title: "Договор"})
	_, err := e.svc.Submit(e.ctx, e.author, d.ID)
	wantKind(t, err, apperr.KindValidation)
}

func TestAuthorCannotApproveOwnDocument(t *testing.T) {
	e := newEnv(t)
	d, _ := e.svc.Create(e.ctx, e.author, dto.DocumentRequest{Title: "Договор"})
	_, err := e.svc.AddStep(e.ctx, e.author, d.ID, dto.AddStepRequest{ApproverID: e.author})
	wantKind(t, err, apperr.KindValidation)
}

func TestDuplicateApproverConflict(t *testing.T) {
	e := newEnv(t)
	d, _ := e.svc.Create(e.ctx, e.author, dto.DocumentRequest{Title: "Договор"})
	e.svc.AddStep(e.ctx, e.author, d.ID, dto.AddStepRequest{ApproverID: e.a1})
	_, err := e.svc.AddStep(e.ctx, e.author, d.ID, dto.AddStepRequest{ApproverID: e.a1})
	wantKind(t, err, apperr.KindConflict)
}

func TestFullApprovalFlow(t *testing.T) {
	e := newEnv(t)
	id, steps := e.documentWithRoute(t)
	if _, err := e.svc.Submit(e.ctx, e.author, id); err != nil {
		t.Fatal(err)
	}
	d, err := e.svc.Decide(e.ctx, e.a1, id, steps[0].ID, dto.DecisionRequest{Decision: "approved"})
	if err != nil || d.Status != models.StatusInReview {
		t.Fatalf("после первого одобрения ожидался in_review: %v %v", d.Status, err)
	}
	d, err = e.svc.Decide(e.ctx, e.a2, id, steps[1].ID, dto.DecisionRequest{Decision: "approved"})
	if err != nil || d.Status != models.StatusApproved {
		t.Fatalf("после последнего одобрения ожидался approved: %v %v", d.Status, err)
	}
}

func TestRejectFinishesWorkflow(t *testing.T) {
	e := newEnv(t)
	id, steps := e.documentWithRoute(t)
	e.svc.Submit(e.ctx, e.author, id)
	d, err := e.svc.Decide(e.ctx, e.a1, id, steps[0].ID, dto.DecisionRequest{Decision: "rejected", Comment: "Ошибки в тексте"})
	if err != nil || d.Status != models.StatusRejected {
		t.Fatalf("ожидался rejected: %v %v", d.Status, err)
	}
}

func TestRejectRequiresComment(t *testing.T) {
	e := newEnv(t)
	id, steps := e.documentWithRoute(t)
	e.svc.Submit(e.ctx, e.author, id)
	_, err := e.svc.Decide(e.ctx, e.a1, id, steps[0].ID, dto.DecisionRequest{Decision: "rejected"})
	wantKind(t, err, apperr.KindValidation)
}

func TestDecisionOutOfTurnConflict(t *testing.T) {
	e := newEnv(t)
	id, steps := e.documentWithRoute(t)
	e.svc.Submit(e.ctx, e.author, id)
	_, err := e.svc.Decide(e.ctx, e.a2, id, steps[1].ID, dto.DecisionRequest{Decision: "approved"})
	wantKind(t, err, apperr.KindConflict)
}

func TestDecisionByWrongUserForbidden(t *testing.T) {
	e := newEnv(t)
	id, steps := e.documentWithRoute(t)
	e.svc.Submit(e.ctx, e.author, id)
	_, err := e.svc.Decide(e.ctx, e.a2, id, steps[0].ID, dto.DecisionRequest{Decision: "approved"})
	wantKind(t, err, apperr.KindForbidden)
}

func TestSecondDecisionConflict(t *testing.T) {
	e := newEnv(t)
	id, steps := e.documentWithRoute(t)
	e.svc.Submit(e.ctx, e.author, id)
	e.svc.Decide(e.ctx, e.a1, id, steps[0].ID, dto.DecisionRequest{Decision: "approved"})
	_, err := e.svc.Decide(e.ctx, e.a1, id, steps[0].ID, dto.DecisionRequest{Decision: "approved"})
	wantKind(t, err, apperr.KindConflict)
}

func TestSubmittedDocumentIsReadOnly(t *testing.T) {
	e := newEnv(t)
	id, _ := e.documentWithRoute(t)
	e.svc.Submit(e.ctx, e.author, id)
	_, err := e.svc.Update(e.ctx, e.author, id, dto.DocumentRequest{Title: "Новое"})
	wantKind(t, err, apperr.KindConflict)
	wantKind(t, e.svc.Delete(e.ctx, e.author, id), apperr.KindConflict)
}

func TestOnlyAuthorEditsAndOthersCannotSeeDraft(t *testing.T) {
	e := newEnv(t)
	id, _ := e.documentWithRoute(t)
	_, err := e.svc.Get(e.ctx, e.a1, id) // согласующий не видит черновик
	wantKind(t, err, apperr.KindNotFound)
	_, err = e.svc.Update(e.ctx, e.a1, id, dto.DocumentRequest{Title: "Взлом"})
	wantKind(t, err, apperr.KindNotFound)

	e.svc.Submit(e.ctx, e.author, id)
	if _, err := e.svc.Get(e.ctx, e.a1, id); err != nil { // после отправки — видит
		t.Fatal(err)
	}
	_, err = e.svc.Update(e.ctx, e.a1, id, dto.DocumentRequest{Title: "Взлом"})
	wantKind(t, err, apperr.KindForbidden)
}

func TestListVisibleAndStatusFilter(t *testing.T) {
	e := newEnv(t)
	id, _ := e.documentWithRoute(t)
	if l, _ := e.svc.List(e.ctx, e.a1, ""); len(l) != 0 {
		t.Fatal("черновик не должен быть виден согласующему")
	}
	e.svc.Submit(e.ctx, e.author, id)
	if l, _ := e.svc.List(e.ctx, e.a1, "in_review"); len(l) != 1 {
		t.Fatal("документ на согласовании должен быть виден согласующему")
	}
	_, err := e.svc.List(e.ctx, e.a1, "bogus")
	wantKind(t, err, apperr.KindValidation)
}
