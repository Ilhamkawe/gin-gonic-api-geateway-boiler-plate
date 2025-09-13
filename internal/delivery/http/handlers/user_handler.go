package handlers

import (
	"crowdfunding-gateway/internal/domain/entities"
	"crowdfunding-gateway/internal/infrastructure/logger"
	"crowdfunding-gateway/internal/infrastructure/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// UserHandler handles user-related HTTP requests as a proxy to User microservice
type UserHandler struct {
	userService *services.UserService
	logger      *logger.Logger
}

// NewUserHandler creates a new UserHandler
func NewUserHandler(userService *services.UserService, logger *logger.Logger) *UserHandler {
	return &UserHandler{
		userService: userService,
		logger:      logger,
	}
}

// CreateUser godoc
// @Summary Create a new user
// @Description Create a new user via User microservice
// @Tags users
// @Accept json
// @Produce json
// @Param user body entities.UserCreateRequest true "User creation request"
// @Success 201 {object} entities.APIResponse{data=entities.UserResponse}
// @Failure 400 {object} entities.APIResponse
// @Failure 409 {object} entities.APIResponse
// @Failure 500 {object} entities.APIResponse
// @Router /api/v1/users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req entities.UserCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Error("Invalid request body")
		c.JSON(http.StatusBadRequest, entities.ErrorResponse(
			"Invalid request body",
			entities.NewAPIError(entities.ErrCodeValidation, err.Error(), nil),
		))
		return
	}

	// Extract auth token if present
	authToken := ""
	if auth := c.GetHeader("Authorization"); auth != "" {
		authToken = auth[7:] // Remove "Bearer " prefix
	}

	user, err := h.userService.CreateUser(c.Request.Context(), &req, authToken)
	if err != nil {
		h.logger.WithError(err).Error("Failed to create user")

		statusCode := http.StatusInternalServerError
		errorCode := entities.ErrCodeInternalServer

		// Check for specific error types
		if err.Error() == "user with email "+req.Email+" already exists" {
			statusCode = http.StatusConflict
			errorCode = entities.ErrCodeConflict
		}

		c.JSON(statusCode, entities.ErrorResponse(
			"Failed to create user",
			entities.NewAPIError(errorCode, err.Error(), nil),
		))
		return
	}

	h.logger.BusinessLogger("user_created", "user", user.ID).Info("User created successfully via gateway")
	c.JSON(http.StatusCreated, entities.SuccessResponse("User created successfully", user))
}

// GetUser godoc
// @Summary Get user by ID
// @Description Get user details by user ID
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} entities.APIResponse{data=entities.UserResponse}
// @Failure 400 {object} entities.APIResponse
// @Failure 404 {object} entities.APIResponse
// @Failure 500 {object} entities.APIResponse
// @Router /api/v1/users/{id} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		h.logger.WithError(err).Error("Invalid user ID")
		c.JSON(http.StatusBadRequest, entities.ErrorResponse(
			"Invalid user ID",
			entities.NewAPIError(entities.ErrCodeValidation, "Invalid user ID format", nil),
		))
		return
	}

	user, err := h.userUseCase.GetUser(c.Request.Context(), uint(id))
	if err != nil {
		h.logger.WithError(err).Error("Failed to get user")

		statusCode := http.StatusInternalServerError
		errorCode := entities.ErrCodeInternalServer

		if err.Error() == "user not found" {
			statusCode = http.StatusNotFound
			errorCode = entities.ErrCodeNotFound
		}

		c.JSON(statusCode, entities.ErrorResponse(
			"Failed to get user",
			entities.NewAPIError(errorCode, err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusOK, entities.SuccessResponse("User retrieved successfully", user))
}

// UpdateUser godoc
// @Summary Update user
// @Description Update user information
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Param user body entities.UserUpdateRequest true "User update request"
// @Success 200 {object} entities.APIResponse{data=entities.UserResponse}
// @Failure 400 {object} entities.APIResponse
// @Failure 404 {object} entities.APIResponse
// @Failure 500 {object} entities.APIResponse
// @Router /api/v1/users/{id} [put]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		h.logger.WithError(err).Error("Invalid user ID")
		c.JSON(http.StatusBadRequest, entities.ErrorResponse(
			"Invalid user ID",
			entities.NewAPIError(entities.ErrCodeValidation, "Invalid user ID format", nil),
		))
		return
	}

	var req entities.UserUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Error("Invalid request body")
		c.JSON(http.StatusBadRequest, entities.ErrorResponse(
			"Invalid request body",
			entities.NewAPIError(entities.ErrCodeValidation, err.Error(), nil),
		))
		return
	}

	user, err := h.userUseCase.UpdateUser(c.Request.Context(), uint(id), &req)
	if err != nil {
		h.logger.WithError(err).Error("Failed to update user")

		statusCode := http.StatusInternalServerError
		errorCode := entities.ErrCodeInternalServer

		if err.Error() == "user not found" {
			statusCode = http.StatusNotFound
			errorCode = entities.ErrCodeNotFound
		}

		c.JSON(statusCode, entities.ErrorResponse(
			"Failed to update user",
			entities.NewAPIError(errorCode, err.Error(), nil),
		))
		return
	}

	h.logger.BusinessLogger("user_updated", "user", user.ID).Info("User updated successfully")
	c.JSON(http.StatusOK, entities.SuccessResponse("User updated successfully", user))
}

// DeleteUser godoc
// @Summary Delete user
// @Description Delete user by ID
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} entities.APIResponse
// @Failure 400 {object} entities.APIResponse
// @Failure 404 {object} entities.APIResponse
// @Failure 500 {object} entities.APIResponse
// @Router /api/v1/users/{id} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		h.logger.WithError(err).Error("Invalid user ID")
		c.JSON(http.StatusBadRequest, entities.ErrorResponse(
			"Invalid user ID",
			entities.NewAPIError(entities.ErrCodeValidation, "Invalid user ID format", nil),
		))
		return
	}

	err = h.userUseCase.DeleteUser(c.Request.Context(), uint(id))
	if err != nil {
		h.logger.WithError(err).Error("Failed to delete user")

		statusCode := http.StatusInternalServerError
		errorCode := entities.ErrCodeInternalServer

		if err.Error() == "user not found" {
			statusCode = http.StatusNotFound
			errorCode = entities.ErrCodeNotFound
		}

		c.JSON(statusCode, entities.ErrorResponse(
			"Failed to delete user",
			entities.NewAPIError(errorCode, err.Error(), nil),
		))
		return
	}

	h.logger.BusinessLogger("user_deleted", "user", id).Info("User deleted successfully")
	c.JSON(http.StatusOK, entities.SuccessResponse("User deleted successfully", nil))
}

// ListUsers godoc
// @Summary List users
// @Description Get a paginated list of users
// @Tags users
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Number of items per page" default(10)
// @Success 200 {object} entities.APIResponse{data=[]entities.UserResponse,meta=entities.Meta}
// @Failure 400 {object} entities.APIResponse
// @Failure 500 {object} entities.APIResponse
// @Router /api/v1/users [get]
func (h *UserHandler) ListUsers(c *gin.Context) {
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

	users, meta, err := h.userUseCase.ListUsers(c.Request.Context(), &pagination)
	if err != nil {
		h.logger.WithError(err).Error("Failed to list users")
		c.JSON(http.StatusInternalServerError, entities.ErrorResponse(
			"Failed to list users",
			entities.NewAPIError(entities.ErrCodeInternalServer, err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusOK, entities.SuccessResponseWithMeta("Users retrieved successfully", users, meta))
}
