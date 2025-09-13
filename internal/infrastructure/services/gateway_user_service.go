package services

import (
	"context"
	"crowdfunding-gateway/internal/config"
	"crowdfunding-gateway/internal/domain/entities"
	"crowdfunding-gateway/internal/infrastructure/logger"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// GatewayUserService handles communication with the User microservice via enhanced client
type GatewayUserService struct {
	client *EnhancedHTTPClient
	logger *logger.Logger
	config *config.Config
}

// NewGatewayUserService creates a new GatewayUserService
func NewGatewayUserService(client *EnhancedHTTPClient, config *config.Config, logger *logger.Logger) *GatewayUserService {
	return &GatewayUserService{
		client: client,
		logger: logger,
		config: config,
	}
}

// CreateUser creates a new user via User microservice with service discovery
func (s *GatewayUserService) CreateUser(ctx context.Context, req *entities.UserCreateRequest, authToken string) (*entities.UserResponse, error) {
	headers := s.buildHeaders(authToken)

	// Transform request if needed
	transformedReq := s.transformUserCreateRequest(req)

	request := &Request{
		Method:  http.MethodPost,
		URL:     "/api/v1/users",
		Headers: headers,
		Body:    transformedReq,
	}

	resp, err := s.client.DoWithServiceDiscovery(ctx, "user-service", request)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	if resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("user service returned status %d: %s", resp.StatusCode, string(resp.Body))
	}

	return s.parseUserResponse(resp.Body)
}

// GetUser retrieves a user by ID from User microservice
func (s *GatewayUserService) GetUser(ctx context.Context, id uint, authToken string) (*entities.UserResponse, error) {
	headers := s.buildHeaders(authToken)

	request := &Request{
		Method:  http.MethodGet,
		URL:     fmt.Sprintf("/api/v1/users/%d", id),
		Headers: headers,
	}

	resp, err := s.client.DoWithServiceDiscovery(ctx, "user-service", request)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("user not found")
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("user service returned status %d: %s", resp.StatusCode, string(resp.Body))
	}

	return s.parseUserResponse(resp.Body)
}

// UpdateUser updates a user via User microservice
func (s *GatewayUserService) UpdateUser(ctx context.Context, id uint, req *entities.UserUpdateRequest, authToken string) (*entities.UserResponse, error) {
	headers := s.buildHeaders(authToken)

	// Transform request if needed
	transformedReq := s.transformUserUpdateRequest(req)

	request := &Request{
		Method:  http.MethodPut,
		URL:     fmt.Sprintf("/api/v1/users/%d", id),
		Headers: headers,
		Body:    transformedReq,
	}

	resp, err := s.client.DoWithServiceDiscovery(ctx, "user-service", request)
	if err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("user not found")
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("user service returned status %d: %s", resp.StatusCode, string(resp.Body))
	}

	return s.parseUserResponse(resp.Body)
}

// DeleteUser deletes a user via User microservice
func (s *GatewayUserService) DeleteUser(ctx context.Context, id uint, authToken string) error {
	headers := s.buildHeaders(authToken)

	request := &Request{
		Method:  http.MethodDelete,
		URL:     fmt.Sprintf("/api/v1/users/%d", id),
		Headers: headers,
	}

	resp, err := s.client.DoWithServiceDiscovery(ctx, "user-service", request)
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
func (s *GatewayUserService) ListUsers(ctx context.Context, pagination *entities.PaginationRequest, authToken string) ([]*entities.UserResponse, *entities.Meta, error) {
	headers := s.buildHeaders(authToken)

	// Build query parameters
	params := url.Values{}
	params.Add("page", fmt.Sprintf("%d", pagination.Page))
	params.Add("limit", fmt.Sprintf("%d", pagination.Limit))

	request := &Request{
		Method:  http.MethodGet,
		URL:     "/api/v1/users?" + params.Encode(),
		Headers: headers,
	}

	resp, err := s.client.DoWithServiceDiscovery(ctx, "user-service", request)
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

// Helper methods for request/response transformation

// buildHeaders creates headers for requests
func (s *GatewayUserService) buildHeaders(authToken string) map[string]string {
	headers := map[string]string{
		"Content-Type": "application/json",
		"X-Gateway":    "crowdfunding-gateway",
		"X-Source":     "api-gateway",
	}

	if authToken != "" {
		headers["Authorization"] = "Bearer " + authToken
	}

	return headers
}

// transformUserCreateRequest transforms user create request for the microservice
func (s *GatewayUserService) transformUserCreateRequest(req *entities.UserCreateRequest) interface{} {
	// Add any transformation logic here
	// For example, adding gateway-specific fields
	return map[string]interface{}{
		"email":   req.Email,
		"name":    req.Name,
		"role":    req.Role,
		"source":  "gateway",
		"gateway": "crowdfunding-gateway",
	}
}

// transformUserUpdateRequest transforms user update request for the microservice
func (s *GatewayUserService) transformUserUpdateRequest(req *entities.UserUpdateRequest) interface{} {
	// Add any transformation logic here
	transformed := map[string]interface{}{
		"source":  "gateway",
		"gateway": "crowdfunding-gateway",
	}

	if req.Name != "" {
		transformed["name"] = req.Name
	}
	if req.Role != "" {
		transformed["role"] = req.Role
	}
	if req.IsActive != nil {
		transformed["is_active"] = *req.IsActive
	}

	return transformed
}

// parseUserResponse parses the user response from microservice
func (s *GatewayUserService) parseUserResponse(body []byte) (*entities.UserResponse, error) {
	var apiResponse entities.APIResponse
	if err := json.Unmarshal(body, &apiResponse); err != nil {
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
