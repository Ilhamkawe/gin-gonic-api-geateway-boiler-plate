package handlers

import (
	"crowdfunding-gateway/internal/domain/entities"
	"crowdfunding-gateway/internal/infrastructure/logger"
	"crowdfunding-gateway/internal/infrastructure/services"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// GatewayProjectHandler handles project-related HTTP requests as a proxy to Project microservice
type GatewayProjectHandler struct {
	projectService *services.ProjectService
	logger         *logger.Logger
}

// NewGatewayProjectHandler creates a new GatewayProjectHandler
func NewGatewayProjectHandler(projectService *services.ProjectService, logger *logger.Logger) *GatewayProjectHandler {
	return &GatewayProjectHandler{
		projectService: projectService,
		logger:         logger,
	}
}

// extractAuthToken extracts Bearer token from Authorization header
func (h *GatewayProjectHandler) extractAuthToken(c *gin.Context) string {
	auth := c.GetHeader("Authorization")
	if auth != "" && strings.HasPrefix(auth, "Bearer ") {
		return auth[7:] // Remove "Bearer " prefix
	}
	return ""
}

// CreateProject godoc
// @Summary Create a new project
// @Description Create a new project via Project microservice
// @Tags projects
// @Accept json
// @Produce json
// @Param project body entities.ProjectCreateRequest true "Project creation request"
// @Success 201 {object} entities.APIResponse{data=entities.ProjectResponse}
// @Failure 400 {object} entities.APIResponse
// @Failure 401 {object} entities.APIResponse
// @Failure 500 {object} entities.APIResponse
// @Router /api/v1/projects [post]
// @Security ApiKeyAuth
func (h *GatewayProjectHandler) CreateProject(c *gin.Context) {
	var req entities.ProjectCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Error("Invalid request body")
		c.JSON(http.StatusBadRequest, entities.ErrorResponse(
			"Invalid request body",
			entities.NewAPIError(entities.ErrCodeValidation, err.Error(), nil),
		))
		return
	}

	authToken := h.extractAuthToken(c)
	if authToken == "" {
		h.logger.Error("No authentication token provided")
		c.JSON(http.StatusUnauthorized, entities.ErrorResponse(
			"Authentication required",
			entities.NewAPIError(entities.ErrCodeUnauthorized, "Bearer token required", nil),
		))
		return
	}

	project, err := h.projectService.CreateProject(c.Request.Context(), &req, authToken)
	if err != nil {
		h.logger.WithError(err).Error("Failed to create project via gateway")

		statusCode := http.StatusInternalServerError
		errorCode := entities.ErrCodeInternalServer

		if strings.Contains(err.Error(), "status 400") {
			statusCode = http.StatusBadRequest
			errorCode = entities.ErrCodeBadRequest
		} else if strings.Contains(err.Error(), "status 401") {
			statusCode = http.StatusUnauthorized
			errorCode = entities.ErrCodeUnauthorized
		}

		c.JSON(statusCode, entities.ErrorResponse(
			"Failed to create project",
			entities.NewAPIError(errorCode, err.Error(), nil),
		))
		return
	}

	h.logger.BusinessLogger("project_created", "project", project.ID).Info("Project created successfully via gateway")
	c.JSON(http.StatusCreated, entities.SuccessResponse("Project created successfully", project))
}

