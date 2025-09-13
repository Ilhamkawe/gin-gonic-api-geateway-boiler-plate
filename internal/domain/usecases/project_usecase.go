package usecases

import (
	"context"
	"crowdfunding-gateway/internal/domain/entities"
	"crowdfunding-gateway/internal/domain/repositories"
	"fmt"
)

// ProjectUseCase defines the interface for project business logic
type ProjectUseCase interface {
	// CreateProject creates a new project
	CreateProject(ctx context.Context, userID uint, req *entities.ProjectCreateRequest) (*entities.ProjectResponse, error)

	// GetProject retrieves a project by ID
	GetProject(ctx context.Context, id uint) (*entities.ProjectResponse, error)

	// GetProjectWithUser retrieves a project by ID with user information
	GetProjectWithUser(ctx context.Context, id uint) (*entities.ProjectResponse, error)

	// UpdateProject updates an existing project
	UpdateProject(ctx context.Context, id, userID uint, req *entities.ProjectUpdateRequest) (*entities.ProjectResponse, error)

	// DeleteProject deletes a project
	DeleteProject(ctx context.Context, id, userID uint) error

	// ListProjects retrieves projects with pagination
	ListProjects(ctx context.Context, pagination *entities.PaginationRequest) ([]*entities.ProjectResponse, *entities.Meta, error)

	// ListProjectsByUser retrieves projects by user ID with pagination
	ListProjectsByUser(ctx context.Context, userID uint, pagination *entities.PaginationRequest) ([]*entities.ProjectResponse, *entities.Meta, error)

	// ListProjectsByStatus retrieves projects by status with pagination
	ListProjectsByStatus(ctx context.Context, status entities.ProjectStatus, pagination *entities.PaginationRequest) ([]*entities.ProjectResponse, *entities.Meta, error)

	// UpdateProjectFunding updates the raised amount for a project
	UpdateProjectFunding(ctx context.Context, projectID uint, amount float64) error

	// ValidateProjectOwnership validates if user owns the project
	ValidateProjectOwnership(ctx context.Context, projectID, userID uint) error
}

// projectUseCase implements ProjectUseCase interface
type projectUseCase struct {
	projectRepo repositories.ProjectRepository
	userRepo    repositories.UserRepository
}

// NewProjectUseCase creates a new instance of ProjectUseCase
func NewProjectUseCase(projectRepo repositories.ProjectRepository, userRepo repositories.UserRepository) ProjectUseCase {
	return &projectUseCase{
		projectRepo: projectRepo,
		userRepo:    userRepo,
	}
}

// CreateProject creates a new project
func (uc *projectUseCase) CreateProject(ctx context.Context, userID uint, req *entities.ProjectCreateRequest) (*entities.ProjectResponse, error) {
	// Validate user exists and is active
	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("user not found")
	}
	if !user.IsActive {
		return nil, fmt.Errorf("user is not active")
	}

	// Validate dates
	if req.StartDate != nil && req.EndDate != nil {
		if req.EndDate.Before(*req.StartDate) {
			return nil, fmt.Errorf("end date cannot be before start date")
		}
	}

	// Create project entity
	project := &entities.Project{
		Title:       req.Title,
		Description: req.Description,
		GoalAmount:  req.GoalAmount,
		UserID:      userID,
		Status:      entities.ProjectStatusDraft,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
	}

	// Save project
	if err := uc.projectRepo.Create(ctx, project); err != nil {
		return nil, fmt.Errorf("failed to create project: %w", err)
	}

	response := project.ToResponse()
	return &response, nil
}

// GetProject retrieves a project by ID
func (uc *projectUseCase) GetProject(ctx context.Context, id uint) (*entities.ProjectResponse, error) {
	project, err := uc.projectRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}
	if project == nil {
		return nil, fmt.Errorf("project not found")
	}

	response := project.ToResponse()
	return &response, nil
}

// GetProjectWithUser retrieves a project by ID with user information
func (uc *projectUseCase) GetProjectWithUser(ctx context.Context, id uint) (*entities.ProjectResponse, error) {
	project, err := uc.projectRepo.GetByIDWithUser(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get project with user: %w", err)
	}
	if project == nil {
		return nil, fmt.Errorf("project not found")
	}

	response := project.ToResponse()
	return &response, nil
}

// UpdateProject updates an existing project
func (uc *projectUseCase) UpdateProject(ctx context.Context, id, userID uint, req *entities.ProjectUpdateRequest) (*entities.ProjectResponse, error) {
	// Get existing project
	project, err := uc.projectRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}
	if project == nil {
		return nil, fmt.Errorf("project not found")
	}

	// Validate ownership
	if project.UserID != userID {
		return nil, fmt.Errorf("unauthorized: user does not own this project")
	}

	// Update fields
	if req.Title != "" {
		project.Title = req.Title
	}
	if req.Description != "" {
		project.Description = req.Description
	}
	if req.GoalAmount != nil && *req.GoalAmount > 0 {
		project.GoalAmount = *req.GoalAmount
	}
	if req.Status != "" {
		// Validate status transition
		if err := uc.validateStatusTransition(project.Status, req.Status); err != nil {
			return nil, err
		}
		project.Status = req.Status
	}
	if req.StartDate != nil {
		project.StartDate = req.StartDate
	}
	if req.EndDate != nil {
		project.EndDate = req.EndDate
	}

	// Validate dates
	if project.StartDate != nil && project.EndDate != nil {
		if project.EndDate.Before(*project.StartDate) {
			return nil, fmt.Errorf("end date cannot be before start date")
		}
	}

	// Save updated project
	if err := uc.projectRepo.Update(ctx, project); err != nil {
		return nil, fmt.Errorf("failed to update project: %w", err)
	}

	response := project.ToResponse()
	return &response, nil
}

