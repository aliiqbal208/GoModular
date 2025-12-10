package app

import (
	"context"
	"fmt"
	"sync"

	"github.com/ArkjuniorK/gofiber-boilerplate/internal/domain"
	"github.com/gofiber/fiber/v2"
)

// ModuleRegistry manages all application modules
type ModuleRegistry struct {
	modules      map[string]domain.Module
	dependencies domain.ModuleDependencies
	mu           sync.RWMutex
}

// NewModuleRegistry creates a new module registry
func NewModuleRegistry(deps domain.ModuleDependencies) *ModuleRegistry {
	return &ModuleRegistry{
		modules:      make(map[string]domain.Module),
		dependencies: deps,
	}
}

// Register adds a module to the registry
func (r *ModuleRegistry) Register(module domain.Module) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	name := module.Name()
	if _, exists := r.modules[name]; exists {
		return fmt.Errorf("module %s is already registered", name)
	}

	r.modules[name] = module
	return nil
}

// Get retrieves a module by name
func (r *ModuleRegistry) Get(name string) (domain.Module, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	module, exists := r.modules[name]
	return module, exists
}

// GetAll returns all registered modules
func (r *ModuleRegistry) GetAll() []domain.Module {
	r.mu.RLock()
	defer r.mu.RUnlock()

	modules := make([]domain.Module, 0, len(r.modules))
	for _, module := range r.modules {
		modules = append(modules, module)
	}
	return modules
}

// Initialize initializes all registered modules
func (r *ModuleRegistry) Initialize(ctx context.Context) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for name, module := range r.modules {
		if err := module.Initialize(ctx, r.dependencies); err != nil {
			return fmt.Errorf("failed to initialize module %s: %w", name, err)
		}
	}
	return nil
}

// RegisterRoutes registers routes for all modules
func (r *ModuleRegistry) RegisterRoutes(router fiber.Router) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, module := range r.modules {
		module.RegisterRoutes(router)
	}
	return nil
}

// HealthCheck checks the health of all modules
func (r *ModuleRegistry) HealthCheck(ctx context.Context) map[string]error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	results := make(map[string]error)
	for name, module := range r.modules {
		results[name] = module.HealthCheck(ctx)
	}
	return results
}

// Shutdown gracefully shuts down all modules
func (r *ModuleRegistry) Shutdown(ctx context.Context) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var firstErr error
	for name, module := range r.modules {
		if err := module.Shutdown(ctx); err != nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("failed to shutdown module %s: %w", name, err)
			}
		}
	}
	return firstErr
}

// Count returns the number of registered modules
func (r *ModuleRegistry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.modules)
}