// GetProject godoc
// @Summary Get project by ID
// @Description Get project details by project ID via Project microservice
// @Tags projects
// @Accept json
// @Produce json
// @Param id path int true "Project ID"
// @Param with_user query bool false "Include user information" default(false)
// @Success 200 {object} entities.APIResponse{data=entities.ProjectResponse}
// @Failure 400 {object} entities.APIResponse
// @Failure 404 {object} entities.APIResponse
// @Failure 500 {object} entities.APIResponse
// @Router /api/v1/projects/{id} [get]
func (h *GatewayProjectHandler) GetProject(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		h.logger.WithError(err).Error("Invalid project ID")
		c.JSON(http.StatusBadRequest, entities.ErrorResponse(
			"Invalid project ID",
			entities.NewAPIError(entities.ErrCodeValidation, "Invalid project ID format", nil),
		))
		return
	}

	withUser := c.Query("with_user") == "true"
	authToken := h.extractAuthToken(c)

	project, err := h.projectService.GetProject(c.Request.Context(), uint(id), withUser, authToken)
	if err != nil {
		h.logger.WithError(err).Error("Failed to get project via gateway")

		statusCode := http.StatusInternalServerError
		errorCode := entities.ErrCodeInternalServer

		if strings.Contains(err.Error(), "not found") {
			statusCode = http.StatusNotFound
			errorCode = entities.ErrCodeNotFound
		}

		c.JSON(statusCode, entities.ErrorResponse(
			"Failed to get project",
			entities.NewAPIError(errorCode, err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusOK, entities.SuccessResponse("Project retrieved successfully", project))
}

// UpdateProject godoc
// @Summary Update project
// @Description Update project information via Project microservice
// @Tags projects
// @Accept json
// @Produce json
// @Param id path int true "Project ID"
// @Param project body entities.ProjectUpdateRequest true "Project update request"
// @Success 200 {object} entities.APIResponse{data=entities.ProjectResponse}
// @Failure 400 {object} entities.APIResponse
// @Failure 401 {object} entities.APIResponse
// @Failure 403 {object} entities.APIResponse
// @Failure 404 {object} entities.APIResponse
// @Failure 500 {object} entities.APIResponse
// @Router /api/v1/projects/{id} [put]
// @Security ApiKeyAuth
func (h *GatewayProjectHandler) UpdateProject(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		h.logger.WithError(err).Error("Invalid project ID")
		c.JSON(http.StatusBadRequest, entities.ErrorResponse(
			"Invalid project ID",
			entities.NewAPIError(entities.ErrCodeValidation, "Invalid project ID format", nil),
		))
		return
	}

	var req entities.ProjectUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Error("Invalid request body")
		c.JSON(http.StatusBadRequest, entities.ErrorResponse(
			"Invalid request body",
			entities.NewAPIError(entities.ErrCodeValidation, err.Error(), nil),
		))
		return
	}

	authToken := h.extractAuthToken(c)
	if authToken == "" {
		h.logger.Error("No authentication token provided")
		c.JSON(http.StatusUnauthorized, entities.ErrorResponse(
			"Authentication required",
			entities.NewAPIError(entities.ErrCodeUnauthorized, "Bearer token required", nil),
		))
		return
	}

	project, err := h.projectService.UpdateProject(c.Request.Context(), uint(id), &req, authToken)
	if err != nil {
		h.logger.WithError(err).Error("Failed to update project via gateway")

		statusCode := http.StatusInternalServerError
		errorCode := entities.ErrCodeInternalServer

		if strings.Contains(err.Error(), "not found") {
			statusCode = http.StatusNotFound
			errorCode = entities.ErrCodeNotFound
		} else if strings.Contains(err.Error(), "unauthorized") {
			statusCode = http.StatusForbidden
			errorCode = entities.ErrCodeForbidden
		}

		c.JSON(statusCode, entities.ErrorResponse(
			"Failed to update project",
			entities.NewAPIError(errorCode, err.Error(), nil),
		))
		return
	}

	h.logger.BusinessLogger("project_updated", "project", project.ID).Info("Project updated successfully via gateway")
	c.JSON(http.StatusOK, entities.SuccessResponse("Project updated successfully", project))
}

