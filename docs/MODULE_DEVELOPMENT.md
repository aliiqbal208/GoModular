# Module Development Guide

## 🏗️ Architecture Overview

GoModular follows **Clean Architecture** principles with a modular monolith approach that can easily be converted to microservices.

### Architecture Layers

```
┌─────────────────────────────────────────┐
│         Presentation Layer              │
│    (HTTP Handlers, DTOs, Routes)        │
└────────────────┬────────────────────────┘
                 │
┌────────────────▼────────────────────────┐
│         Application Layer               │
│      (Services, Use Cases)              │
└────────────────┬────────────────────────┘
                 │
┌────────────────▼────────────────────────┐
│          Domain Layer                   │
│   (Entities, Business Rules, Ports)     │
└────────────────┬────────────────────────┘
                 │
┌────────────────▼────────────────────────┐
│       Infrastructure Layer              │
│  (Database, External APIs, Messaging)   │
└─────────────────────────────────────────┘
```

## 🚀 Creating a New Module

### Step 1: Module Structure

Create your module in `internal/modules/<module-name>/` with the following structure:

```
internal/modules/orders/
├── domain/
│   ├── entity.go         # Domain entities (business objects)
│   ├── value_object.go   # Value objects (immutable)
│   ├── repository.go     # Repository interface (port)
│   └── service.go        # Domain service interface
├── application/
│   ├── dto.go            # Data Transfer Objects
│   ├── service.go        # Application service (use cases)
│   └── mapper.go         # DTO ↔ Entity mapping
├── infrastructure/
│   ├── repository.go     # Repository implementation
│   └── external.go       # External service clients
├── presentation/
│   ├── handler.go        # HTTP handlers
│   └── routes.go         # Route registration
└── module.go             # Module registration & initialization
```

### Step 2: Define Domain Entities

```go
// internal/modules/orders/domain/entity.go
package domain

import (
	"time"
	"github.com/google/uuid"
)

// Order represents a customer order (Aggregate Root)
type Order struct {
	ID          uuid.UUID
	CustomerID  uuid.UUID
	Status      OrderStatus
	Items       []OrderItem
	TotalAmount float64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// OrderStatus is a value object
type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusConfirmed OrderStatus = "confirmed"
	OrderStatusShipped   OrderStatus = "shipped"
	OrderStatusDelivered OrderStatus = "delivered"
	OrderStatusCancelled OrderStatus = "cancelled"
)

// Business methods on the entity
func (o *Order) CanBeCancelled() bool {
	return o.Status == OrderStatusPending || o.Status == OrderStatusConfirmed
}

func (o *Order) Cancel() error {
	if !o.CanBeCancelled() {
		return errors.New("order cannot be cancelled in current status")
	}
	o.Status = OrderStatusCancelled
	o.UpdatedAt = time.Now()
	return nil
}
```

### Step 3: Define Repository Interface (Port)

```go
// internal/modules/orders/domain/repository.go
package domain

import (
	"context"
	"github.com/google/uuid"
)

// OrderRepository defines the port for order persistence
type OrderRepository interface {
	Create(ctx context.Context, order *Order) error
	FindByID(ctx context.Context, id uuid.UUID) (*Order, error)
	FindByCustomerID(ctx context.Context, customerID uuid.UUID) ([]*Order, error)
	Update(ctx context.Context, order *Order) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, page, pageSize int) ([]*Order, int64, error)
}
```

### Step 4: Implement Repository (Adapter)

```go
// internal/modules/orders/infrastructure/repository.go
package infrastructure

import (
	"context"
	
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	
	"your-module/internal/modules/orders/domain"
)

type PostgresOrderRepository struct {
	db *pgxpool.Pool
}

func NewPostgresOrderRepository(db *pgxpool.Pool) domain.OrderRepository {
	return &PostgresOrderRepository{db: db}
}

func (r *PostgresOrderRepository) Create(ctx context.Context, order *domain.Order) error {
	query := `INSERT INTO orders (id, customer_id, status, total_amount, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6)`
	
	_, err := r.db.Exec(ctx, query,
		order.ID,
		order.CustomerID,
		order.Status,
		order.TotalAmount,
		order.CreatedAt,
		order.UpdatedAt,
	)
	return err
}

// ... implement other methods
```

### Step 5: Create Application Service (Use Cases)

```go
// internal/modules/orders/application/service.go
package application

import (
	"context"
	"time"
	
	"github.com/google/uuid"
	"your-module/internal/modules/orders/domain"
)

type OrderService struct {
	repo domain.OrderRepository
}

func NewOrderService(repo domain.OrderRepository) *OrderService {
	return &OrderService{repo: repo}
}

func (s *OrderService) CreateOrder(ctx context.Context, dto *CreateOrderDTO) (*OrderDTO, error) {
	// Validate DTO
	if err := dto.Validate(); err != nil {
		return nil, err
	}
	
	// Map DTO to entity
	order := &domain.Order{
		ID:          uuid.New(),
		CustomerID:  dto.CustomerID,
		Status:      domain.OrderStatusPending,
		TotalAmount: dto.CalculateTotal(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	
	// Save to repository
	if err := s.repo.Create(ctx, order); err != nil {
		return nil, err
	}
	
	// Map entity back to DTO
	return MapOrderToDTO(order), nil
}

func (s *OrderService) CancelOrder(ctx context.Context, id uuid.UUID) error {
	// Retrieve order
	order, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	
	// Apply business logic (domain method)
	if err := order.Cancel(); err != nil {
		return err
	}
	
	// Persist changes
	return s.repo.Update(ctx, order)
}
```

