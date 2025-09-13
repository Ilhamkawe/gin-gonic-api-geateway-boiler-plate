package usecases

import (
	"context"
	"crowdfunding-gateway/internal/domain/entities"
	"crowdfunding-gateway/internal/domain/repositories"
	"fmt"
)

// UserUseCase defines the interface for user business logic
type UserUseCase interface {
	// CreateUser creates a new user
	CreateUser(ctx context.Context, req *entities.UserCreateRequest) (*entities.UserResponse, error)

	// GetUser retrieves a user by ID
	GetUser(ctx context.Context, id uint) (*entities.UserResponse, error)

	// GetUserByEmail retrieves a user by email
	GetUserByEmail(ctx context.Context, email string) (*entities.UserResponse, error)

	// UpdateUser updates an existing user
	UpdateUser(ctx context.Context, id uint, req *entities.UserUpdateRequest) (*entities.UserResponse, error)

	// DeleteUser deletes a user
	DeleteUser(ctx context.Context, id uint) error

	// ListUsers retrieves users with pagination
	ListUsers(ctx context.Context, pagination *entities.PaginationRequest) ([]*entities.UserResponse, *entities.Meta, error)

	// ValidateUser validates if user exists and is active
	ValidateUser(ctx context.Context, id uint) (*entities.UserResponse, error)
}

// userUseCase implements UserUseCase interface
type userUseCase struct {
	userRepo repositories.UserRepository
}

// NewUserUseCase creates a new instance of UserUseCase
func NewUserUseCase(userRepo repositories.UserRepository) UserUseCase {
	return &userUseCase{
		userRepo: userRepo,
	}
}

// CreateUser creates a new user
func (uc *userUseCase) CreateUser(ctx context.Context, req *entities.UserCreateRequest) (*entities.UserResponse, error) {
	// Check if user with email already exists
	exists, err := uc.userRepo.ExistsByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to check user existence: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("user with email %s already exists", req.Email)
	}

	// Create user entity
	user := &entities.User{
		Email:    req.Email,
		Name:     req.Name,
		Role:     entities.UserRoleUser, // Default role
		IsActive: true,
	}

	// Set role if provided
	if req.Role != "" {
		switch req.Role {
		case string(entities.UserRoleAdmin):
			user.Role = entities.UserRoleAdmin
		case string(entities.UserRoleUser):
			user.Role = entities.UserRoleUser
		default:
			return nil, fmt.Errorf("invalid role: %s", req.Role)
		}
	}

	// Save user
	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	response := user.ToResponse()
	return &response, nil
}

// GetUser retrieves a user by ID
func (uc *userUseCase) GetUser(ctx context.Context, id uint) (*entities.UserResponse, error) {
	user, err := uc.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("user not found")
	}

	response := user.ToResponse()
	return &response, nil
}

// GetUserByEmail retrieves a user by email
func (uc *userUseCase) GetUserByEmail(ctx context.Context, email string) (*entities.UserResponse, error) {
	user, err := uc.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("user not found")
	}

	response := user.ToResponse()
	return &response, nil
}

// UpdateUser updates an existing user
func (uc *userUseCase) UpdateUser(ctx context.Context, id uint, req *entities.UserUpdateRequest) (*entities.UserResponse, error) {
	// Get existing user
	user, err := uc.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("user not found")
	}

	// Update fields
	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Role != "" {
		switch req.Role {
		case string(entities.UserRoleAdmin):
			user.Role = entities.UserRoleAdmin
		case string(entities.UserRoleUser):
			user.Role = entities.UserRoleUser
		default:
			return nil, fmt.Errorf("invalid role: %s", req.Role)
		}
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}

	// Save updated user
	if err := uc.userRepo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	response := user.ToResponse()
	return &response, nil
}

// DeleteUser deletes a user
func (uc *userUseCase) DeleteUser(ctx context.Context, id uint) error {
	// Check if user exists
	exists, err := uc.userRepo.Exists(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to check user existence: %w", err)
	}
	if !exists {
		return fmt.Errorf("user not found")
	}

	// Delete user
	if err := uc.userRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}

// ListUsers retrieves users with pagination
func (uc *userUseCase) ListUsers(ctx context.Context, pagination *entities.PaginationRequest) ([]*entities.UserResponse, *entities.Meta, error) {
	users, total, err := uc.userRepo.List(ctx, pagination)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to list users: %w", err)
	}

	// Convert to response
	responses := make([]*entities.UserResponse, len(users))
	for i, user := range users {
		response := user.ToResponse()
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

// ValidateUser validates if user exists and is active
func (uc *userUseCase) ValidateUser(ctx context.Context, id uint) (*entities.UserResponse, error) {
	user, err := uc.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("user not found")
	}
	if !user.IsActive {
		return nil, fmt.Errorf("user is not active")
	}

	response := user.ToResponse()
	return &response, nil
}
