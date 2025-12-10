package products

import (
	"context"

	"github.com/google/uuid"
)

// ProductService defines the interface for product business logic
type ProductService interface {
	Create(ctx context.Context, dto *CreateProductDTO) (*ProductDTO, error)
	GetByID(ctx context.Context, id uuid.UUID) (*ProductDTO, error)
	List(ctx context.Context, page, pageSize int, categoryID *uuid.UUID) ([]*ProductDTO, int64, error)
	Update(ctx context.Context, id uuid.UUID, dto *UpdateProductDTO) (*ProductDTO, error)
	Delete(ctx context.Context, id uuid.UUID) error
	UpdateStock(ctx context.Context, id uuid.UUID, dto *UpdateStockDTO) (*ProductDTO, error)
}

// ProductRepository defines the interface for product data access
type ProductRepository interface {
	Create(ctx context.Context, product *Product) error
	GetByID(ctx context.Context, id uuid.UUID) (*Product, error)
	List(ctx context.Context, limit, offset int, categoryID *uuid.UUID) ([]*Product, error)
	CountAll(ctx context.Context, categoryID *uuid.UUID) (int64, error)
	Update(ctx context.Context, product *Product) error
	Delete(ctx context.Context, id uuid.UUID) error
	UpdateStock(ctx context.Context, id uuid.UUID, quantity int) error
}
