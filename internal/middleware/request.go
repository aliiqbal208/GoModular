package middleware

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// RequestIDMiddleware adds a unique request ID to each request
func RequestIDMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Check if request ID already exists (from client)
		requestID := c.Get("X-Request-ID")
		if requestID == "" {
			// Generate new request ID
			requestID = uuid.New().String()
		}

		// Set request ID in context and response header
		c.Locals("requestID", requestID)
		c.Set("X-Request-ID", requestID)

		return c.Next()
	}
}

// RequestLogger middleware logs request details with structured logging
func RequestLogger(logger interface{}) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		// Get request ID from context
		requestID, _ := c.Locals("requestID").(string)

		// Process request
		err := c.Next()

		// Calculate duration
		duration := time.Since(start)

		// Log request details (you can customize this based on your logger)
		_ = requestID // Use logger to log: method, path, status, duration, requestID
		_ = duration

		return err
	}
}

// RecoveryMiddleware handles panics and returns 500 error
func RecoveryMiddleware(logger interface{}) fiber.Handler {
	return func(c *fiber.Ctx) error {
		defer func() {
			if r := recover(); r != nil {
				requestID, _ := c.Locals("requestID").(string)

				// Log panic (use your logger)
				_ = requestID
				_ = r

				// Return error response
				c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"success": false,
					"message": "Internal server error",
					"error": map[string]interface{}{
						"code":       "INTERNAL_ERROR",
						"message":    "An unexpected error occurred",
						"request_id": requestID,
					},
				})
			}
		}()

		return c.Next()
	}
}

// SecurityHeaders adds security headers to responses
func SecurityHeaders() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Set security headers
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("X-Frame-Options", "DENY")
		c.Set("X-XSS-Protection", "1; mode=block")
		c.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")

		return c.Next()
	}
}

// ValidateContentType middleware validates Content-Type for POST/PUT/PATCH requests
func ValidateContentType() fiber.Handler {
	return func(c *fiber.Ctx) error {
		method := c.Method()

		// Only validate for methods that expect a body
		if method == "POST" || method == "PUT" || method == "PATCH" {
			contentType := c.Get("Content-Type")

			// Allow application/json and multipart/form-data
			if contentType != "application/json" &&
				!strings.HasPrefix(contentType, "multipart/form-data") &&
				!strings.HasPrefix(contentType, "application/x-www-form-urlencoded") {
				return c.Status(fiber.StatusUnsupportedMediaType).JSON(fiber.Map{
					"success": false,
					"message": "Unsupported Media Type",
					"error": map[string]interface{}{
						"code":    "UNSUPPORTED_MEDIA_TYPE",
						"message": "Content-Type must be application/json",
					},
				})
			}
		}

		return c.Next()
	}
}
