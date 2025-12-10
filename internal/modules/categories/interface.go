package categories

import (
	"context"

	"github.com/google/uuid"
)

// CategoryService defines the interface for category business logic
type CategoryService interface {
	Create(ctx context.Context, dto *CreateCategoryDTO) (*CategoryDTO, error)
	GetByID(ctx context.Context, id uuid.UUID) (*CategoryDTO, error)
	List(ctx context.Context, page, pageSize int, parentID *uuid.UUID) ([]*CategoryDTO, int64, error)
	GetChildren(ctx context.Context, parentID uuid.UUID) ([]*CategoryDTO, error)
	Update(ctx context.Context, id uuid.UUID, dto *UpdateCategoryDTO) (*CategoryDTO, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// CategoryRepository defines the interface for category data access
type CategoryRepository interface {
	Create(ctx context.Context, category *Category) error
	GetByID(ctx context.Context, id uuid.UUID) (*Category, error)
	List(ctx context.Context, limit, offset int, parentID *uuid.UUID) ([]*Category, error)
	GetChildren(ctx context.Context, parentID uuid.UUID) ([]*Category, error)
	CountAll(ctx context.Context, parentID *uuid.UUID) (int64, error)
	Update(ctx context.Context, category *Category) error
	Delete(ctx context.Context, id uuid.UUID) error
}
