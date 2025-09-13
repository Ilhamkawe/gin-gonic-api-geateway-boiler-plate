package repositories

import (
	"context"
	"crowdfunding-gateway/internal/domain/entities"
)

// UserRepository defines the interface for user data operations
type UserRepository interface {
	// Create creates a new user
	Create(ctx context.Context, user *entities.User) error

	// GetByID retrieves a user by ID
	GetByID(ctx context.Context, id uint) (*entities.User, error)

	// GetByEmail retrieves a user by email
	GetByEmail(ctx context.Context, email string) (*entities.User, error)

	// Update updates an existing user
	Update(ctx context.Context, user *entities.User) error

	// Delete soft deletes a user
	Delete(ctx context.Context, id uint) error

	// List retrieves users with pagination
	List(ctx context.Context, pagination *entities.PaginationRequest) ([]*entities.User, int64, error)

	// Exists checks if a user exists by ID
	Exists(ctx context.Context, id uint) (bool, error)

	// ExistsByEmail checks if a user exists by email
	ExistsByEmail(ctx context.Context, email string) (bool, error)
}
