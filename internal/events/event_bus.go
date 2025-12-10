package events

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
)

// EventBus handles publishing and subscribing to domain events
type EventBus struct {
	publisher  message.Publisher
	subscriber message.Subscriber
	logger     watermill.LoggerAdapter
	handlers   map[string][]EventHandler
	mu         sync.RWMutex
}

// EventHandler processes domain events
type EventHandler func(ctx context.Context, event DomainEvent) error

// NewEventBus creates a new event bus
func NewEventBus(publisher message.Publisher, subscriber message.Subscriber, logger watermill.LoggerAdapter) *EventBus {
	return &EventBus{
		publisher:  publisher,
		subscriber: subscriber,
		logger:     logger,
		handlers:   make(map[string][]EventHandler),
	}
}

// Publish publishes a domain event
func (eb *EventBus) Publish(ctx context.Context, event DomainEvent) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	msg := message.NewMessage(event.EventID(), payload)
	msg.Metadata.Set("event_name", event.EventName())
	msg.Metadata.Set("event_id", event.EventID())
	msg.Metadata.Set("occurred_at", event.OccurredAt().Format("2006-01-02T15:04:05Z07:00"))

	if err := eb.publisher.Publish(event.EventName(), msg); err != nil {
		return fmt.Errorf("failed to publish event: %w", err)
	}

	eb.logger.Info("Event published", watermill.LogFields{
		"event_name": event.EventName(),
		"event_id":   event.EventID(),
	})

	return nil
}

// Subscribe subscribes to a specific event type
func (eb *EventBus) Subscribe(eventName string, handler EventHandler) error {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	eb.handlers[eventName] = append(eb.handlers[eventName], handler)
	return nil
}

// StartListening starts listening for events (call this once during app initialization)
func (eb *EventBus) StartListening(ctx context.Context) error {
	eb.mu.RLock()
	eventNames := make([]string, 0, len(eb.handlers))
	for eventName := range eb.handlers {
		eventNames = append(eventNames, eventName)
	}
	eb.mu.RUnlock()

	for _, eventName := range eventNames {
		eventName := eventName // capture for goroutine
		messages, err := eb.subscriber.Subscribe(ctx, eventName)
		if err != nil {
			return fmt.Errorf("failed to subscribe to %s: %w", eventName, err)
		}

		go eb.processMessages(ctx, eventName, messages)
	}

	return nil
}

func (eb *EventBus) processMessages(ctx context.Context, eventName string, messages <-chan *message.Message) {
	for msg := range messages {
		eb.mu.RLock()
		handlers := eb.handlers[eventName]
		eb.mu.RUnlock()

		// Process with all registered handlers
		for _, handler := range handlers {
			// Unmarshal based on event type (simplified - you may want a registry)
			var event DomainEvent
			if err := json.Unmarshal(msg.Payload, &event); err != nil {
				eb.logger.Error("Failed to unmarshal event", err, watermill.LogFields{
					"event_name": eventName,
				})
				msg.Nack()
				continue
			}

			if err := handler(ctx, event); err != nil {
				eb.logger.Error("Failed to handle event", err, watermill.LogFields{
					"event_name": eventName,
					"event_id":   msg.UUID,
				})
				msg.Nack()
				continue
			}
		}

		msg.Ack()
	}
}
