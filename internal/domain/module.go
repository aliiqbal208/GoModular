package domain

import (
	"context"

	"github.com/gofiber/fiber/v2"
)

// Module represents an independent, self-contained business module
// Each module can be developed, tested, and deployed independently
type Module interface {
	// Name returns the unique module identifier
	Name() string

	// Version returns the module version (useful for API versioning)
	Version() string

	// Initialize sets up module dependencies and prepares it for use
	// This is where you inject dependencies like database, cache, etc.
	Initialize(ctx context.Context, deps ModuleDependencies) error

	// RegisterRoutes registers all HTTP routes for this module
	RegisterRoutes(router fiber.Router)

	// RegisterGRPCServices registers gRPC services (for microservice conversion)
	RegisterGRPCServices(server interface{}) error

	// HealthCheck returns the health status of this module
	HealthCheck(ctx context.Context) error

	// Shutdown performs graceful shutdown of module resources
	Shutdown(ctx context.Context) error
}

// ModuleDependencies contains shared dependencies that modules can use
type ModuleDependencies struct {
	// Database connection pool
	DB interface{}

	// Cache (Redis, Memcached, etc.)
	Cache interface{}

	// Message queue/Event bus
	EventBus interface{}

	// Logger
	Logger interface{}

	// Config
	Config interface{}

	// Custom dependencies can be added here
	Custom map[string]interface{}
}

// ModuleMetadata contains information about a module
type ModuleMetadata struct {
	Name        string
	Version     string
	Description string
	Author      string
	Tags        []string

	// Dependencies on other modules
	Dependencies []string

	// Feature flags
	Features map[string]bool
}

// BaseModule provides a default implementation of common Module methods
type BaseModule struct {
	metadata ModuleMetadata
}

// NewBaseModule creates a new base module
func NewBaseModule(name, version string) *BaseModule {
	return &BaseModule{
		metadata: ModuleMetadata{
			Name:     name,
			Version:  version,
			Features: make(map[string]bool),
		},
	}
}

// Name returns the module name
func (m *BaseModule) Name() string {
	return m.metadata.Name
}

// Version returns the module version
func (m *BaseModule) Version() string {
	return m.metadata.Version
}

// Metadata returns the module metadata
func (m *BaseModule) Metadata() ModuleMetadata {
	return m.metadata
}

// RegisterGRPCServices default implementation (no-op)
func (m *BaseModule) RegisterGRPCServices(server interface{}) error {
	// Default: no gRPC services
	return nil
}

// HealthCheck default implementation
func (m *BaseModule) HealthCheck(ctx context.Context) error {
	// Default: always healthy
	return nil
}

// Shutdown default implementation
func (m *BaseModule) Shutdown(ctx context.Context) error {
	// Default: nothing to shutdown
	return nil
}
