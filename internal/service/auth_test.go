package service

import (
	"context"
	"testing"

	"docflow/internal/apperr"
	"docflow/internal/dto"
)

type stubTokens struct{}

func (stubTokens) Issue(id int64) (string, int, error) { return "token", 3600, nil }

func TestRegisterAndLogin(t *testing.T) {
	ctx := context.Background()
	users := newFakeUsers()
	svc := NewAuthService(users, stubTokens{})
	req := dto.RegisterRequest{Username: "ivanov", Password: "Password123!", FullName: "Иванов Иван"}

	u, err := svc.Register(ctx, req)
	if err != nil || u.ID == 0 {
		t.Fatalf("регистрация: %v", err)
	}
	if stored, _ := users.GetByID(ctx, u.ID); stored.PasswordHash == req.Password || stored.PasswordHash == "" {
		t.Fatal("пароль должен храниться только в виде хеша")
	}
	_, err = svc.Register(ctx, req)
	wantKind(t, err, apperr.KindConflict)

	tok, err := svc.Login(ctx, dto.LoginRequest{Username: "ivanov", Password: "Password123!"})
	if err != nil || tok.AccessToken == "" || tok.TokenType != "Bearer" {
		t.Fatalf("вход: %v", err)
	}
	_, err = svc.Login(ctx, dto.LoginRequest{Username: "ivanov", Password: "wrong-password"})
	wantKind(t, err, apperr.KindUnauthorized)
	_, err = svc.Login(ctx, dto.LoginRequest{Username: "nobody", Password: "whatever123"})
	wantKind(t, err, apperr.KindUnauthorized)
}

func TestRegisterValidation(t *testing.T) {
	svc := NewAuthService(newFakeUsers(), stubTokens{})
	for _, r := range []dto.RegisterRequest{
		{Username: "ab", Password: "Password123!", FullName: "X"},
		{Username: "ivanov", Password: "short", FullName: "X"},
		{Username: "ivanov", Password: "Password123!", FullName: " "},
	} {
		_, err := svc.Register(context.Background(), r)
		wantKind(t, err, apperr.KindValidation)
	}
}
