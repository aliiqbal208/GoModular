package categories

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository handles category data access
type Repository struct {
	db *pgxpool.Pool
}

// NewRepository creates a new category repository
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// Create creates a new category
func (r *Repository) Create(ctx context.Context, category *Category) error {
	query := `
		INSERT INTO categories (id, name, description, parent_id, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		ctx,
		query,
		category.ID,
		category.Name,
		category.Description,
		category.ParentID,
		category.IsActive,
		category.CreatedAt,
		category.UpdatedAt,
	).Scan(&category.ID, &category.CreatedAt, &category.UpdatedAt)

	return err
}

// GetByID retrieves a category by ID
func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (*Category, error) {
	query := `
		SELECT id, name, description, parent_id, is_active, created_at, updated_at
		FROM categories
		WHERE id = $1
	`

	category := &Category{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&category.ID,
		&category.Name,
		&category.Description,
		&category.ParentID,
		&category.IsActive,
		&category.CreatedAt,
		&category.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return category, nil
}

// List retrieves all categories with optional parent filter
func (r *Repository) List(ctx context.Context, parentID *uuid.UUID, activeOnly bool) ([]*Category, error) {
	query := `
		SELECT id, name, description, parent_id, is_active, created_at, updated_at
		FROM categories
		WHERE 1=1
	`
	args := []interface{}{}
	argCount := 0

	if parentID != nil {
		argCount++
		query += ` AND parent_id = $` + string(rune(argCount+'0'))
		args = append(args, parentID)
	} else {
		query += ` AND parent_id IS NULL` // Root categories
	}

	if activeOnly {
		query += ` AND is_active = true`
	}

	query += ` ORDER BY name ASC`

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := []*Category{}
	for rows.Next() {
		category := &Category{}
		err := rows.Scan(
			&category.ID,
			&category.Name,
			&category.Description,
			&category.ParentID,
			&category.IsActive,
			&category.CreatedAt,
			&category.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}

	return categories, nil
}

// GetChildren retrieves child categories of a given parent
func (r *Repository) GetChildren(ctx context.Context, parentID uuid.UUID) ([]*Category, error) {
	query := `
		SELECT id, name, description, parent_id, is_active, created_at, updated_at
		FROM categories
		WHERE parent_id = $1
		ORDER BY name ASC
	`

	rows, err := r.db.Query(ctx, query, parentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := []*Category{}
	for rows.Next() {
		category := &Category{}
		err := rows.Scan(
			&category.ID,
			&category.Name,
			&category.Description,
			&category.ParentID,
			&category.IsActive,
			&category.CreatedAt,
			&category.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}

	return categories, nil
}

// Update updates a category
func (r *Repository) Update(ctx context.Context, category *Category) error {
	query := `
		UPDATE categories
		SET name = $2, description = $3, parent_id = $4, is_active = $5, updated_at = $6
		WHERE id = $1
		RETURNING updated_at
	`

	err := r.db.QueryRow(
		ctx,
		query,
		category.ID,
		category.Name,
		category.Description,
		category.ParentID,
		category.IsActive,
		category.UpdatedAt,
	).Scan(&category.UpdatedAt)

	return err
}

// Delete deletes a category
func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	query := "UPDATE categories SET is_active = false WHERE id = $1"
	_, err := r.db.Exec(ctx, query, id)
	return err
}
