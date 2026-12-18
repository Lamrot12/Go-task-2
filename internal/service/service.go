package service

import (
	"context"

	"user-api/internal/constant/dto/request"
	"user-api/internal/constant/dto/response"
	"user-api/internal/constant/entities"
)

type UserService interface {
	Create(ctx context.Context, user *entities.User) (*entities.User, error)
	GetByID(ctx context.Context, id int64) (*entities.User, error)
	GetByEmail(ctx context.Context, email string) (*entities.User, error)
	GetAll(ctx context.Context) ([]entities.User, error)
	Update(ctx context.Context, user *entities.User) error
	Delete(ctx context.Context, id int64) error
}

type AuthService interface {
	Register(ctx context.Context, req request.RegisterRequest) (*response.AuthResponse, error)
	Login(ctx context.Context, req request.LoginRequest) (*response.AuthResponse, error)
	Refresh(ctx context.Context, req request.RefreshRequest) (*response.TokenResponse, error)
	Logout(ctx context.Context, req request.RefreshRequest) error
}
