package http

import (
	"context"
	"crowdfunding-gateway/internal/config"
	"crowdfunding-gateway/internal/delivery/http/routes"
	"crowdfunding-gateway/internal/infrastructure/logger"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Server represents the HTTP server
type Server struct {
	config     *config.Config
	logger     *logger.Logger
	router     *routes.Router
	httpServer *http.Server
}

// NewServer creates a new HTTP server
func NewServer(config *config.Config, logger *logger.Logger, router *routes.Router) *Server {
	return &Server{
		config: config,
		logger: logger,
		router: router,
	}
}

// Start starts the HTTP server
func (s *Server) Start() error {
	// Setup routes
	engine := s.router.SetupRoutes()

	// Configure HTTP server
	s.httpServer = &http.Server{
		Addr:         ":" + s.config.Server.Port,
		Handler:      engine,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	s.logger.WithField("port", s.config.Server.Port).Info("Starting HTTP server")

	// Start server
	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("failed to start server: %w", err)
	}

	return nil
}

// Stop gracefully stops the HTTP server
func (s *Server) Stop(ctx context.Context) error {
	s.logger.Info("Stopping HTTP server")

	if s.httpServer != nil {
		return s.httpServer.Shutdown(ctx)
	}

	return nil
}

// GetEngine returns the Gin engine (useful for testing)
func (s *Server) GetEngine() *gin.Engine {
	return s.router.SetupRoutes()
}
