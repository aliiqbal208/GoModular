package observability

import (
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
)

// HealthStatus represents the health status of a component
type HealthStatus string

const (
	HealthStatusUp       HealthStatus = "up"
	HealthStatusDown     HealthStatus = "down"
	HealthStatusDegraded HealthStatus = "degraded"
)

// HealthCheckResult represents the result of a health check
type HealthCheckResult struct {
	Status    HealthStatus           `json:"status"`
	Message   string                 `json:"message,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
	Details   map[string]interface{} `json:"details,omitempty"`
}

// HealthChecker interface for components that can be health-checked
type HealthChecker interface {
	HealthCheck(ctx context.Context) *HealthCheckResult
}

// SystemHealthCheck performs a comprehensive system health check
type SystemHealthCheck struct {
	checkers map[string]HealthChecker
}

// NewSystemHealthCheck creates a new system health checker
func NewSystemHealthCheck() *SystemHealthCheck {
	return &SystemHealthCheck{
		checkers: make(map[string]HealthChecker),
	}
}

// Register adds a health checker
func (s *SystemHealthCheck) Register(name string, checker HealthChecker) {
	s.checkers[name] = checker
}

// Check performs all health checks
func (s *SystemHealthCheck) Check(ctx context.Context) fiber.Map {
	results := make(map[string]*HealthCheckResult)
	overallStatus := HealthStatusUp

	for name, checker := range s.checkers {
		result := checker.HealthCheck(ctx)
		results[name] = result

		if result.Status == HealthStatusDown {
			overallStatus = HealthStatusDown
		} else if result.Status == HealthStatusDegraded && overallStatus == HealthStatusUp {
			overallStatus = HealthStatusDegraded
		}
	}

	return fiber.Map{
		"success":   overallStatus != HealthStatusDown,
		"status":    overallStatus,
		"timestamp": time.Now(),
		"checks":    results,
	}
}

// MetricsCollector interface for collecting application metrics
type MetricsCollector interface {
	// Counter metrics
	IncrementCounter(name string, tags map[string]string)

	// Gauge metrics
	RecordGauge(name string, value float64, tags map[string]string)

	// Histogram metrics (for timing)
	RecordHistogram(name string, value float64, tags map[string]string)
}

// SimpleMetrics is a basic in-memory metrics collector
type SimpleMetrics struct {
	counters   map[string]int64
	gauges     map[string]float64
	histograms map[string][]float64
}

// NewSimpleMetrics creates a new simple metrics collector
func NewSimpleMetrics() *SimpleMetrics {
	return &SimpleMetrics{
		counters:   make(map[string]int64),
		gauges:     make(map[string]float64),
		histograms: make(map[string][]float64),
	}
}

// IncrementCounter increments a counter
func (m *SimpleMetrics) IncrementCounter(name string, tags map[string]string) {
	key := m.makeKey(name, tags)
	m.counters[key]++
}

// RecordGauge records a gauge value
func (m *SimpleMetrics) RecordGauge(name string, value float64, tags map[string]string) {
	key := m.makeKey(name, tags)
	m.gauges[key] = value
}

// RecordHistogram records a histogram value
func (m *SimpleMetrics) RecordHistogram(name string, value float64, tags map[string]string) {
	key := m.makeKey(name, tags)
	m.histograms[key] = append(m.histograms[key], value)
}

// GetMetrics returns all collected metrics
func (m *SimpleMetrics) GetMetrics() fiber.Map {
	return fiber.Map{
		"counters":   m.counters,
		"gauges":     m.gauges,
		"histograms": m.histograms,
	}
}

func (m *SimpleMetrics) makeKey(name string, tags map[string]string) string {
	key := name
	for k, v := range tags {
		key += fmt.Sprintf(",%s=%s", k, v)
	}
	return key
}