// DeleteProject deletes a project
func (uc *projectUseCase) DeleteProject(ctx context.Context, id, userID uint) error {
	// Validate ownership
	if err := uc.ValidateProjectOwnership(ctx, id, userID); err != nil {
		return err
	}

	// Delete project
	if err := uc.projectRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete project: %w", err)
	}

	return nil
}

// ListProjects retrieves projects with pagination
func (uc *projectUseCase) ListProjects(ctx context.Context, pagination *entities.PaginationRequest) ([]*entities.ProjectResponse, *entities.Meta, error) {
	projects, total, err := uc.projectRepo.List(ctx, pagination)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to list projects: %w", err)
	}

	return uc.convertProjectsToResponse(projects, total, pagination)
}

// ListProjectsByUser retrieves projects by user ID with pagination
func (uc *projectUseCase) ListProjectsByUser(ctx context.Context, userID uint, pagination *entities.PaginationRequest) ([]*entities.ProjectResponse, *entities.Meta, error) {
	projects, total, err := uc.projectRepo.ListByUserID(ctx, userID, pagination)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to list projects by user: %w", err)
	}

	return uc.convertProjectsToResponse(projects, total, pagination)
}

// ListProjectsByStatus retrieves projects by status with pagination
func (uc *projectUseCase) ListProjectsByStatus(ctx context.Context, status entities.ProjectStatus, pagination *entities.PaginationRequest) ([]*entities.ProjectResponse, *entities.Meta, error) {
	projects, total, err := uc.projectRepo.ListByStatus(ctx, status, pagination)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to list projects by status: %w", err)
	}

	return uc.convertProjectsToResponse(projects, total, pagination)
}

// UpdateProjectFunding updates the raised amount for a project
func (uc *projectUseCase) UpdateProjectFunding(ctx context.Context, projectID uint, amount float64) error {
	// Validate project exists
	exists, err := uc.projectRepo.Exists(ctx, projectID)
	if err != nil {
		return fmt.Errorf("failed to check project existence: %w", err)
	}
	if !exists {
		return fmt.Errorf("project not found")
	}

	// Update raised amount
	if err := uc.projectRepo.UpdateRaisedAmount(ctx, projectID, amount); err != nil {
		return fmt.Errorf("failed to update project funding: %w", err)
	}

	return nil
}

// ValidateProjectOwnership validates if user owns the project
func (uc *projectUseCase) ValidateProjectOwnership(ctx context.Context, projectID, userID uint) error {
	exists, err := uc.projectRepo.ExistsByUserID(ctx, projectID, userID)
	if err != nil {
		return fmt.Errorf("failed to check project ownership: %w", err)
	}
	if !exists {
		return fmt.Errorf("unauthorized: user does not own this project or project does not exist")
	}

	return nil
}

// Helper functions

// convertProjectsToResponse converts projects to response format with metadata
func (uc *projectUseCase) convertProjectsToResponse(projects []*entities.Project, total int64, pagination *entities.PaginationRequest) ([]*entities.ProjectResponse, *entities.Meta, error) {
	// Convert to response
	responses := make([]*entities.ProjectResponse, len(projects))
	for i, project := range projects {
		response := project.ToResponse()
		responses[i] = &response
	}

	// Calculate metadata
	totalPages := int(total) / pagination.Limit
	if int(total)%pagination.Limit != 0 {
		totalPages++
	}

	meta := &entities.Meta{
		Page:      pagination.Page,
		Limit:     pagination.Limit,
		Total:     total,
		TotalPage: totalPages,
	}

	return responses, meta, nil
}

// validateStatusTransition validates if status transition is allowed
func (uc *projectUseCase) validateStatusTransition(current, new entities.ProjectStatus) error {
	// Define allowed transitions
	allowedTransitions := map[entities.ProjectStatus][]entities.ProjectStatus{
		entities.ProjectStatusDraft: {
			entities.ProjectStatusActive,
			entities.ProjectStatusCancelled,
		},
		entities.ProjectStatusActive: {
			entities.ProjectStatusCompleted,
			entities.ProjectStatusCancelled,
		},
		entities.ProjectStatusCompleted: {}, // No transitions allowed from completed
		entities.ProjectStatusCancelled: {}, // No transitions allowed from cancelled
	}

	allowed, exists := allowedTransitions[current]
	if !exists {
		return fmt.Errorf("invalid current status: %s", current)
	}

	for _, allowedStatus := range allowed {
		if allowedStatus == new {
			return nil
		}
	}

	return fmt.Errorf("status transition from %s to %s is not allowed", current, new)
}
