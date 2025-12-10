package products

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ArkjuniorK/gofiber-boilerplate/internal/common/errors"
	"github.com/ArkjuniorK/gofiber-boilerplate/internal/events"
)

// Service handles product business logic and implements ProductService interface
type Service struct {
	repo     *Repository
	eventPub *events.EventPublisher
}

// Ensure Service implements ProductService interface
var _ ProductService = (*Service)(nil)

// NewService creates a new product service
func NewService(repo *Repository, eventPub *events.EventPublisher) *Service {
	return &Service{
		repo:     repo,
		eventPub: eventPub,
	}
}

// Create creates a new product
func (s *Service) Create(ctx context.Context, dto *CreateProductDTO) (*ProductDTO, error) {
	product := &Product{
		ID:          uuid.New(),
		Name:        dto.Name,
		Description: dto.Description,
		Price:       dto.Price,
		Stock:       dto.Stock,
		CategoryID:  dto.CategoryID,
		IsActive:    dto.IsActive,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.repo.Create(ctx, product); err != nil {
		return nil, errors.Wrap(err, errors.ErrCodeInternal, "failed to create product")
	}

	// Publish event (async, non-critical)
	if s.eventPub != nil {
		event := events.NewProductCreated(product.ID.String(), product.Name, product.Price, product.Stock, product.CategoryID.String())
		_ = s.eventPub.Publish(ctx, event) // Don't fail if event publishing fails
	}

	return toProductDTO(product), nil
}

// GetByID retrieves a product by ID
func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*ProductDTO, error) {
	product, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.NotFound("product not found")
		}
		return nil, errors.Wrap(err, errors.ErrCodeInternal, "failed to get product")
	}

	return toProductDTO(product), nil
}

// List retrieves products with pagination
func (s *Service) List(ctx context.Context, page, pageSize int, categoryID *uuid.UUID) ([]*ProductDTO, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	activeOnly := true

	products, err := s.repo.List(ctx, pageSize, offset, categoryID, activeOnly)
	if err != nil {
		return nil, 0, errors.Wrap(err, errors.ErrCodeInternal, "failed to list products")
	}

	total, err := s.repo.Count(ctx, categoryID, activeOnly)
	if err != nil {
		return nil, 0, errors.Wrap(err, errors.ErrCodeInternal, "failed to count products")
	}

	dtos := make([]*ProductDTO, len(products))
	for i, p := range products {
		dtos[i] = toProductDTO(p)
	}

	return dtos, total, nil
}

// Update updates a product
func (s *Service) Update(ctx context.Context, id uuid.UUID, dto *UpdateProductDTO) (*ProductDTO, error) {
	product, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.NotFound("product not found")
		}
		return nil, errors.Wrap(err, errors.ErrCodeInternal, "failed to get product")
	}

	// Update only provided fields
	if dto.Name != nil {
		product.Name = *dto.Name
	}
	if dto.Description != nil {
		product.Description = *dto.Description
	}
	if dto.Price != nil {
		product.Price = *dto.Price
	}
	if dto.Stock != nil {
		product.Stock = *dto.Stock
	}
	if dto.CategoryID != nil {
		product.CategoryID = dto.CategoryID
	}
	if dto.IsActive != nil {
		product.IsActive = *dto.IsActive
	}

	product.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, product); err != nil {
		return nil, errors.Wrap(err, errors.ErrCodeInternal, "failed to update product")
	}

	return toProductDTO(product), nil
}

// Delete deletes a product (soft delete)
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return errors.NotFound("product not found")
		}
		return errors.Wrap(err, errors.ErrCodeInternal, "failed to get product")
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return errors.Wrap(err, errors.ErrCodeInternal, "failed to delete product")
	}

	// Publish event
	if s.eventPub != nil {
		event := events.NewProductDeleted(id.String())
		_ = s.eventPub.Publish(ctx, event)
	}

	return nil
}

// UpdateStock updates product stock and returns the updated product
func (s *Service) UpdateStock(ctx context.Context, id uuid.UUID, dto *UpdateStockDTO) (*ProductDTO, error) {
	product, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.NotFound("product not found")
		}
		return nil, errors.Wrap(err, errors.ErrCodeInternal, "failed to get product")
	}

	if !product.IsActive {
		return nil, errors.BadRequest("product is not active")
	}

	oldStock := product.Stock
	newStock := oldStock + dto.Quantity

	// Check if stock would go negative
	if newStock < 0 {
		return nil, errors.BadRequest("insufficient stock")
	}

	if err := s.repo.UpdateStock(ctx, id, dto.Quantity); err != nil {
		return nil, errors.Wrap(err, errors.ErrCodeInternal, "failed to update stock")
	}

	// Publish event
	if s.eventPub != nil {
		event := events.NewProductStockUpdated(id.String(), oldStock, newStock)
		_ = s.eventPub.Publish(ctx, event)
	}

	// Get updated product
	product, _ = s.repo.GetByID(ctx, id)
	return toProductDTO(product), nil
}

// CheckStock checks if product has sufficient stock
func (s *Service) CheckStock(ctx context.Context, id uuid.UUID, quantity int) (bool, error) {
	product, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return false, errors.NotFound("product not found")
		}
		return false, errors.Wrap(err, errors.ErrCodeInternal, "failed to get product")
	}

	return product.Stock >= quantity, nil
}

// ReserveStock reserves stock for an order (decreases stock)
func (s *Service) ReserveStock(ctx context.Context, id uuid.UUID, quantity int) error {
	hasStock, err := s.CheckStock(ctx, id, quantity)
	if err != nil {
		return err
	}

	if !hasStock {
		return errors.BadRequest("insufficient stock")
	}

	_, err = s.UpdateStock(ctx, id, &UpdateStockDTO{Quantity: -quantity})
	return err
}

// ReleaseStock releases reserved stock (increases stock)
func (s *Service) ReleaseStock(ctx context.Context, id uuid.UUID, quantity int) error {
	_, err := s.UpdateStock(ctx, id, &UpdateStockDTO{Quantity: quantity})
	return err
}
