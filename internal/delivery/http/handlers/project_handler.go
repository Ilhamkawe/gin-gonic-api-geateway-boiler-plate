package handlers

import (
	"crowdfunding-gateway/internal/domain/entities"
	"crowdfunding-gateway/internal/domain/usecases"
	"crowdfunding-gateway/internal/infrastructure/logger"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// ProjectHandler handles project-related HTTP requests
type ProjectHandler struct {
	projectUseCase usecases.ProjectUseCase
	logger         *logger.Logger
}

// NewProjectHandler creates a new ProjectHandler
func NewProjectHandler(projectUseCase usecases.ProjectUseCase, logger *logger.Logger) *ProjectHandler {
	return &ProjectHandler{
		projectUseCase: projectUseCase,
		logger:         logger,
	}
}

// CreateProject godoc
// @Summary Create a new project
// @Description Create a new project for the authenticated user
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
func (h *ProjectHandler) CreateProject(c *gin.Context) {
	// Get user ID from context (set by auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		h.logger.Error("User ID not found in context")
		c.JSON(http.StatusUnauthorized, entities.ErrorResponse(
			"Unauthorized",
			entities.NewAPIError(entities.ErrCodeUnauthorized, "User not authenticated", nil),
		))
		return
	}

	var req entities.ProjectCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Error("Invalid request body")
		c.JSON(http.StatusBadRequest, entities.ErrorResponse(
			"Invalid request body",
			entities.NewAPIError(entities.ErrCodeValidation, err.Error(), nil),
		))
		return
	}

	project, err := h.projectUseCase.CreateProject(c.Request.Context(), userID.(uint), &req)
	if err != nil {
		h.logger.WithError(err).Error("Failed to create project")
		c.JSON(http.StatusInternalServerError, entities.ErrorResponse(
			"Failed to create project",
			entities.NewAPIError(entities.ErrCodeInternalServer, err.Error(), nil),
		))
		return
	}

	h.logger.BusinessLogger("project_created", "project", project.ID).Info("Project created successfully")
	c.JSON(http.StatusCreated, entities.SuccessResponse("Project created successfully", project))
}

// GetProject godoc
// @Summary Get project by ID
// @Description Get project details by project ID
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
func (h *ProjectHandler) GetProject(c *gin.Context) {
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

	var project *entities.ProjectResponse
	if withUser {
		project, err = h.projectUseCase.GetProjectWithUser(c.Request.Context(), uint(id))
	} else {
		project, err = h.projectUseCase.GetProject(c.Request.Context(), uint(id))
	}

	if err != nil {
		h.logger.WithError(err).Error("Failed to get project")

		statusCode := http.StatusInternalServerError
		errorCode := entities.ErrCodeInternalServer

		if err.Error() == "project not found" {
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
// @Description Update project information (only by project owner)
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
func (h *ProjectHandler) UpdateProject(c *gin.Context) {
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

	// Get user ID from context (set by auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		h.logger.Error("User ID not found in context")
		c.JSON(http.StatusUnauthorized, entities.ErrorResponse(
			"Unauthorized",
			entities.NewAPIError(entities.ErrCodeUnauthorized, "User not authenticated", nil),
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

	project, err := h.projectUseCase.UpdateProject(c.Request.Context(), uint(id), userID.(uint), &req)
	if err != nil {
		h.logger.WithError(err).Error("Failed to update project")

		statusCode := http.StatusInternalServerError
		errorCode := entities.ErrCodeInternalServer

		switch err.Error() {
		case "project not found":
			statusCode = http.StatusNotFound
			errorCode = entities.ErrCodeNotFound
		case "unauthorized: user does not own this project":
			statusCode = http.StatusForbidden
			errorCode = entities.ErrCodeForbidden
		}

		c.JSON(statusCode, entities.ErrorResponse(
			"Failed to update project",
			entities.NewAPIError(errorCode, err.Error(), nil),
		))
		return
	}

	h.logger.BusinessLogger("project_updated", "project", project.ID).Info("Project updated successfully")
	c.JSON(http.StatusOK, entities.SuccessResponse("Project updated successfully", project))
}

// DeleteProject godoc
// @Summary Delete project
// @Description Delete project by ID (only by project owner)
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
func (h *ProjectHandler) DeleteProject(c *gin.Context) {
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

	// Get user ID from context (set by auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		h.logger.Error("User ID not found in context")
		c.JSON(http.StatusUnauthorized, entities.ErrorResponse(
			"Unauthorized",
			entities.NewAPIError(entities.ErrCodeUnauthorized, "User not authenticated", nil),
		))
		return
	}

	err = h.projectUseCase.DeleteProject(c.Request.Context(), uint(id), userID.(uint))
	if err != nil {
		h.logger.WithError(err).Error("Failed to delete project")

		statusCode := http.StatusInternalServerError
		errorCode := entities.ErrCodeInternalServer

		switch err.Error() {
		case "unauthorized: user does not own this project or project does not exist":
			statusCode = http.StatusForbidden
			errorCode = entities.ErrCodeForbidden
		}

		c.JSON(statusCode, entities.ErrorResponse(
			"Failed to delete project",
			entities.NewAPIError(errorCode, err.Error(), nil),
		))
		return
	}

	h.logger.BusinessLogger("project_deleted", "project", id).Info("Project deleted successfully")
	c.JSON(http.StatusOK, entities.SuccessResponse("Project deleted successfully", nil))
}

// ListProjects godoc
// @Summary List projects
// @Description Get a paginated list of projects with optional filters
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
func (h *ProjectHandler) ListProjects(c *gin.Context) {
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

	var projects []*entities.ProjectResponse
	var meta *entities.Meta
	var err error

	if status != "" {
		// Validate status
		projectStatus := entities.ProjectStatus(status)
		if projectStatus != entities.ProjectStatusDraft &&
			projectStatus != entities.ProjectStatusActive &&
			projectStatus != entities.ProjectStatusCompleted &&
			projectStatus != entities.ProjectStatusCancelled {
			c.JSON(http.StatusBadRequest, entities.ErrorResponse(
				"Invalid status",
				entities.NewAPIError(entities.ErrCodeValidation, "Invalid project status", nil),
			))
			return
		}

		projects, meta, err = h.projectUseCase.ListProjectsByStatus(c.Request.Context(), projectStatus, &pagination)
	} else if userIDStr != "" {
		userID, parseErr := strconv.ParseUint(userIDStr, 10, 32)
		if parseErr != nil {
			c.JSON(http.StatusBadRequest, entities.ErrorResponse(
				"Invalid user ID",
				entities.NewAPIError(entities.ErrCodeValidation, "Invalid user ID format", nil),
			))
			return
		}

		projects, meta, err = h.projectUseCase.ListProjectsByUser(c.Request.Context(), uint(userID), &pagination)
	} else {
		projects, meta, err = h.projectUseCase.ListProjects(c.Request.Context(), &pagination)
	}

	if err != nil {
		h.logger.WithError(err).Error("Failed to list projects")
		c.JSON(http.StatusInternalServerError, entities.ErrorResponse(
			"Failed to list projects",
			entities.NewAPIError(entities.ErrCodeInternalServer, err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusOK, entities.SuccessResponseWithMeta("Projects retrieved successfully", projects, meta))
}
