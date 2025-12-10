package core

import (
	"os"
	"path"

	"github.com/ArkjuniorK/gofiber-boilerplate/internal/common/response"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
)

// API responsible to deliver communication of
// application and client via http transport.
type API struct {
	core   *fiber.App
	router fiber.Router
	logger *Logger
}

func NewApi(l *Logger) *API {
	defer l.GetCore().Info("API Initialized")

	wd, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	api := &API{logger: l}

	conf := fiber.Config{
		Views:                 html.New(path.Join(wd, "api"), ".html"),
		AppName:               "GoModular",
		ErrorHandler:          api.errorHandler,
		DisableStartupMessage: true,
	}

	api.core = fiber.New(conf)

	api.core.Static("/assets", path.Join(wd, "api", "assets"))
	api.core.Get("/docs", func(c *fiber.Ctx) error {
		return c.Render("index", fiber.Map{})
	})

	router := api.core.Group("/api").Group("/v1")
	api.router = router

	return api
}

func (r *API) GetCore() *fiber.App {
	return r.core
}

func (r *API) GetRouter() fiber.Router {
	return r.router
}

func (r *API) errorHandler(c *fiber.Ctx, err error) error {
	// Log the error
	r.logger.GetCore().Error("request error",
		"path", c.Path(),
		"method", c.Method(),
		"error", err.Error(),
	)

	// Use the standardized error response
	return response.Error(c, err)
}
