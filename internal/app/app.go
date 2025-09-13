package app

import (
	"context"
	"crowdfunding-gateway/internal/config"
	"crowdfunding-gateway/internal/delivery/http"
	"crowdfunding-gateway/internal/delivery/http/handlers"
	"crowdfunding-gateway/internal/delivery/http/middleware"
	"crowdfunding-gateway/internal/delivery/http/routes"
	"crowdfunding-gateway/internal/infrastructure/database"
	"crowdfunding-gateway/internal/infrastructure/logger"
	"crowdfunding-gateway/internal/infrastructure/redis"
	"crowdfunding-gateway/internal/infrastructure/services"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/fx"
)

// Application represents the main application
type Application struct {
	config *config.Config
	logger *logger.Logger
	server *http.Server
	db     *database.Database
	redis  *redis.Client
}

// NewApplication creates a new application instance using dependency injection
func NewApplication() *fx.App {
	return fx.New(
		// Provide dependencies
		fx.Provide(
			// Configuration
			config.Load,

			// Infrastructure
			logger.NewLogger,
			database.NewDatabase,
			redis.NewRedisClient,

			// Enhanced HTTP Client and Gateway Services
			services.NewEnhancedHTTPClient,
			services.NewGatewayUserService,
			services.NewProjectService,

			// Gateway Handlers
			handlers.NewGatewayUserHandler,
			handlers.NewGatewayProjectHandler,
			handlers.NewHealthHandler,

			// Middleware
			middleware.NewAuthMiddleware,
			middleware.NewRateLimitMiddleware,

			// Routes and Server
			routes.NewGatewayRouter,
			http.NewServer,

			// Application
			NewApp,
		),

		// Invoke lifecycle
		fx.Invoke(func(app *Application) {
			// This will trigger the creation of all dependencies
		}),
	)
}

// NewApp creates the main application instance
func NewApp(
	config *config.Config,
	logger *logger.Logger,
	server *http.Server,
	db *database.Database,
	redis *redis.Client,
) *Application {
	return &Application{
		config: config,
		logger: logger,
		server: server,
		db:     db,
		redis:  redis,
	}
}

// Run starts the application
func (app *Application) Run() error {
	app.logger.Info("Starting crowdfunding gateway application")

	// Run database migrations
	if err := app.db.Migrate(); err != nil {
		return fmt.Errorf("failed to run database migrations: %w", err)
	}

	// Create a channel to receive OS signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start server in a goroutine
	serverErrors := make(chan error, 1)
	go func() {
		app.logger.Info("HTTP server starting")
		serverErrors <- app.server.Start()
	}()

	// Wait for either an error or a signal
	select {
	case err := <-serverErrors:
		return fmt.Errorf("server error: %w", err)
	case sig := <-sigChan:
		app.logger.WithField("signal", sig.String()).Info("Received shutdown signal")

		// Create shutdown context with timeout
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		// Graceful shutdown
		return app.shutdown(ctx)
	}
}

// shutdown gracefully shuts down the application
func (app *Application) shutdown(ctx context.Context) error {
	app.logger.Info("Starting graceful shutdown")

	// Shutdown HTTP server
	if err := app.server.Stop(ctx); err != nil {
		app.logger.WithError(err).Error("Error stopping HTTP server")
	}

	// Close database connection
	if err := app.db.Close(); err != nil {
		app.logger.WithError(err).Error("Error closing database connection")
	}

	// Close Redis connection
	if err := app.redis.Close(); err != nil {
		app.logger.WithError(err).Error("Error closing Redis connection")
	}

	app.logger.Info("Graceful shutdown completed")
	return nil
}

// Start is a convenience function to start the application with fx
func Start() error {
	var application *Application

	app := NewApplication()

	app.Populate(&application)

	return application.Run()
}
