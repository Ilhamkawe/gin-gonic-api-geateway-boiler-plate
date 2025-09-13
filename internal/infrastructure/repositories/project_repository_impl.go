package repositories

import (
	"context"
	"crowdfunding-gateway/internal/domain/entities"
	"crowdfunding-gateway/internal/domain/repositories"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

// projectRepositoryImpl implements the ProjectRepository interface
type projectRepositoryImpl struct {
	db *gorm.DB
}

// NewProjectRepository creates a new instance of ProjectRepository
func NewProjectRepository(db *gorm.DB) repositories.ProjectRepository {
	return &projectRepositoryImpl{
		db: db,
	}
}

// Create creates a new project
func (r *projectRepositoryImpl) Create(ctx context.Context, project *entities.Project) error {
	if err := r.db.WithContext(ctx).Create(project).Error; err != nil {
		return fmt.Errorf("failed to create project: %w", err)
	}
	return nil
}

// GetByID retrieves a project by ID
func (r *projectRepositoryImpl) GetByID(ctx context.Context, id uint) (*entities.Project, error) {
	var project entities.Project
	err := r.db.WithContext(ctx).First(&project, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get project by id: %w", err)
	}
	return &project, nil
}

// GetByIDWithUser retrieves a project by ID with user information
func (r *projectRepositoryImpl) GetByIDWithUser(ctx context.Context, id uint) (*entities.Project, error) {
	var project entities.Project
	err := r.db.WithContext(ctx).Preload("User").First(&project, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get project with user by id: %w", err)
	}
	return &project, nil
}

// Update updates an existing project
func (r *projectRepositoryImpl) Update(ctx context.Context, project *entities.Project) error {
	if err := r.db.WithContext(ctx).Save(project).Error; err != nil {
		return fmt.Errorf("failed to update project: %w", err)
	}
	return nil
}

// Delete soft deletes a project
func (r *projectRepositoryImpl) Delete(ctx context.Context, id uint) error {
	if err := r.db.WithContext(ctx).Delete(&entities.Project{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete project: %w", err)
	}
	return nil
}

// List retrieves projects with pagination
func (r *projectRepositoryImpl) List(ctx context.Context, pagination *entities.PaginationRequest) ([]*entities.Project, int64, error) {
	var projects []*entities.Project
	var total int64

	// Count total records
	if err := r.db.WithContext(ctx).Model(&entities.Project{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count projects: %w", err)
	}

	// Get paginated records
	offset := pagination.GetOffset()
	if err := r.db.WithContext(ctx).
		Preload("User").
		Offset(offset).
		Limit(pagination.Limit).
		Order("created_at DESC").
		Find(&projects).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list projects: %w", err)
	}

	return projects, total, nil
}

// ListByUserID retrieves projects by user ID with pagination
func (r *projectRepositoryImpl) ListByUserID(ctx context.Context, userID uint, pagination *entities.PaginationRequest) ([]*entities.Project, int64, error) {
	var projects []*entities.Project
	var total int64

	// Count total records
	if err := r.db.WithContext(ctx).Model(&entities.Project{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count projects by user: %w", err)
	}

	// Get paginated records
	offset := pagination.GetOffset()
	if err := r.db.WithContext(ctx).
		Preload("User").
		Where("user_id = ?", userID).
		Offset(offset).
		Limit(pagination.Limit).
		Order("created_at DESC").
		Find(&projects).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list projects by user: %w", err)
	}

	return projects, total, nil
}

// ListByStatus retrieves projects by status with pagination
func (r *projectRepositoryImpl) ListByStatus(ctx context.Context, status entities.ProjectStatus, pagination *entities.PaginationRequest) ([]*entities.Project, int64, error) {
	var projects []*entities.Project
	var total int64

	// Count total records
	if err := r.db.WithContext(ctx).Model(&entities.Project{}).Where("status = ?", status).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count projects by status: %w", err)
	}

	// Get paginated records
	offset := pagination.GetOffset()
	if err := r.db.WithContext(ctx).
		Preload("User").
		Where("status = ?", status).
		Offset(offset).
		Limit(pagination.Limit).
		Order("created_at DESC").
		Find(&projects).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list projects by status: %w", err)
	}

	return projects, total, nil
}

// UpdateRaisedAmount updates the raised amount for a project
func (r *projectRepositoryImpl) UpdateRaisedAmount(ctx context.Context, projectID uint, amount float64) error {
	if err := r.db.WithContext(ctx).Model(&entities.Project{}).
		Where("id = ?", projectID).
		Update("raised_amount", amount).Error; err != nil {
		return fmt.Errorf("failed to update raised amount: %w", err)
	}
	return nil
}

// Exists checks if a project exists by ID
func (r *projectRepositoryImpl) Exists(ctx context.Context, id uint) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&entities.Project{}).Where("id = ?", id).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check project existence: %w", err)
	}
	return count > 0, nil
}

// ExistsByUserID checks if a project exists by user ID and project ID
func (r *projectRepositoryImpl) ExistsByUserID(ctx context.Context, projectID, userID uint) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&entities.Project{}).
		Where("id = ? AND user_id = ?", projectID, userID).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check project existence by user: %w", err)
	}
	return count > 0, nil
}
