package app

import (
	"github.com/ArkjuniorK/gofiber-boilerplate/config"
	"github.com/ArkjuniorK/gofiber-boilerplate/internal/core"
	"github.com/ArkjuniorK/gofiber-boilerplate/internal/events"
	"github.com/ArkjuniorK/gofiber-boilerplate/internal/middleware"
	"github.com/ArkjuniorK/gofiber-boilerplate/internal/modules/categories"
	"github.com/ArkjuniorK/gofiber-boilerplate/internal/modules/health"
	"github.com/ArkjuniorK/gofiber-boilerplate/internal/modules/products"
	"github.com/ArkjuniorK/gofiber-boilerplate/internal/modules/users"
	"github.com/ThreeDotsLabs/watermill"
	slogfiber "github.com/samber/slog-fiber"
)

// initCore initialize core packages of application
// such as router, logger, database, etc.
func (app *app) initCore() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	logger := core.NewLogger()
	app.Logger = logger

	// Initialize database
	dbConfig := core.DatabaseConfig{
		Host:            cfg.Database.Host,
		Port:            cfg.Database.Port,
		User:            cfg.Database.User,
		Password:        cfg.Database.Password,
		DBName:          cfg.Database.DBName,
		SSLMode:         cfg.Database.SSLMode,
		MaxOpenConns:    int32(cfg.Database.MaxOpenConns),
		MaxIdleConns:    int32(cfg.Database.MaxIdleConns),
		ConnMaxLifetime: cfg.Database.ConnMaxLifetime,
		ConnMaxIdleTime: cfg.Database.ConnMaxIdleTime,
	}

	db, err := core.NewDatabase(dbConfig, logger)
	if err != nil {
		logger.GetCore().Error("Failed to initialize database", "error", err)
		panic(err)
	}
	app.DB = db

	api := core.NewApi(logger)
	middleware.InitAPIMiddleware(api, slogfiber.New(logger.GetCore()))
	app.API = api

	pubSub := core.NewPubSub(logger)
	middleware.InitPubSubMiddleware(pubSub)
	app.PubSub = pubSub

	defer logger.GetCore().Info("Initialize dependencies done!")
}

// initPackages initialize all the packages inside the modules directory.
// This function act as single source where all
// modules should be initialized.
func (app *app) initPackages() {
	var (
		db     = app.DB
		api    = app.API
		logger = app.Logger
	)

	// Initialize Health Check module
	healthHandler := health.NewHandler(db)
	healthHandler.RegisterRoutes(api.GetCore())

	// Create event publisher for modules
	pubsubCore := app.PubSub.GetCore()
	watermillLogger := watermill.NewSlogLogger(logger.GetCore())
	eventPublisher := events.NewEventPublisher(events.NewEventBus(
		pubsubCore,
		pubsubCore,
		watermillLogger,
	))

	// Initialize Users module
	usersRepo := users.NewRepository(db.GetPool())
	usersService := users.NewService(usersRepo)
	usersHandler := users.NewHandler(usersService)
	usersHandler.RegisterRoutes(api.GetRouter())

	// Initialize Categories module
	categoriesRepo := categories.NewRepository(db.GetPool())
	categoriesService := categories.NewService(categoriesRepo)
	categoriesHandler := categories.NewHandler(categoriesService)
	categoriesHandler.RegisterRoutes(api.GetRouter())

	// Initialize Products module
	productsRepo := products.NewRepository(db.GetPool())
	productsService := products.NewService(productsRepo, eventPublisher)
	productsHandler := products.NewHandler(productsService)
	productsHandler.RegisterRoutes(api.GetRouter())

	defer logger.GetCore().Info("Initialize modules done!")
}
