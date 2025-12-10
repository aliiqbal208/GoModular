package users

import (
	"context"
	"fmt"
	"strings"

	apperrors "github.com/ArkjuniorK/gofiber-boilerplate/internal/common/errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

// Service handles user business logic
type Service interface {
	Create(ctx context.Context, req *CreateUserRequest) (*UserResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (*UserResponse, error)
	List(ctx context.Context, page, perPage int) ([]*UserResponse, int64, error)
	Update(ctx context.Context, id uuid.UUID, req *UpdateUserRequest) (*UserResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
	ChangePassword(ctx context.Context, id uuid.UUID, req *ChangePasswordRequest) error
}

type service struct {
	repo Repository
}

// NewService creates a new user service
func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Create(ctx context.Context, req *CreateUserRequest) (*UserResponse, error) {
	// Check if user with email already exists
	existingUser, err := s.repo.GetByEmail(ctx, req.Email)
	if err == nil && existingUser != nil {
		return nil, apperrors.Conflict("User with this email already exists")
	}

	// Check if user with username already exists
	existingUser, err = s.repo.GetByUsername(ctx, req.Username)
	if err == nil && existingUser != nil {
		return nil, apperrors.Conflict("User with this username already exists")
	}

	// Hash password
	hashedPassword, err := hashPassword(req.Password)
	if err != nil {
		return nil, apperrors.Internal("Failed to hash password")
	}

	user := &User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: hashedPassword,
		FullName:     req.FullName,
		IsActive:     true,
	}

	if err := s.repo.Create(ctx, user); err != nil {
		// Check for unique constraint violation
		if pgErr, ok := err.(*pgconn.PgError); ok {
			if pgErr.Code == "23505" { // unique_violation
				if strings.Contains(pgErr.Message, "email") {
					return nil, apperrors.Conflict("User with this email already exists")
				}
				if strings.Contains(pgErr.Message, "username") {
					return nil, apperrors.Conflict("User with this username already exists")
				}
			}
		}
		return nil, apperrors.Wrap(err, apperrors.ErrCodeDatabase, "Failed to create user")
	}

	return user.ToResponse(), nil
}

func (s *service) GetByID(ctx context.Context, id uuid.UUID) (*UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return nil, apperrors.NotFound("User not found")
		}
		return nil, apperrors.Wrap(err, apperrors.ErrCodeDatabase, "Failed to get user")
	}

	return user.ToResponse(), nil
}

func (s *service) List(ctx context.Context, page, perPage int) ([]*UserResponse, int64, error) {
	// Validate pagination
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	offset := (page - 1) * perPage

	users, err := s.repo.List(ctx, perPage, offset)
	if err != nil {
		return nil, 0, apperrors.Wrap(err, apperrors.ErrCodeDatabase, "Failed to list users")
	}

	total, err := s.repo.Count(ctx)
	if err != nil {
		return nil, 0, apperrors.Wrap(err, apperrors.ErrCodeDatabase, "Failed to count users")
	}

	responses := make([]*UserResponse, len(users))
	for i, user := range users {
		responses[i] = user.ToResponse()
	}

	return responses, total, nil
}

func (s *service) Update(ctx context.Context, id uuid.UUID, req *UpdateUserRequest) (*UserResponse, error) {
	// Get existing user
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return nil, apperrors.NotFound("User not found")
		}
		return nil, apperrors.Wrap(err, apperrors.ErrCodeDatabase, "Failed to get user")
	}

	// Update fields if provided
	if req.Username != nil {
		user.Username = *req.Username
	}
	if req.Email != nil {
		user.Email = *req.Email
	}
	if req.FullName != nil {
		user.FullName = *req.FullName
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}

	if err := s.repo.Update(ctx, user); err != nil {
		// Check for unique constraint violation
		if pgErr, ok := err.(*pgconn.PgError); ok {
			if pgErr.Code == "23505" { // unique_violation
				if strings.Contains(pgErr.Message, "email") {
					return nil, apperrors.Conflict("User with this email already exists")
				}
				if strings.Contains(pgErr.Message, "username") {
					return nil, apperrors.Conflict("User with this username already exists")
				}
			}
		}
		return nil, apperrors.Wrap(err, apperrors.ErrCodeDatabase, "Failed to update user")
	}

	return user.ToResponse(), nil
}

func (s *service) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		if strings.Contains(err.Error(), "not found") {
			return apperrors.NotFound("User not found")
		}
		return apperrors.Wrap(err, apperrors.ErrCodeDatabase, "Failed to delete user")
	}

	return nil
}

func (s *service) ChangePassword(ctx context.Context, id uuid.UUID, req *ChangePasswordRequest) error {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return apperrors.NotFound("User not found")
		}
		return apperrors.Wrap(err, apperrors.ErrCodeDatabase, "Failed to get user")
	}

	// Verify old password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword)); err != nil {
		return apperrors.BadRequest("Invalid old password")
	}

	// Hash new password
	hashedPassword, err := hashPassword(req.NewPassword)
	if err != nil {
		return apperrors.Internal("Failed to hash password")
	}

	user.PasswordHash = hashedPassword

	if err := s.repo.Update(ctx, user); err != nil {
		return apperrors.Wrap(err, apperrors.ErrCodeDatabase, "Failed to update password")
	}

	return nil
}

// hashPassword hashes a password using bcrypt
func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %w", err)
	}
	return string(bytes), nil
}
