package events

import (
	"context"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/google/uuid"
)

// EventPublisher wraps the event bus for easier publishing
type EventPublisher struct {
	bus *EventBus
}

// NewEventPublisher creates a new event publisher
func NewEventPublisher(bus *EventBus) *EventPublisher {
	return &EventPublisher{bus: bus}
}

// Publish publishes a domain event
func (p *EventPublisher) Publish(ctx context.Context, event DomainEvent) error {
	if p.bus == nil {
		// Gracefully handle nil bus (events disabled)
		return nil
	}
	return p.bus.Publish(ctx, event)
}

// Factory functions for creating events

func NewProductCreated(productID, name string, price float64, stock int, categoryID string) *ProductCreatedEvent {
	base := NewBaseEvent()
	return &ProductCreatedEvent{
		BaseEvent:  base,
		ProductID:  mustParseUUID(productID),
		Name:       name,
		Price:      price,
		Stock:      stock,
		CategoryID: mustParseUUID(categoryID),
	}
}

func NewProductStockUpdated(productID string, oldStock, newStock int) *ProductStockUpdatedEvent {
	base := NewBaseEvent()
	return &ProductStockUpdatedEvent{
		BaseEvent: base,
		ProductID: mustParseUUID(productID),
		OldStock:  oldStock,
		NewStock:  newStock,
		Change:    newStock - oldStock,
	}
}

func NewProductDeleted(productID string) *ProductDeletedEvent {
	base := NewBaseEvent()
	return &ProductDeletedEvent{
		BaseEvent: base,
		ProductID: mustParseUUID(productID),
	}
}

func NewUserCreated(userID, username, email string) *UserCreatedEvent {
	base := NewBaseEvent()
	return &UserCreatedEvent{
		BaseEvent: base,
		UserID:    mustParseUUID(userID),
		Username:  username,
		Email:     email,
	}
}

func NewUserUpdated(userID, username, email string) *UserUpdatedEvent {
	base := NewBaseEvent()
	return &UserUpdatedEvent{
		BaseEvent: base,
		UserID:    mustParseUUID(userID),
		Username:  username,
		Email:     email,
	}
}

func NewUserDeleted(userID string) *UserDeletedEvent {
	base := NewBaseEvent()
	return &UserDeletedEvent{
		BaseEvent: base,
		UserID:    mustParseUUID(userID),
	}
}

func NewCategoryCreated(categoryID, name string, parentID *string) *CategoryCreatedEvent {
	base := NewBaseEvent()
	event := &CategoryCreatedEvent{
		BaseEvent:  base,
		CategoryID: mustParseUUID(categoryID),
		Name:       name,
	}
	if parentID != nil {
		pid := mustParseUUID(*parentID)
		event.ParentID = &pid
	}
	return event
}

func NewCategoryDeleted(categoryID string) *CategoryDeletedEvent {
	base := NewBaseEvent()
	return &CategoryDeletedEvent{
		BaseEvent:  base,
		CategoryID: mustParseUUID(categoryID),
	}
}

// Helper function
func mustParseUUID(s string) uuid.UUID {
	id, err := uuid.Parse(s)
	if err != nil {
		watermill.NewStdLogger(false, false).Error("Invalid UUID", err, watermill.LogFields{"uuid": s})
		return uuid.Nil
	}
	return id
}
