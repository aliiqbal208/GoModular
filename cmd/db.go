package cmd

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ArkjuniorK/gofiber-boilerplate/config"
	"github.com/ArkjuniorK/gofiber-boilerplate/internal/core"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"
	"github.com/spf13/cobra"
)

const DB_TYPE = "postgres"

var (
	dbCmd = &cobra.Command{
		Use:   "db",
		Short: "Database migration and seeder",
	}

	dbMigrateCmd = &cobra.Command{
		Use:   "migrate",
		Short: "Database migrations",
	}

	dbMigrateCreateCmd = &cobra.Command{
		Use:   "create",
		Short: "Create new migration files",
		Run:   migrateCreateCmd,
	}

	dbMigrateUpCmd = &cobra.Command{
		Use:   "up",
		Short: "Run all pending migrations",
		Run:   migrateUpCmd,
	}

	dbMigrateDownCmd = &cobra.Command{
		Use:   "down",
		Short: "Rollback the last migration",
		Run:   migrateDownCmd,
	}

	dbSeedCmd = &cobra.Command{
		Use:   "seed",
		Short: "Seed the database with initial data",
		Run:   seed,
	}
)

func setupMigration(cfg *config.Config) (*string, database.Driver, error) {
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.DBName,
		cfg.Database.SSLMode,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open database: %w", err)
	}

	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create driver: %w", err)
	}

	wd, err := os.Getwd()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get working directory: %w", err)
	}

	migrationsPath := "file://" + path.Join(wd, "migrations")
	return &migrationsPath, driver, nil
}

func migrateCreateCmd(cmd *cobra.Command, args []string) {
	logger := core.NewLogger().GetCore().WithGroup("migration").WithGroup("create")

	name, _ := cmd.Flags().GetString("name")
	if len(name) == 0 {
		logger.Error("Migration name is required")
		return
	}

	ext, _ := cmd.Flags().GetString("ext")
	ext = strings.TrimPrefix(ext, ".")
	if ext == "" {
		ext = "sql"
	}

	logger.Info("Creating migration files", "name", name)

	wd, _ := os.Getwd()
	dir := path.Join(wd, "migrations")

	os.MkdirAll(dir, 0755)

	entries, _ := os.ReadDir(dir)
	version := 1
	for _, entry := range entries {
		if !entry.IsDir() {
			parts := strings.Split(entry.Name(), "_")
			if len(parts) > 0 {
				if v, err := strconv.Atoi(parts[0]); err == nil && v >= version {
					version = v + 1
				}
			}
		}
	}

	versionStr := fmt.Sprintf("%06d", version)
	name = strings.Join(strings.Split(name, " "), "_")

	for _, direction := range []string{"up", "down"} {
		basename := fmt.Sprintf("%s_%s.%s.%s", versionStr, name, direction, ext)
		filename := filepath.Join(dir, basename)
		f, _ := os.OpenFile(filename, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0666)
		f.Close()
		logger.Info("Created migration file", "file", basename)
	}

	logger.Info("Migration files created successfully")
}

func migrateUpCmd(cmd *cobra.Command, args []string) {
	logger := core.NewLogger().GetCore().WithGroup("migration").WithGroup("up")
	cfg, err := config.Load()
	if err != nil {
		logger.Error("Failed to load config", "error", err)
		return
	}

	logger.Info("Running migrations")
	migrationsPath, driver, err := setupMigration(cfg)
	if err != nil {
		logger.Error("Failed to setup migration", "error", err)
		return
	}

	m, err := migrate.NewWithDatabaseInstance(*migrationsPath, DB_TYPE, driver)
	if err != nil {
		logger.Error("Failed to create migration instance", "error", err)
		return
	}

	if err := m.Up(); err != nil {
		if err == migrate.ErrNoChange {
			logger.Info("No migrations to run")
			return
		}
		logger.Error("Migration failed", "error", err)
		return
	}

	logger.Info("Migrations completed successfully")
}

func migrateDownCmd(cmd *cobra.Command, args []string) {
	logger := core.NewLogger().GetCore().WithGroup("migration").WithGroup("down")
	cfg, err := config.Load()
	if err != nil {
		logger.Error("Failed to load config", "error", err)
		return
	}

	logger.Info("Rolling back migration")
	migrationsPath, driver, err := setupMigration(cfg)
	if err != nil {
		logger.Error("Failed to setup migration", "error", err)
		return
	}

	m, err := migrate.NewWithDatabaseInstance(*migrationsPath, DB_TYPE, driver)
	if err != nil {
		logger.Error("Failed to create migration instance", "error", err)
		return
	}

	if err := m.Steps(-1); err != nil {
		if err == migrate.ErrNoChange {
			logger.Info("No migrations to rollback")
			return
		}
		logger.Error("Rollback failed", "error", err)
		return
	}

	logger.Info("Rollback completed successfully")
}

func seed(cmd *cobra.Command, args []string) {
	logger := core.NewLogger().GetCore().WithGroup("seed")
	cfg, err := config.Load()
	if err != nil {
		logger.Error("Failed to load config", "error", err)
		return
	}

	logger.Info("Seeding database")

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

	l := core.NewLogger()
	db, err := core.NewDatabase(dbConfig, l)
	if err != nil {
		logger.Error("Failed to connect to database", "error", err)
		return
	}
	defer db.Close()

	ctx := context.Background()
	query := `
		INSERT INTO users (username, email, password_hash, full_name)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (email) DO NOTHING
	`

	_, err = db.GetPool().Exec(ctx, query,
		"admin",
		"admin@example.com",
		"$2a$10$Kl.yDdDNJ5Xqc6wOzLEP0uL8Q8h.q2V8vZ8gK6YJqMZZWjXhQZqGS",
		"Administrator",
	)

	if err != nil {
		logger.Error("Failed to seed users", "error", err)
		return
	}

	logger.Info("Database seeded successfully")
}
