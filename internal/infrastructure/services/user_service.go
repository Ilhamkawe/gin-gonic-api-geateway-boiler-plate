package services

import (
	"context"
	"crowdfunding-gateway/internal/config"
	"crowdfunding-gateway/internal/domain/entities"
	"crowdfunding-gateway/internal/infrastructure/logger"
	"encoding/json"
	"fmt"
	"net/http"
)

// UserService handles communication with the User microservice
type UserService struct {
	client  *HTTPClient
	baseURL string
	logger  *logger.Logger
}

// NewUserService creates a new UserService
func NewUserService(client *HTTPClient, config *config.Config, logger *logger.Logger) *UserService {
	return &UserService{
		client:  client,
		baseURL: config.Services.UserServiceURL,
		logger:  logger,
	}
}

// CreateUser creates a new user via User microservice
func (s *UserService) CreateUser(ctx context.Context, req *entities.UserCreateRequest, authToken string) (*entities.UserResponse, error) {
	url := fmt.Sprintf("%s/api/v1/users", s.baseURL)

	headers := make(map[string]string)
	if authToken != "" {
		headers["Authorization"] = "Bearer " + authToken
	}

	resp, err := s.client.Post(ctx, url, req, headers)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	if resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("user service returned status %d: %s", resp.StatusCode, string(resp.Body))
	}

	var apiResponse entities.APIResponse
	if err := json.Unmarshal(resp.Body, &apiResponse); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if !apiResponse.Success {
		return nil, fmt.Errorf("user service error: %s", apiResponse.Message)
	}

	// Convert the data to UserResponse
	userData, err := json.Marshal(apiResponse.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal user data: %w", err)
	}

	var user entities.UserResponse
	if err := json.Unmarshal(userData, &user); err != nil {
		return nil, fmt.Errorf("failed to unmarshal user: %w", err)
	}

	return &user, nil
}

// GetUser retrieves a user by ID from User microservice
func (s *UserService) GetUser(ctx context.Context, id uint, authToken string) (*entities.UserResponse, error) {
	url := fmt.Sprintf("%s/api/v1/users/%d", s.baseURL, id)

	headers := make(map[string]string)
	if authToken != "" {
		headers["Authorization"] = "Bearer " + authToken
	}

	resp, err := s.client.Get(ctx, url, headers)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("user not found")
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("user service returned status %d: %s", resp.StatusCode, string(resp.Body))
	}

	var apiResponse entities.APIResponse
	if err := json.Unmarshal(resp.Body, &apiResponse); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if !apiResponse.Success {
		return nil, fmt.Errorf("user service error: %s", apiResponse.Message)
	}

	// Convert the data to UserResponse
	userData, err := json.Marshal(apiResponse.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal user data: %w", err)
	}

	var user entities.UserResponse
	if err := json.Unmarshal(userData, &user); err != nil {
		return nil, fmt.Errorf("failed to unmarshal user: %w", err)
	}

	return &user, nil
}

// UpdateUser updates a user via User microservice
func (s *UserService) UpdateUser(ctx context.Context, id uint, req *entities.UserUpdateRequest, authToken string) (*entities.UserResponse, error) {
	url := fmt.Sprintf("%s/api/v1/users/%d", s.baseURL, id)

	headers := make(map[string]string)
	if authToken != "" {
		headers["Authorization"] = "Bearer " + authToken
	}

	resp, err := s.client.Put(ctx, url, req, headers)
	if err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("user not found")
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("user service returned status %d: %s", resp.StatusCode, string(resp.Body))
	}

	var apiResponse entities.APIResponse
	if err := json.Unmarshal(resp.Body, &apiResponse); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if !apiResponse.Success {
		return nil, fmt.Errorf("user service error: %s", apiResponse.Message)
	}

	// Convert the data to UserResponse
	userData, err := json.Marshal(apiResponse.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal user data: %w", err)
	}

	var user entities.UserResponse
	if err := json.Unmarshal(userData, &user); err != nil {
		return nil, fmt.Errorf("failed to unmarshal user: %w", err)
	}

	return &user, nil
}

// DeleteUser deletes a user via User microservice
func (s *UserService) DeleteUser(ctx context.Context, id uint, authToken string) error {
	url := fmt.Sprintf("%s/api/v1/users/%d", s.baseURL, id)

	headers := make(map[string]string)
	if authToken != "" {
		headers["Authorization"] = "Bearer " + authToken
	}

	resp, err := s.client.Delete(ctx, url, headers)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("user not found")
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("user service returned status %d: %s", resp.StatusCode, string(resp.Body))
	}

	return nil
}

// ListUsers retrieves users with pagination from User microservice
func (s *UserService) ListUsers(ctx context.Context, pagination *entities.PaginationRequest, authToken string) ([]*entities.UserResponse, *entities.Meta, error) {
	url := fmt.Sprintf("%s/api/v1/users?page=%d&limit=%d", s.baseURL, pagination.Page, pagination.Limit)

	headers := make(map[string]string)
	if authToken != "" {
		headers["Authorization"] = "Bearer " + authToken
	}

	resp, err := s.client.Get(ctx, url, headers)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to list users: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("user service returned status %d: %s", resp.StatusCode, string(resp.Body))
	}

	var apiResponse entities.APIResponse
	if err := json.Unmarshal(resp.Body, &apiResponse); err != nil {
		return nil, nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if !apiResponse.Success {
		return nil, nil, fmt.Errorf("user service error: %s", apiResponse.Message)
	}

	// Convert the data to UserResponse slice
	usersData, err := json.Marshal(apiResponse.Data)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to marshal users data: %w", err)
	}

	var users []*entities.UserResponse
	if err := json.Unmarshal(usersData, &users); err != nil {
		return nil, nil, fmt.Errorf("failed to unmarshal users: %w", err)
	}

	return users, apiResponse.Meta, nil
}
