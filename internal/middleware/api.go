package middleware

import (
	"time"

	"github.com/ArkjuniorK/gofiber-boilerplate/internal/core"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	recoverfiber "github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/timeout"
)

// InitAPIMiddleware initializes all API middleware
func InitAPIMiddleware(api *core.API, mws ...fiber.Handler) {
	core := api.GetCore()
	router := api.GetRouter()

	// Global middleware (applied to all routes including /health, /docs)
	core.Use(RequestID())
	core.Use(recoverfiber.New(recoverfiber.Config{
		EnableStackTrace: true,
	}))
	core.Use(compress.New(compress.Config{
		Level: compress.LevelBestSpeed,
	}))
	core.Use(cors.New(cors.Config{
		AllowOrigins:     "*",
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS,PATCH",
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization, X-Request-ID",
		ExposeHeaders:    "X-Request-ID",
		AllowCredentials: false,
		MaxAge:           3600,
	}))

	// API-specific middleware (applied only to /api/v1 routes)
	for _, mw := range mws {
		router.Use(mw)
	}

	// Rate limiting for API routes
	router.Use(limiter.New(limiter.Config{
		Max:        100,
		Expiration: 1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "RATE_LIMIT_EXCEEDED",
					"message": "Too many requests, please try again later",
				},
			})
		},
	}))

	// Timeout middleware for API routes
	router.Use(timeout.New(func(c *fiber.Ctx) error {
		return c.Next()
	}, 30*time.Second))
}
