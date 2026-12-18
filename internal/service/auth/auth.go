package auth

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"user-api/internal/constant"
	"user-api/internal/constant/dto/request"
	"user-api/internal/constant/dto/response"
	"user-api/internal/constant/entities"
	apperrors "user-api/internal/constant/errors"
	"user-api/internal/service/token"
	userservice "user-api/internal/service/user"
	"user-api/internal/storage/cache/data_token"
)

type AuthService struct {
	userService       *userservice.UserService
	tokenService      *token.TokenService
	sessionRepository *data_token.Repository
}

func NewAuthService(
	userService *userservice.UserService,
	tokenService *token.TokenService,
	sessionRepository *data_token.Repository,
) *AuthService {
	return &AuthService{
		userService:       userService,
		tokenService:      tokenService,
		sessionRepository: sessionRepository,
	}
}

func (s *AuthService) Register(
	ctx context.Context,
	req request.RegisterRequest,
) (*response.AuthResponse, error) {
	if req.Name == "" || req.Email == "" || req.Password == "" {
		return nil, fmt.Errorf("name, email and password are required")
	}

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, fmt.Errorf("hashing password: %w", err)
	}

	user := &entities.User{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: string(passwordHash),
		Role:         constant.RoleUser,
		IsActive:     true,
	}

	createdUser, err := s.userService.Create(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("registering user: %w", err)
	}

	accessToken, refreshToken, _, err := s.createSession(ctx, createdUser)
	if err != nil {
		return nil, err
	}

	return &response.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         toUserResponse(createdUser),
	}, nil
}

func (s *AuthService) Login(
	ctx context.Context,
	req request.LoginRequest,
) (*response.AuthResponse, error) {
	user, err := s.userService.GetByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, apperrors.ErrUserNotFound) {
			return nil, apperrors.ErrInvalidCredentials
		}

		return nil, fmt.Errorf("getting user for login: %w", err)
	}

	if !user.IsActive {
		return nil, apperrors.ErrUnauthorized
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(req.Password),
	)
	if err != nil {
		return nil, apperrors.ErrInvalidCredentials
	}

	accessToken, refreshToken, _, err := s.createSession(ctx, user)
	if err != nil {
		return nil, err
	}

	return &response.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         toUserResponse(user),
	}, nil
}

func (s *AuthService) Refresh(
	ctx context.Context,
	refreshToken string,
) (*response.TokenResponse, error) {
	claims, err := s.tokenService.ValidateToken(
		refreshToken,
		constant.TokenTypeRefresh,
	)
	if err != nil {
		return nil, apperrors.ErrUnauthorized
	}

	exists, err := s.sessionRepository.Exists(
		ctx,
		claims.ID,
		claims.UserID,
	)
	if err != nil {
		return nil, fmt.Errorf("checking refresh session: %w", err)
	}

	if !exists {
		return nil, apperrors.ErrUnauthorized
	}

	user, err := s.userService.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, apperrors.ErrUnauthorized
	}

	if !user.IsActive {
		return nil, apperrors.ErrUnauthorized
	}

	accessToken, newRefreshToken, newRefreshID, err :=
		s.tokenService.GenerateTokenPair(user)
	if err != nil {
		return nil, fmt.Errorf("generating new tokens: %w", err)
	}

	err = s.sessionRepository.Save(
		ctx,
		newRefreshID,
		user.ID,
		s.tokenService.RefreshTokenDuration(),
	)
	if err != nil {
		return nil, fmt.Errorf("saving new refresh session: %w", err)
	}

	if err := s.sessionRepository.Delete(ctx, claims.ID); err != nil {
		_ = s.sessionRepository.Delete(ctx, newRefreshID)
		return nil, fmt.Errorf("removing old refresh session: %w", err)
	}

	return &response.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
	}, nil
}

func (s *AuthService) Logout(
	ctx context.Context,
	refreshToken string,
) error {
	claims, err := s.tokenService.ValidateToken(
		refreshToken,
		constant.TokenTypeRefresh,
	)
	if err != nil {
		return apperrors.ErrUnauthorized
	}

	exists, err := s.sessionRepository.Exists(
		ctx,
		claims.ID,
		claims.UserID,
	)
	if err != nil {
		return fmt.Errorf("checking refresh session: %w", err)
	}

	if !exists {
		return apperrors.ErrUnauthorized
	}

	if err := s.sessionRepository.Delete(ctx, claims.ID); err != nil {
		return fmt.Errorf("logging out: %w", err)
	}

	return nil
}

func (s *AuthService) createSession(
	ctx context.Context,
	user *entities.User,
) (string, string, string, error) {
	accessToken, refreshToken, refreshID, err :=
		s.tokenService.GenerateTokenPair(user)
	if err != nil {
		return "", "", "", fmt.Errorf("generating tokens: %w", err)
	}

	err = s.sessionRepository.Save(
		ctx,
		refreshID,
		user.ID,
		s.tokenService.RefreshTokenDuration(),
	)
	if err != nil {
		return "", "", "", fmt.Errorf("saving refresh session: %w", err)
	}

	return accessToken, refreshToken, refreshID, nil
}

func toUserResponse(user *entities.User) response.UserResponse {
	return response.UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Role:  user.Role,
	}
}
