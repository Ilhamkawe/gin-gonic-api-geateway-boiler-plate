package repositories

import (
	"context"
	"crowdfunding-gateway/internal/domain/entities"
)

// ProjectRepository defines the interface for project data operations
type ProjectRepository interface {
	// Create creates a new project
	Create(ctx context.Context, project *entities.Project) error

	// GetByID retrieves a project by ID
	GetByID(ctx context.Context, id uint) (*entities.Project, error)

	// GetByIDWithUser retrieves a project by ID with user information
	GetByIDWithUser(ctx context.Context, id uint) (*entities.Project, error)

	// Update updates an existing project
	Update(ctx context.Context, project *entities.Project) error

	// Delete soft deletes a project
	Delete(ctx context.Context, id uint) error

	// List retrieves projects with pagination
	List(ctx context.Context, pagination *entities.PaginationRequest) ([]*entities.Project, int64, error)

	// ListByUserID retrieves projects by user ID with pagination
	ListByUserID(ctx context.Context, userID uint, pagination *entities.PaginationRequest) ([]*entities.Project, int64, error)

	// ListByStatus retrieves projects by status with pagination
	ListByStatus(ctx context.Context, status entities.ProjectStatus, pagination *entities.PaginationRequest) ([]*entities.Project, int64, error)

	// UpdateRaisedAmount updates the raised amount for a project
	UpdateRaisedAmount(ctx context.Context, projectID uint, amount float64) error

	// Exists checks if a project exists by ID
	Exists(ctx context.Context, id uint) (bool, error)

	// ExistsByUserID checks if a project exists by user ID and project ID
	ExistsByUserID(ctx context.Context, projectID, userID uint) (bool, error)
}