// DeleteProject godoc
// @Summary Delete project
// @Description Delete project by ID via Project microservice
// @Tags projects
// @Accept json
// @Produce json
// @Param id path int true "Project ID"
// @Success 200 {object} entities.APIResponse
// @Failure 400 {object} entities.APIResponse
// @Failure 401 {object} entities.APIResponse
// @Failure 403 {object} entities.APIResponse
// @Failure 404 {object} entities.APIResponse
// @Failure 500 {object} entities.APIResponse
// @Router /api/v1/projects/{id} [delete]
// @Security ApiKeyAuth
func (h *GatewayProjectHandler) DeleteProject(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		h.logger.WithError(err).Error("Invalid project ID")
		c.JSON(http.StatusBadRequest, entities.ErrorResponse(
			"Invalid project ID",
			entities.NewAPIError(entities.ErrCodeValidation, "Invalid project ID format", nil),
		))
		return
	}

	authToken := h.extractAuthToken(c)
	if authToken == "" {
		h.logger.Error("No authentication token provided")
		c.JSON(http.StatusUnauthorized, entities.ErrorResponse(
			"Authentication required",
			entities.NewAPIError(entities.ErrCodeUnauthorized, "Bearer token required", nil),
		))
		return
	}

	err = h.projectService.DeleteProject(c.Request.Context(), uint(id), authToken)
	if err != nil {
		h.logger.WithError(err).Error("Failed to delete project via gateway")

		statusCode := http.StatusInternalServerError
		errorCode := entities.ErrCodeInternalServer

		if strings.Contains(err.Error(), "not found") {
			statusCode = http.StatusNotFound
			errorCode = entities.ErrCodeNotFound
		} else if strings.Contains(err.Error(), "unauthorized") {
			statusCode = http.StatusForbidden
			errorCode = entities.ErrCodeForbidden
		}

		c.JSON(statusCode, entities.ErrorResponse(
			"Failed to delete project",
			entities.NewAPIError(errorCode, err.Error(), nil),
		))
		return
	}

	h.logger.BusinessLogger("project_deleted", "project", id).Info("Project deleted successfully via gateway")
	c.JSON(http.StatusOK, entities.SuccessResponse("Project deleted successfully", nil))
}

// ListProjects godoc
// @Summary List projects
// @Description Get a paginated list of projects via Project microservice
// @Tags projects
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Number of items per page" default(10)
// @Param status query string false "Filter by project status" Enums(draft,active,completed,cancelled)
// @Param user_id query int false "Filter by user ID"
// @Success 200 {object} entities.APIResponse{data=[]entities.ProjectResponse,meta=entities.Meta}
// @Failure 400 {object} entities.APIResponse
// @Failure 500 {object} entities.APIResponse
// @Router /api/v1/projects [get]
func (h *GatewayProjectHandler) ListProjects(c *gin.Context) {
	var pagination entities.PaginationRequest
	if err := c.ShouldBindQuery(&pagination); err != nil {
		h.logger.WithError(err).Error("Invalid pagination parameters")
		c.JSON(http.StatusBadRequest, entities.ErrorResponse(
			"Invalid pagination parameters",
			entities.NewAPIError(entities.ErrCodeValidation, err.Error(), nil),
		))
		return
	}

	// Set defaults if not provided
	if pagination.Page == 0 {
		pagination.Page = 1
	}
	if pagination.Limit == 0 {
		pagination.Limit = 10
	}

	// Get optional filters
	status := c.Query("status")
	userIDStr := c.Query("user_id")
	var userID uint

	if userIDStr != "" {
		parsedUserID, err := strconv.ParseUint(userIDStr, 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, entities.ErrorResponse(
				"Invalid user ID",
				entities.NewAPIError(entities.ErrCodeValidation, "Invalid user ID format", nil),
			))
			return
		}
		userID = uint(parsedUserID)
	}

	authToken := h.extractAuthToken(c)

	projects, meta, err := h.projectService.ListProjects(c.Request.Context(), &pagination, status, userID, authToken)
	if err != nil {
		h.logger.WithError(err).Error("Failed to list projects via gateway")
		c.JSON(http.StatusInternalServerError, entities.ErrorResponse(
			"Failed to list projects",
			entities.NewAPIError(entities.ErrCodeInternalServer, err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusOK, entities.SuccessResponseWithMeta("Projects retrieved successfully", projects, meta))
}
