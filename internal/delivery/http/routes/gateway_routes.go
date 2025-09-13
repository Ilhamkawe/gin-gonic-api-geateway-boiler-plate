package routes

import (
	"crowdfunding-gateway/internal/config"
	"crowdfunding-gateway/internal/delivery/http/handlers"
	"crowdfunding-gateway/internal/delivery/http/middleware"
	"crowdfunding-gateway/internal/domain/entities"
	"crowdfunding-gateway/internal/infrastructure/logger"
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// GatewayRouter holds all the dependencies for gateway routes
type GatewayRouter struct {
	config                *config.Config
	logger                *logger.Logger
	gatewayUserHandler    *handlers.GatewayUserHandler
	gatewayProjectHandler *handlers.GatewayProjectHandler
	healthHandler         *handlers.HealthHandler
	authMiddleware        *middleware.AuthMiddleware
	rateLimitMiddleware   *middleware.RateLimitMiddleware
}

// NewGatewayRouter creates a new gateway router with all dependencies
func NewGatewayRouter(
	config *config.Config,
	logger *logger.Logger,
	gatewayUserHandler *handlers.GatewayUserHandler,
	gatewayProjectHandler *handlers.GatewayProjectHandler,
	healthHandler *handlers.HealthHandler,
	authMiddleware *middleware.AuthMiddleware,
	rateLimitMiddleware *middleware.RateLimitMiddleware,
) *GatewayRouter {
	return &GatewayRouter{
		config:                config,
		logger:                logger,
		gatewayUserHandler:    gatewayUserHandler,
		gatewayProjectHandler: gatewayProjectHandler,
		healthHandler:         healthHandler,
		authMiddleware:        authMiddleware,
		rateLimitMiddleware:   rateLimitMiddleware,
	}
}

// SetupRoutes configures all the gateway routes
func (r *GatewayRouter) SetupRoutes() *gin.Engine {
	// Set Gin mode
	if r.config.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	// Create Gin engine
	engine := gin.New()

	// Global middleware
	engine.Use(middleware.RecoveryMiddleware(r.logger))
	engine.Use(middleware.LoggingMiddleware(r.logger))
	engine.Use(middleware.CorrelationIDMiddleware())
	engine.Use(middleware.CORSMiddleware(r.config))
	engine.Use(r.rateLimitMiddleware.GlobalRateLimit())
	engine.Use(r.rateLimitMiddleware.SlowdownMiddleware())

	// Health check routes (no auth required)
	engine.GET("/health", r.healthHandler.Health)
	engine.GET("/ready", r.healthHandler.Ready)
	engine.GET("/live", r.healthHandler.Live)

	// API Gateway routes
	r.setupGatewayRoutes(engine)

	// Swagger documentation (only in development)
	if r.config.IsDevelopment() {
		engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	// Catch-all route for 404
	engine.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, entities.ErrorResponse(
			"Route not found",
			entities.NewAPIError(entities.ErrCodeNotFound, "The requested route was not found", nil),
		))
	})

	return engine
}

// setupGatewayRoutes sets up all gateway API routes
func (r *GatewayRouter) setupGatewayRoutes(engine *gin.Engine) {
	// API v1 group
	v1 := engine.Group("/api/v1")

	// Apply API-specific middleware
	v1.Use(r.rateLimitMiddleware.EndpointRateLimit(50, 60)) // 50 requests per minute per endpoint per IP

	// Public routes (no authentication required)
	r.setupPublicGatewayRoutes(v1)

	// Protected routes (authentication required at gateway level)
	r.setupProtectedGatewayRoutes(v1)

	// Admin routes (admin role required at gateway level)
	r.setupAdminGatewayRoutes(v1)
}

// setupPublicGatewayRoutes sets up public routes that don't require authentication
func (r *GatewayRouter) setupPublicGatewayRoutes(rg *gin.RouterGroup) {
	public := rg.Group("")

	// User routes (public) - proxied to User Service
	users := public.Group("/users")
	{
		users.GET("", r.gatewayUserHandler.ListUsers)
		users.GET("/:id", r.gatewayUserHandler.GetUser)
		users.POST("", r.gatewayUserHandler.CreateUser) // User registration
	}

	// Project routes (public read-only) - proxied to Project Service
	projects := public.Group("/projects")
	{
		projects.GET("", r.gatewayProjectHandler.ListProjects)
		projects.GET("/:id", r.gatewayProjectHandler.GetProject)
	}
}

// setupProtectedGatewayRoutes sets up routes that require authentication
func (r *GatewayRouter) setupProtectedGatewayRoutes(rg *gin.RouterGroup) {
	protected := rg.Group("")
	protected.Use(r.authMiddleware.RequireAuth())

	// Apply stricter rate limiting for authenticated users
	protected.Use(r.rateLimitMiddleware.UserRateLimit(100, 60)) // 100 requests per minute per user

	// User routes (protected) - proxied to User Service
	users := protected.Group("/users")
	{
		users.PUT("/:id", r.gatewayUserHandler.UpdateUser)
		users.DELETE("/:id", r.gatewayUserHandler.DeleteUser)
	}

	// Project routes (protected) - proxied to Project Service
	projects := protected.Group("/projects")
	{
		projects.POST("", r.gatewayProjectHandler.CreateProject)
		projects.PUT("/:id", r.gatewayProjectHandler.UpdateProject)
		projects.DELETE("/:id", r.gatewayProjectHandler.DeleteProject)
	}
}

// setupAdminGatewayRoutes sets up routes that require admin role
func (r *GatewayRouter) setupAdminGatewayRoutes(rg *gin.RouterGroup) {
	admin := rg.Group("/admin")
	admin.Use(r.authMiddleware.RequireAuth())
	admin.Use(r.authMiddleware.RequireRole(entities.UserRoleAdmin))

	// Apply more generous rate limiting for admins
	admin.Use(r.rateLimitMiddleware.UserRateLimit(200, 60)) // 200 requests per minute for admins

	// Admin user management - proxied to User Service
	adminUsers := admin.Group("/users")
	{
		adminUsers.GET("", r.gatewayUserHandler.ListUsers)
		adminUsers.GET("/:id", r.gatewayUserHandler.GetUser)
		adminUsers.POST("", r.gatewayUserHandler.CreateUser)
		adminUsers.PUT("/:id", r.gatewayUserHandler.UpdateUser)
		adminUsers.DELETE("/:id", r.gatewayUserHandler.DeleteUser)
	}

	// Admin project management - proxied to Project Service
	adminProjects := admin.Group("/projects")
	{
		adminProjects.GET("", r.gatewayProjectHandler.ListProjects)
		adminProjects.GET("/:id", r.gatewayProjectHandler.GetProject)
		adminProjects.PUT("/:id", r.gatewayProjectHandler.UpdateProject)
		adminProjects.DELETE("/:id", r.gatewayProjectHandler.DeleteProject)
	}
}
