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

// Router holds all the dependencies for routes
type Router struct {
	config              *config.Config
	logger              *logger.Logger
	userHandler         *handlers.UserHandler
	projectHandler      *handlers.ProjectHandler
	healthHandler       *handlers.HealthHandler
	authMiddleware      *middleware.AuthMiddleware
	rateLimitMiddleware *middleware.RateLimitMiddleware
}

// NewRouter creates a new router with all dependencies
func NewRouter(
	config *config.Config,
	logger *logger.Logger,
	userHandler *handlers.UserHandler,
	projectHandler *handlers.ProjectHandler,
	healthHandler *handlers.HealthHandler,
	authMiddleware *middleware.AuthMiddleware,
	rateLimitMiddleware *middleware.RateLimitMiddleware,
) *Router {
	return &Router{
		config:              config,
		logger:              logger,
		userHandler:         userHandler,
		projectHandler:      projectHandler,
		healthHandler:       healthHandler,
		authMiddleware:      authMiddleware,
		rateLimitMiddleware: rateLimitMiddleware,
	}
}

// SetupRoutes configures all the routes
func (r *Router) SetupRoutes() *gin.Engine {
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

	// API routes
	r.setupAPIRoutes(engine)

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

// setupAPIRoutes sets up all API routes
func (r *Router) setupAPIRoutes(engine *gin.Engine) {
	// API v1 group
	v1 := engine.Group("/api/v1")

	// Apply API-specific middleware
	v1.Use(r.rateLimitMiddleware.EndpointRateLimit(50, 60)) // 50 requests per minute per endpoint per IP

	// Public routes (no authentication required)
	r.setupPublicRoutes(v1)

	// Protected routes (authentication required)
	r.setupProtectedRoutes(v1)

	// Admin routes (admin role required)
	r.setupAdminRoutes(v1)
}

// setupPublicRoutes sets up public routes that don't require authentication
func (r *Router) setupPublicRoutes(rg *gin.RouterGroup) {
	public := rg.Group("")

	// User routes (public)
	users := public.Group("/users")
	{
		users.GET("", r.userHandler.ListUsers)
		users.GET("/:id", r.userHandler.GetUser)
		users.POST("", r.userHandler.CreateUser) // User registration
	}

	// Project routes (public read-only)
	projects := public.Group("/projects")
	{
		projects.GET("", r.projectHandler.ListProjects)
		projects.GET("/:id", r.projectHandler.GetProject)
	}
}

// setupProtectedRoutes sets up routes that require authentication
func (r *Router) setupProtectedRoutes(rg *gin.RouterGroup) {
	protected := rg.Group("")
	protected.Use(r.authMiddleware.RequireAuth())

	// Apply stricter rate limiting for authenticated users
	protected.Use(r.rateLimitMiddleware.UserRateLimit(100, 60)) // 100 requests per minute per user

	// User routes (protected)
	users := protected.Group("/users")
	{
		users.PUT("/:id", r.userHandler.UpdateUser)
		users.DELETE("/:id", r.userHandler.DeleteUser)
	}

	// Project routes (protected)
	projects := protected.Group("/projects")
	{
		projects.POST("", r.projectHandler.CreateProject)
		projects.PUT("/:id", r.projectHandler.UpdateProject)
		projects.DELETE("/:id", r.projectHandler.DeleteProject)
	}
}

// setupAdminRoutes sets up routes that require admin role
func (r *Router) setupAdminRoutes(rg *gin.RouterGroup) {
	admin := rg.Group("/admin")
	admin.Use(r.authMiddleware.RequireAuth())
	admin.Use(r.authMiddleware.RequireRole(entities.UserRoleAdmin))

	// Apply more generous rate limiting for admins
	admin.Use(r.rateLimitMiddleware.UserRateLimit(200, 60)) // 200 requests per minute for admins

	// Admin user management
	adminUsers := admin.Group("/users")
	{
		adminUsers.GET("", r.userHandler.ListUsers)
		adminUsers.GET("/:id", r.userHandler.GetUser)
		adminUsers.POST("", r.userHandler.CreateUser)
		adminUsers.PUT("/:id", r.userHandler.UpdateUser)
		adminUsers.DELETE("/:id", r.userHandler.DeleteUser)
	}

	// Admin project management
	adminProjects := admin.Group("/projects")
	{
		adminProjects.GET("", r.projectHandler.ListProjects)
		adminProjects.GET("/:id", r.projectHandler.GetProject)
		adminProjects.PUT("/:id", r.projectHandler.UpdateProject)
		adminProjects.DELETE("/:id", r.projectHandler.DeleteProject)
	}
}
