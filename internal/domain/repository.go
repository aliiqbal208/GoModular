package domain

import "context"

// Repository is the base interface for all repositories
// This follows the Repository pattern for data access abstraction
type Repository interface {
	// HealthCheck verifies the repository is accessible
	HealthCheck(ctx context.Context) error
}

// TransactionManager manages database transactions
// Useful for operations that span multiple repositories
type TransactionManager interface {
	// WithTransaction executes a function within a transaction
	WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error

	// BeginTransaction starts a new transaction
	BeginTransaction(ctx context.Context) (context.Context, error)

	// CommitTransaction commits the current transaction
	CommitTransaction(ctx context.Context) error

	// RollbackTransaction rolls back the current transaction
	RollbackTransaction(ctx context.Context) error
}

// Pagination represents pagination parameters
type Pagination struct {
	Page     int
	PageSize int
	Total    int64
}

// NewPagination creates a new pagination with defaults
func NewPagination(page, pageSize int) *Pagination {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	return &Pagination{
		Page:     page,
		PageSize: pageSize,
	}
}

// Offset calculates the offset for database queries
func (p *Pagination) Offset() int {
	return (p.Page - 1) * p.PageSize
}

// TotalPages calculates the total number of pages
func (p *Pagination) TotalPages() int {
	if p.Total == 0 {
		return 0
	}
	pages := int(p.Total) / p.PageSize
	if int(p.Total)%p.PageSize > 0 {
		pages++
	}
	return pages
}

// HasNext checks if there are more pages
func (p *Pagination) HasNext() bool {
	return p.Page < p.TotalPages()
}

// HasPrevious checks if there are previous pages
func (p *Pagination) HasPrevious() bool {
	return p.Page > 1
}
