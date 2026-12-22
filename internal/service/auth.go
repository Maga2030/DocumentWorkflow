// Package service — слой бизнес-логики. Не знает ни про HTTP, ни про SQL.
package service

import (
	"context"
	"errors"

	"golang.org/x/crypto/bcrypt"

	"docflow/internal/apperr"
	"docflow/internal/dto"
	"docflow/internal/models"
	"docflow/internal/repository"
)

type TokenIssuer interface {
	Issue(userID int64) (token string, expiresIn int, err error)
}

type AuthService struct {
	users  repository.UserRepository
	tokens TokenIssuer
}

func NewAuthService(users repository.UserRepository, tokens TokenIssuer) *AuthService {
	return &AuthService{users, tokens}
}

func (s *AuthService) Register(ctx context.Context, req dto.RegisterRequest) (dto.UserResponse, error) {
	if err := req.Validate(); err != nil {
		return dto.UserResponse{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return dto.UserResponse{}, err
	}
	u := models.User{Username: req.Username, PasswordHash: string(hash), FullName: req.FullName}
	if err := s.users.Create(ctx, &u); err != nil {
		return dto.UserResponse{}, err
	}
	return dto.NewUserResponse(u), nil
}

func (s *AuthService) Login(ctx context.Context, req dto.LoginRequest) (dto.TokenResponse, error) {
	bad := apperr.Unauthorized("invalid username or password")
	u, err := s.users.GetByUsername(ctx, req.Username)
	if err != nil {
		if e, ok := apperr.As(err); ok && e.Kind == apperr.KindNotFound {
			return dto.TokenResponse{}, bad
		}
		return dto.TokenResponse{}, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return dto.TokenResponse{}, bad
		}
		return dto.TokenResponse{}, err
	}
	token, exp, err := s.tokens.Issue(u.ID)
	if err != nil {
		return dto.TokenResponse{}, err
	}
	return dto.TokenResponse{AccessToken: token, TokenType: "Bearer", ExpiresIn: exp}, nil
}

type UserService struct{ users repository.UserRepository }

func NewUserService(users repository.UserRepository) *UserService { return &UserService{users} }

func (s *UserService) List(ctx context.Context) ([]dto.UserResponse, error) {
	list, err := s.users.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]dto.UserResponse, 0, len(list))
	for _, u := range list {
		out = append(out, dto.NewUserResponse(u))
	}
	return out, nil
}

func (s *UserService) Get(ctx context.Context, id int64) (dto.UserResponse, error) {
	u, err := s.users.GetByID(ctx, id)
	return dto.NewUserResponse(u), err
}
