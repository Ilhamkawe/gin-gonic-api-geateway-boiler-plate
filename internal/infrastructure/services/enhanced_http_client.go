package services

import (
	"bytes"
	"context"
	"crowdfunding-gateway/internal/config"
	"crowdfunding-gateway/internal/infrastructure/logger"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// EnhancedHTTPClient provides HTTP client functionality with circuit breaker and service discovery
type EnhancedHTTPClient struct {
	client       *http.Client
	logger       *logger.Logger
	config       *config.Config
	loadBalancer *LoadBalancer
	registry     *ServiceRegistry
}

// NewEnhancedHTTPClient creates a new enhanced HTTP client
func NewEnhancedHTTPClient(logger *logger.Logger, config *config.Config) *EnhancedHTTPClient {
	registry := NewServiceRegistry()
	loadBalancer := NewLoadBalancer(registry)

	// Register default service instances from config
	registry.Register(&ServiceInstance{
		ID:      "user-service-1",
		Name:    "user-service",
		Address: config.Services.UserServiceURL,
		Healthy: true,
	})

	registry.Register(&ServiceInstance{
		ID:      "project-service-1",
		Name:    "project-service",
		Address: config.Services.ProjectServiceURL,
		Healthy: true,
	})

	registry.Register(&ServiceInstance{
		ID:      "payment-service-1",
		Name:    "payment-service",
		Address: config.Services.PaymentServiceURL,
		Healthy: true,
	})

	client := &EnhancedHTTPClient{
		client: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
			},
		},
		logger:       logger,
		config:       config,
		loadBalancer: loadBalancer,
		registry:     registry,
	}

	// Start health checker
	healthChecker := NewHealthChecker(registry, &HTTPClient{
		client: client.client,
		logger: logger,
		config: config,
	})
	go healthChecker.Start(context.Background())

	return client
}

// DoWithServiceDiscovery executes an HTTP request with service discovery and circuit breaker
func (c *EnhancedHTTPClient) DoWithServiceDiscovery(ctx context.Context, serviceName string, req *Request) (*Response, error) {
	return c.executeWithRetry(ctx, serviceName, req, 3)
}

// executeWithRetry executes request with retry mechanism
func (c *EnhancedHTTPClient) executeWithRetry(ctx context.Context, serviceName string, req *Request, maxRetries int) (*Response, error) {
	var lastError error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff
			backoff := time.Duration(attempt) * time.Second
			c.logger.WithField("attempt", attempt).
				WithField("backoff", backoff.String()).
				Info("Retrying request after backoff")

			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff):
			}
		}

		// Get service URL with load balancing
		baseURL, err := c.loadBalancer.GetServiceURL(serviceName)
		if err != nil {
			lastError = fmt.Errorf("service discovery failed: %w", err)
			continue
		}

		// Update request URL with discovered service
		req.URL = baseURL + req.URL

		// Execute with circuit breaker
		var response *Response
		err = c.loadBalancer.ExecuteWithCircuitBreaker(serviceName, func() error {
			var execErr error
			response, execErr = c.executeRequest(ctx, req)
			return execErr
		})

		if err != nil {
			lastError = err
			c.logger.WithError(err).
				WithField("service", serviceName).
				WithField("attempt", attempt).
				Error("Request failed, will retry")
			continue
		}

		// Check if response indicates server error (5xx) - should retry
		if response.StatusCode >= 500 {
			lastError = fmt.Errorf("server error: status %d", response.StatusCode)
			continue
		}

		// Success or client error (4xx) - don't retry
		return response, nil
	}

	return nil, fmt.Errorf("request failed after %d attempts: %w", maxRetries, lastError)
}

// executeRequest executes the actual HTTP request
func (c *EnhancedHTTPClient) executeRequest(ctx context.Context, req *Request) (*Response, error) {
	start := time.Now()

	// Prepare request body
	var bodyReader io.Reader
	if req.Body != nil {
		bodyData, err := json.Marshal(req.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(bodyData)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, req.Method, req.URL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Set headers
	if req.Body != nil {
		httpReq.Header.Set("Content-Type", "application/json")
	}
	for key, value := range req.Headers {
		httpReq.Header.Set(key, value)
	}

	// Log outgoing request
	c.logger.WithField("method", req.Method).
		WithField("url", req.URL).
		Debug("Making enhanced external service request")

	// Execute request
	resp, err := c.client.Do(httpReq)
	if err != nil {
		duration := time.Since(start)
		c.logger.WithError(err).
			WithField("method", req.Method).
			WithField("url", req.URL).
			WithField("duration", duration.String()).
			Error("Enhanced external service request failed")
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	duration := time.Since(start)

	// Log response
	c.logger.WithField("method", req.Method).
		WithField("url", req.URL).
		WithField("status_code", resp.StatusCode).
		WithField("duration", duration.String()).
		Info("Enhanced external service request completed")

	return &Response{
		StatusCode: resp.StatusCode,
		Headers:    resp.Header,
		Body:       body,
	}, nil
}

// GetServiceRegistry returns the service registry for external configuration
func (c *EnhancedHTTPClient) GetServiceRegistry() *ServiceRegistry {
	return c.registry
}

// GetLoadBalancer returns the load balancer for monitoring
func (c *EnhancedHTTPClient) GetLoadBalancer() *LoadBalancer {
	return c.loadBalancer
}
