package products

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository handles product data access
type Repository struct {
	db *pgxpool.Pool
}

// NewRepository creates a new product repository
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// Create creates a new product
func (r *Repository) Create(ctx context.Context, product *Product) error {
	query := `
		INSERT INTO products (id, name, description, price, stock, category_id, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		ctx,
		query,
		product.ID,
		product.Name,
		product.Description,
		product.Price,
		product.Stock,
		product.CategoryID,
		product.IsActive,
		product.CreatedAt,
		product.UpdatedAt,
	).Scan(&product.ID, &product.CreatedAt, &product.UpdatedAt)

	return err
}

// GetByID retrieves a product by ID
func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (*Product, error) {
	query := `
		SELECT id, name, description, price, stock, category_id, is_active, created_at, updated_at
		FROM products
		WHERE id = $1
	`

	product := &Product{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&product.ID,
		&product.Name,
		&product.Description,
		&product.Price,
		&product.Stock,
		&product.CategoryID,
		&product.IsActive,
		&product.CreatedAt,
		&product.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return product, nil
}

// List retrieves products with pagination and optional category filter
func (r *Repository) List(ctx context.Context, limit, offset int, categoryID *uuid.UUID, activeOnly bool) ([]*Product, error) {
	query := `
		SELECT id, name, description, price, stock, category_id, is_active, created_at, updated_at
		FROM products
		WHERE 1=1
	`
	args := []interface{}{limit, offset}
	argCount := 2

	if categoryID != nil {
		argCount++
		query += fmt.Sprintf(" AND category_id = $%d", argCount)
		args = append(args, categoryID)
	}

	if activeOnly {
		query += " AND is_active = true"
	}

	query += " ORDER BY created_at DESC LIMIT $1 OFFSET $2"

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := []*Product{}
	for rows.Next() {
		product := &Product{}
		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Description,
			&product.Price,
			&product.Stock,
			&product.CategoryID,
			&product.IsActive,
			&product.CreatedAt,
			&product.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}

	return products, nil
}

// Count returns total number of products with optional filters
func (r *Repository) Count(ctx context.Context, categoryID *uuid.UUID, activeOnly bool) (int64, error) {
	query := "SELECT COUNT(*) FROM products WHERE 1=1"
	args := []interface{}{}
	argCount := 0

	if categoryID != nil {
		argCount++
		query += fmt.Sprintf(" AND category_id = $%d", argCount)
		args = append(args, categoryID)
	}

	if activeOnly {
		query += " AND is_active = true"
	}

	var count int64
	err := r.db.QueryRow(ctx, query, args...).Scan(&count)
	return count, err
}

// Update updates a product
func (r *Repository) Update(ctx context.Context, product *Product) error {
	query := `
		UPDATE products
		SET name = $2, description = $3, price = $4, stock = $5, category_id = $6, is_active = $7, updated_at = $8
		WHERE id = $1
		RETURNING updated_at
	`

	err := r.db.QueryRow(
		ctx,
		query,
		product.ID,
		product.Name,
		product.Description,
		product.Price,
		product.Stock,
		product.CategoryID,
		product.IsActive,
		product.UpdatedAt,
	).Scan(&product.UpdatedAt)

	return err
}

// Delete deletes a product (soft delete by setting is_active to false)
func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	query := "UPDATE products SET is_active = false WHERE id = $1"
	_, err := r.db.Exec(ctx, query, id)
	return err
}

// UpdateStock updates product stock
func (r *Repository) UpdateStock(ctx context.Context, id uuid.UUID, quantity int) error {
	query := `
		UPDATE products
		SET stock = stock + $2, updated_at = NOW()
		WHERE id = $1 AND is_active = true
	`
	_, err := r.db.Exec(ctx, query, id, quantity)
	return err
}
