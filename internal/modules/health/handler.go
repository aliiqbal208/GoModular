package health

import (
	"context"
	"time"

	"github.com/ArkjuniorK/gofiber-boilerplate/internal/common/response"
	"github.com/ArkjuniorK/gofiber-boilerplate/internal/core"
	"github.com/gofiber/fiber/v2"
)

// Handler handles health check requests
type Handler struct {
	db *core.Database
}

// NewHandler creates a new health check handler
func NewHandler(db *core.Database) *Handler {
	return &Handler{db: db}
}

// RegisterRoutes registers health check routes
func (h *Handler) RegisterRoutes(app *fiber.App) {
	app.Get("/health", h.Health)
	app.Get("/health/live", h.Liveness)
	app.Get("/health/ready", h.Readiness)
}

// HealthResponse represents health check response
type HealthResponse struct {
	Status    string                 `json:"status"`
	Timestamp time.Time              `json:"timestamp"`
	Services  map[string]ServiceInfo `json:"services,omitempty"`
}

// ServiceInfo represents service health information
type ServiceInfo struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

// Health performs a comprehensive health check
func (h *Handler) Health(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	healthResp := HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now(),
		Services:  make(map[string]ServiceInfo),
	}

	// Check database
	if err := h.db.Health(ctx); err != nil {
		healthResp.Status = "unhealthy"
		healthResp.Services["database"] = ServiceInfo{
			Status:  "down",
			Message: err.Error(),
		}
	} else {
		stats := h.db.Stats()
		healthResp.Services["database"] = ServiceInfo{
			Status:  "up",
			Message: "connected",
		}
		healthResp.Services["database_pool"] = ServiceInfo{
			Status:  "up",
			Message: formatPoolStats(stats),
		}
	}

	if healthResp.Status == "unhealthy" {
		return c.Status(fiber.StatusServiceUnavailable).JSON(healthResp)
	}

	return response.Success(c, healthResp, "Service is healthy")
}

// Liveness checks if the application is alive (for Kubernetes liveness probe)
func (h *Handler) Liveness(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status": "alive",
		"time":   time.Now(),
	})
}

// Readiness checks if the application is ready to serve traffic (for Kubernetes readiness probe)
func (h *Handler) Readiness(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Check critical dependencies
	if err := h.db.Health(ctx); err != nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"status":  "not_ready",
			"reason":  "database_unavailable",
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"status": "ready",
		"time":   time.Now(),
	})
}

func formatPoolStats(stats *core.PoolStat) string {
	if stats == nil {
		return "no stats available"
	}
	return "active connections in use"
}
