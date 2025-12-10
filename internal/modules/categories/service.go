package categories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ArkjuniorK/gofiber-boilerplate/internal/common/errors"
)

// Service handles category business logic
type Service struct {
	repo *Repository
}

// NewService creates a new category service
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Create creates a new category
func (s *Service) Create(ctx context.Context, req CreateCategoryRequest) (*Category, error) {
	// Validate parent exists if provided
	if req.ParentID != nil {
		_, err := s.repo.GetByID(ctx, *req.ParentID)
		if err != nil {
			if err == pgx.ErrNoRows {
				return nil, errors.BadRequest("parent category not found")
			}
			return nil, errors.Wrap(err, errors.ErrCodeInternal, "failed to verify parent category")
		}
	}

	category := &Category{
		ID:          uuid.New(),
		Name:        req.Name,
		Description: req.Description,
		ParentID:    req.ParentID,
		IsActive:    req.IsActive,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.repo.Create(ctx, category); err != nil {
		return nil, errors.Wrap(err, errors.ErrCodeInternal, "failed to create category")
	}

	return category, nil
}

// GetByID retrieves a category by ID
func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*Category, error) {
	category, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.NotFound("category not found")
		}
		return nil, errors.Wrap(err, errors.ErrCodeInternal, "failed to get category")
	}

	return category, nil
}

// List retrieves categories with optional parent filter
func (s *Service) List(ctx context.Context, parentID *uuid.UUID, activeOnly bool) ([]*Category, error) {
	categories, err := s.repo.List(ctx, parentID, activeOnly)
	if err != nil {
		return nil, errors.Wrap(err, errors.ErrCodeInternal, "failed to list categories")
	}

	return categories, nil
}

// GetChildren retrieves child categories
func (s *Service) GetChildren(ctx context.Context, parentID uuid.UUID) ([]*Category, error) {
	children, err := s.repo.GetChildren(ctx, parentID)
	if err != nil {
		return nil, errors.Wrap(err, errors.ErrCodeInternal, "failed to get child categories")
	}

	return children, nil
}

// Update updates a category
func (s *Service) Update(ctx context.Context, id uuid.UUID, req UpdateCategoryRequest) (*Category, error) {
	category, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.NotFound("category not found")
		}
		return nil, errors.Wrap(err, errors.ErrCodeInternal, "failed to get category")
	}

	// Prevent circular references
	if req.ParentID != nil && *req.ParentID == id {
		return nil, errors.BadRequest("category cannot be its own parent")
	}

	// Validate parent exists if provided
	if req.ParentID != nil {
		_, err := s.repo.GetByID(ctx, *req.ParentID)
		if err != nil {
			if err == pgx.ErrNoRows {
				return nil, errors.BadRequest("parent category not found")
			}
			return nil, errors.Wrap(err, errors.ErrCodeInternal, "failed to verify parent category")
		}
	}

	// Update only provided fields
	if req.Name != nil {
		category.Name = *req.Name
	}
	if req.Description != nil {
		category.Description = *req.Description
	}
	if req.ParentID != nil {
		category.ParentID = req.ParentID
	}
	if req.IsActive != nil {
		category.IsActive = *req.IsActive
	}

	category.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, category); err != nil {
		return nil, errors.Wrap(err, errors.ErrCodeInternal, "failed to update category")
	}

	return category, nil
}

// Delete deletes a category
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return errors.NotFound("category not found")
		}
		return errors.Wrap(err, errors.ErrCodeInternal, "failed to get category")
	}

	// Check if category has children
	children, err := s.repo.GetChildren(ctx, id)
	if err != nil {
		return errors.Wrap(err, errors.ErrCodeInternal, "failed to check for child categories")
	}

	if len(children) > 0 {
		return errors.BadRequest("cannot delete category with child categories")
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return errors.Wrap(err, errors.ErrCodeInternal, "failed to delete category")
	}

	return nil
}