### Step 6: Create HTTP Handlers

```go
// internal/modules/orders/presentation/handler.go
package presentation

import (
	"github.com/gofiber/fiber/v2"
	"your-module/internal/modules/orders/application"
)

type OrderHandler struct {
	service *application.OrderService
}

func NewOrderHandler(service *application.OrderService) *OrderHandler {
	return &OrderHandler{service: service}
}

func (h *OrderHandler) CreateOrder(c *fiber.Ctx) error {
	var dto application.CreateOrderDTO
	if err := c.BodyParser(&dto); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request body",
		})
	}
	
	order, err := h.service.CreateOrder(c.Context(), &dto)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": err.Error(),
		})
	}
	
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    order,
	})
}
```

### Step 7: Register Module

```go
// internal/modules/orders/module.go
package orders

import (
	"context"
	
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	
	"your-module/internal/domain"
	"your-module/internal/modules/orders/application"
	"your-module/internal/modules/orders/infrastructure"
	"your-module/internal/modules/orders/presentation"
)

type OrderModule struct {
	*domain.BaseModule
	handler *presentation.OrderHandler
}

func NewOrderModule() *OrderModule {
	return &OrderModule{
		BaseModule: domain.NewBaseModule("orders", "v1.0.0"),
	}
}

func (m *OrderModule) Initialize(ctx context.Context, deps domain.ModuleDependencies) error {
	// Get database from dependencies
	db, ok := deps.DB.(*pgxpool.Pool)
	if !ok {
		return errors.New("invalid database dependency")
	}
	
	// Initialize infrastructure
	repo := infrastructure.NewPostgresOrderRepository(db)
	
	// Initialize application layer
	service := application.NewOrderService(repo)
	
	// Initialize presentation layer
	m.handler = presentation.NewOrderHandler(service)
	
	return nil
}

func (m *OrderModule) RegisterRoutes(router fiber.Router) {
	orders := router.Group("/orders")
	
	orders.Post("/", m.handler.CreateOrder)
	orders.Get("/:id", m.handler.GetOrder)
	orders.Get("/", m.handler.ListOrders)
	orders.Patch("/:id/cancel", m.handler.CancelOrder)
}

func (m *OrderModule) HealthCheck(ctx context.Context) error {
	// Check if module is operational
	return nil
}
```

### Step 8: Register in Application

```go
// internal/app/init.go
import (
	"your-module/internal/modules/orders"
)

func initializeModules(registry *ModuleRegistry) error {
	// Register orders module
	ordersModule := orders.NewOrderModule()
	if err := registry.Register(ordersModule); err != nil {
		return err
	}
	
	// ... register other modules
	return nil
}
```

## 🔄 Converting to Microservices

When a module needs to become a microservice:

1. **Extract the module** to its own repository
2. **Add gRPC/REST API layer** using the same handlers
3. **Use the same domain layer** (zero changes needed)
4. **Replace direct calls** with HTTP/gRPC clients
5. **Add API Gateway** for routing

The module structure remains the same, just the communication layer changes!

## 📋 Best Practices

### ✅ DO:

- Keep domain logic in entities/value objects
- Use repository interfaces (ports) in domain layer
- Implement repositories in infrastructure layer
- Keep handlers thin - delegate to services
- Use DTOs for API communication
- Validate at boundaries (handlers, DTOs)
- Write tests for each layer independently
- Use dependency injection
- Follow naming conventions

### ❌ DON'T:

- Put database logic in handlers
- Mix infrastructure concerns with domain logic
- Skip validation
- Return entities directly from handlers
- Couple modules together
- Hardcode dependencies
- Skip error handling

## 🧪 Testing Strategy

```go
// Unit tests - Domain layer
func TestOrder_Cancel(t *testing.T) {
	order := &domain.Order{Status: domain.OrderStatusPending}
	err := order.Cancel()
	assert.NoError(t, err)
	assert.Equal(t, domain.OrderStatusCancelled, order.Status)
}

// Integration tests - Repository
func TestOrderRepository_Create(t *testing.T) {
	db := setupTestDB(t)
	repo := infrastructure.NewPostgresOrderRepository(db)
	// ... test repository operations
}

// E2E tests - HTTP handlers
func TestOrderHandler_CreateOrder(t *testing.T) {
	app := setupTestApp(t)
	resp, _ := app.Test(httptest.NewRequest("POST", "/orders", body))
	assert.Equal(t, 201, resp.StatusCode)
}
```

## 📚 Additional Resources

- [Clean Architecture by Robert C. Martin](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Domain-Driven Design Reference](https://www.domainlanguage.com/ddd/reference/)
- [Microservices Patterns](https://microservices.io/patterns/)
