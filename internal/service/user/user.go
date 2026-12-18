package user

import (
	"context"
	"fmt"

	"user-api/internal/constant/entities"
	"user-api/internal/storage"
)

type UserService struct {
	repository storage.UserRepository
}

func NewUserService(repository storage.UserRepository) *UserService {
	return &UserService{
		repository: repository,
	}
}

func validateUser(user *entities.User) error {
	if user == nil {
		return fmt.Errorf("user cannot be nil")
	}

	if user.Name == "" {
		return fmt.Errorf("user name is required")
	}

	if user.Email == "" {
		return fmt.Errorf("user email is required")
	}

	if user.Age != nil && *user.Age < 0 {
		return fmt.Errorf("age cannot be negative")
	}

	return nil
}

func (s *UserService) Create(
	ctx context.Context,
	user *entities.User,
) (*entities.User, error) {
	if err := validateUser(user); err != nil {
		return nil, err
	}

	if user.PasswordHash == "" {
		return nil, fmt.Errorf("password hash is required")
	}

	return s.repository.Create(ctx, user)
}

func (s *UserService) GetByID(
	ctx context.Context,
	id int64,
) (*entities.User, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid user ID")
	}

	return s.repository.GetByID(ctx, id)
}

func (s *UserService) GetByEmail(
	ctx context.Context,
	email string,
) (*entities.User, error) {
	if email == "" {
		return nil, fmt.Errorf("email is required")
	}

	return s.repository.GetByEmail(ctx, email)
}

func (s *UserService) GetAll(
	ctx context.Context,
) ([]entities.User, error) {
	return s.repository.GetAll(ctx)
}

func (s *UserService) Update(
	ctx context.Context,
	user *entities.User,
) error {
	if err := validateUser(user); err != nil {
		return err
	}

	if user.ID <= 0 {
		return fmt.Errorf("invalid user ID")
	}

	return s.repository.Update(ctx, user)
}

func (s *UserService) Delete(
	ctx context.Context,
	id int64,
) error {
	if id <= 0 {
		return fmt.Errorf("invalid user ID")
	}

	return s.repository.Delete(ctx, id)
}
