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

// ProjectService handles communication with the Project microservice
type ProjectService struct {
	client  *HTTPClient
	baseURL string
	logger  *logger.Logger
}

// NewProjectService creates a new ProjectService
func NewProjectService(client *HTTPClient, config *config.Config, logger *logger.Logger) *ProjectService {
	return &ProjectService{
		client:  client,
		baseURL: config.Services.ProjectServiceURL,
		logger:  logger,
	}
}

// CreateProject creates a new project via Project microservice
func (s *ProjectService) CreateProject(ctx context.Context, req *entities.ProjectCreateRequest, authToken string) (*entities.ProjectResponse, error) {
	url := fmt.Sprintf("%s/api/v1/projects", s.baseURL)

	headers := make(map[string]string)
	if authToken != "" {
		headers["Authorization"] = "Bearer " + authToken
	}

	resp, err := s.client.Post(ctx, url, req, headers)
	if err != nil {
		return nil, fmt.Errorf("failed to create project: %w", err)
	}

	if resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("project service returned status %d: %s", resp.StatusCode, string(resp.Body))
	}

	var apiResponse entities.APIResponse
	if err := json.Unmarshal(resp.Body, &apiResponse); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if !apiResponse.Success {
		return nil, fmt.Errorf("project service error: %s", apiResponse.Message)
	}

	// Convert the data to ProjectResponse
	projectData, err := json.Marshal(apiResponse.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal project data: %w", err)
	}

	var project entities.ProjectResponse
	if err := json.Unmarshal(projectData, &project); err != nil {
		return nil, fmt.Errorf("failed to unmarshal project: %w", err)
	}

	return &project, nil
}

// GetProject retrieves a project by ID from Project microservice
func (s *ProjectService) GetProject(ctx context.Context, id uint, withUser bool, authToken string) (*entities.ProjectResponse, error) {
	url := fmt.Sprintf("%s/api/v1/projects/%d", s.baseURL, id)
	if withUser {
		url += "?with_user=true"
	}

	headers := make(map[string]string)
	if authToken != "" {
		headers["Authorization"] = "Bearer " + authToken
	}

	resp, err := s.client.Get(ctx, url, headers)
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("project not found")
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("project service returned status %d: %s", resp.StatusCode, string(resp.Body))
	}

	var apiResponse entities.APIResponse
	if err := json.Unmarshal(resp.Body, &apiResponse); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if !apiResponse.Success {
		return nil, fmt.Errorf("project service error: %s", apiResponse.Message)
	}

	// Convert the data to ProjectResponse
	projectData, err := json.Marshal(apiResponse.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal project data: %w", err)
	}

	var project entities.ProjectResponse
	if err := json.Unmarshal(projectData, &project); err != nil {
		return nil, fmt.Errorf("failed to unmarshal project: %w", err)
	}

	return &project, nil
}

// UpdateProject updates a project via Project microservice
func (s *ProjectService) UpdateProject(ctx context.Context, id uint, req *entities.ProjectUpdateRequest, authToken string) (*entities.ProjectResponse, error) {
	url := fmt.Sprintf("%s/api/v1/projects/%d", s.baseURL, id)

	headers := make(map[string]string)
	if authToken != "" {
		headers["Authorization"] = "Bearer " + authToken
	}

	resp, err := s.client.Put(ctx, url, req, headers)
	if err != nil {
		return nil, fmt.Errorf("failed to update project: %w", err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("project not found")
	}

	if resp.StatusCode == http.StatusForbidden {
		return nil, fmt.Errorf("unauthorized: user does not own this project")
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("project service returned status %d: %s", resp.StatusCode, string(resp.Body))
	}

	var apiResponse entities.APIResponse
	if err := json.Unmarshal(resp.Body, &apiResponse); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if !apiResponse.Success {
		return nil, fmt.Errorf("project service error: %s", apiResponse.Message)
	}

	// Convert the data to ProjectResponse
	projectData, err := json.Marshal(apiResponse.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal project data: %w", err)
	}

	var project entities.ProjectResponse
	if err := json.Unmarshal(projectData, &project); err != nil {
		return nil, fmt.Errorf("failed to unmarshal project: %w", err)
	}

	return &project, nil
}

// DeleteProject deletes a project via Project microservice
func (s *ProjectService) DeleteProject(ctx context.Context, id uint, authToken string) error {
	url := fmt.Sprintf("%s/api/v1/projects/%d", s.baseURL, id)

	headers := make(map[string]string)
	if authToken != "" {
		headers["Authorization"] = "Bearer " + authToken
	}

	resp, err := s.client.Delete(ctx, url, headers)
	if err != nil {
		return fmt.Errorf("failed to delete project: %w", err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("project not found")
	}

	if resp.StatusCode == http.StatusForbidden {
		return fmt.Errorf("unauthorized: user does not own this project")
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("project service returned status %d: %s", resp.StatusCode, string(resp.Body))
	}

	return nil
}

// ListProjects retrieves projects with pagination from Project microservice
func (s *ProjectService) ListProjects(ctx context.Context, pagination *entities.PaginationRequest, status string, userID uint, authToken string) ([]*entities.ProjectResponse, *entities.Meta, error) {
	url := fmt.Sprintf("%s/api/v1/projects?page=%d&limit=%d", s.baseURL, pagination.Page, pagination.Limit)

	if status != "" {
		url += fmt.Sprintf("&status=%s", status)
	}
	if userID > 0 {
		url += fmt.Sprintf("&user_id=%d", userID)
	}

	headers := make(map[string]string)
	if authToken != "" {
		headers["Authorization"] = "Bearer " + authToken
	}

	resp, err := s.client.Get(ctx, url, headers)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to list projects: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("project service returned status %d: %s", resp.StatusCode, string(resp.Body))
	}

	var apiResponse entities.APIResponse
	if err := json.Unmarshal(resp.Body, &apiResponse); err != nil {
		return nil, nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if !apiResponse.Success {
		return nil, nil, fmt.Errorf("project service error: %s", apiResponse.Message)
	}

	// Convert the data to ProjectResponse slice
	projectsData, err := json.Marshal(apiResponse.Data)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to marshal projects data: %w", err)
	}

	var projects []*entities.ProjectResponse
	if err := json.Unmarshal(projectsData, &projects); err != nil {
		return nil, nil, fmt.Errorf("failed to unmarshal projects: %w", err)
	}

	return projects, apiResponse.Meta, nil
}
