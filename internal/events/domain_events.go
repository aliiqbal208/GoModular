package events

import (
	"time"

	"github.com/google/uuid"
)

// DomainEvent is the base interface for all domain events
type DomainEvent interface {
	EventName() string
	EventID() string
	OccurredAt() time.Time
}

// BaseEvent provides common fields for all events
type BaseEvent struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
}

func NewBaseEvent() BaseEvent {
	return BaseEvent{
		ID:        uuid.New().String(),
		Timestamp: time.Now(),
	}
}

// User Events
type UserCreatedEvent struct {
	BaseEvent
	UserID   uuid.UUID `json:"user_id"`
	Username string    `json:"username"`
	Email    string    `json:"email"`
}

func (e UserCreatedEvent) EventName() string     { return "user.created" }
func (e UserCreatedEvent) EventID() string       { return e.ID }
func (e UserCreatedEvent) OccurredAt() time.Time { return e.Timestamp }

type UserUpdatedEvent struct {
	BaseEvent
	UserID   uuid.UUID `json:"user_id"`
	Username string    `json:"username"`
	Email    string    `json:"email"`
}

func (e UserUpdatedEvent) EventName() string     { return "user.updated" }
func (e UserUpdatedEvent) EventID() string       { return e.ID }
func (e UserUpdatedEvent) OccurredAt() time.Time { return e.Timestamp }

type UserDeletedEvent struct {
	BaseEvent
	UserID uuid.UUID `json:"user_id"`
}

func (e UserDeletedEvent) EventName() string     { return "user.deleted" }
func (e UserDeletedEvent) EventID() string       { return e.ID }
func (e UserDeletedEvent) OccurredAt() time.Time { return e.Timestamp }

// Product Events
type ProductCreatedEvent struct {
	BaseEvent
	ProductID  uuid.UUID `json:"product_id"`
	Name       string    `json:"name"`
	CategoryID uuid.UUID `json:"category_id"`
	Price      float64   `json:"price"`
	Stock      int       `json:"stock"`
}

func (e ProductCreatedEvent) EventName() string     { return "product.created" }
func (e ProductCreatedEvent) EventID() string       { return e.ID }
func (e ProductCreatedEvent) OccurredAt() time.Time { return e.Timestamp }

type ProductStockUpdatedEvent struct {
	BaseEvent
	ProductID uuid.UUID `json:"product_id"`
	OldStock  int       `json:"old_stock"`
	NewStock  int       `json:"new_stock"`
	Change    int       `json:"change"`
}

func (e ProductStockUpdatedEvent) EventName() string     { return "product.stock.updated" }
func (e ProductStockUpdatedEvent) EventID() string       { return e.ID }
func (e ProductStockUpdatedEvent) OccurredAt() time.Time { return e.Timestamp }

type ProductDeletedEvent struct {
	BaseEvent
	ProductID uuid.UUID `json:"product_id"`
}

func (e ProductDeletedEvent) EventName() string     { return "product.deleted" }
func (e ProductDeletedEvent) EventID() string       { return e.ID }
func (e ProductDeletedEvent) OccurredAt() time.Time { return e.Timestamp }

// Category Events
type CategoryCreatedEvent struct {
	BaseEvent
	CategoryID uuid.UUID  `json:"category_id"`
	Name       string     `json:"name"`
	ParentID   *uuid.UUID `json:"parent_id,omitempty"`
}

func (e CategoryCreatedEvent) EventName() string     { return "category.created" }
func (e CategoryCreatedEvent) EventID() string       { return e.ID }
func (e CategoryCreatedEvent) OccurredAt() time.Time { return e.Timestamp }

type CategoryDeletedEvent struct {
	BaseEvent
	CategoryID uuid.UUID `json:"category_id"`
}

func (e CategoryDeletedEvent) EventName() string     { return "category.deleted" }
func (e CategoryDeletedEvent) EventID() string       { return e.ID }
func (e CategoryDeletedEvent) OccurredAt() time.Time { return e.Timestamp }
