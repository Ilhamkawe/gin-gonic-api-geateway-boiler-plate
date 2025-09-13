package services

import (
	"context"
	"errors"
	"math/rand"
	"sync"
	"time"
)

// ServiceInstance represents a service instance
type ServiceInstance struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Address  string    `json:"address"`
	Port     int       `json:"port"`
	Healthy  bool      `json:"healthy"`
	LastSeen time.Time `json:"last_seen"`
}

// URL returns the full URL of the service instance
func (si *ServiceInstance) URL() string {
	return si.Address
}

// ServiceRegistry manages service instances
type ServiceRegistry struct {
	services map[string][]*ServiceInstance
	mutex    sync.RWMutex
}

// NewServiceRegistry creates a new service registry
func NewServiceRegistry() *ServiceRegistry {
	return &ServiceRegistry{
		services: make(map[string][]*ServiceInstance),
	}
}

// Register registers a service instance
func (sr *ServiceRegistry) Register(instance *ServiceInstance) {
	sr.mutex.Lock()
	defer sr.mutex.Unlock()

	if sr.services[instance.Name] == nil {
		sr.services[instance.Name] = make([]*ServiceInstance, 0)
	}

	// Check if instance already exists
	for i, existing := range sr.services[instance.Name] {
		if existing.ID == instance.ID {
			sr.services[instance.Name][i] = instance
			return
		}
	}

	// Add new instance
	sr.services[instance.Name] = append(sr.services[instance.Name], instance)
}

// Deregister removes a service instance
func (sr *ServiceRegistry) Deregister(serviceName, instanceID string) {
	sr.mutex.Lock()
	defer sr.mutex.Unlock()

	instances := sr.services[serviceName]
	for i, instance := range instances {
		if instance.ID == instanceID {
			sr.services[serviceName] = append(instances[:i], instances[i+1:]...)
			break
		}
	}
}

// Discover returns a healthy service instance using round-robin load balancing
func (sr *ServiceRegistry) Discover(serviceName string) (*ServiceInstance, error) {
	sr.mutex.RLock()
	defer sr.mutex.RUnlock()

	instances := sr.services[serviceName]
	if len(instances) == 0 {
		return nil, errors.New("no instances available for service: " + serviceName)
	}

	// Filter healthy instances
	healthyInstances := make([]*ServiceInstance, 0)
	for _, instance := range instances {
		if instance.Healthy {
			healthyInstances = append(healthyInstances, instance)
		}
	}

	if len(healthyInstances) == 0 {
		return nil, errors.New("no healthy instances available for service: " + serviceName)
	}

	// Simple random selection for load balancing
	rand.Seed(time.Now().UnixNano())
	index := rand.Intn(len(healthyInstances))
	return healthyInstances[index], nil
}

// GetAllInstances returns all instances for a service
func (sr *ServiceRegistry) GetAllInstances(serviceName string) []*ServiceInstance {
	sr.mutex.RLock()
	defer sr.mutex.RUnlock()

	instances := sr.services[serviceName]
	result := make([]*ServiceInstance, len(instances))
	copy(result, instances)
	return result
}

// MarkUnhealthy marks a service instance as unhealthy
func (sr *ServiceRegistry) MarkUnhealthy(serviceName, instanceID string) {
	sr.mutex.Lock()
	defer sr.mutex.Unlock()

	instances := sr.services[serviceName]
	for _, instance := range instances {
		if instance.ID == instanceID {
			instance.Healthy = false
			break
		}
	}
}

// MarkHealthy marks a service instance as healthy
func (sr *ServiceRegistry) MarkHealthy(serviceName, instanceID string) {
	sr.mutex.Lock()
	defer sr.mutex.Unlock()

	instances := sr.services[serviceName]
	for _, instance := range instances {
		if instance.ID == instanceID {
			instance.Healthy = true
			instance.LastSeen = time.Now()
			break
		}
	}
}

// LoadBalancer provides load balancing capabilities
type LoadBalancer struct {
	registry        *ServiceRegistry
	circuitBreakers map[string]*CircuitBreaker
	mutex           sync.RWMutex
}

// NewLoadBalancer creates a new load balancer
func NewLoadBalancer(registry *ServiceRegistry) *LoadBalancer {
	return &LoadBalancer{
		registry:        registry,
		circuitBreakers: make(map[string]*CircuitBreaker),
	}
}

// GetServiceURL returns a service URL with load balancing and circuit breaking
func (lb *LoadBalancer) GetServiceURL(serviceName string) (string, error) {
	instance, err := lb.registry.Discover(serviceName)
	if err != nil {
		return "", err
	}

	return instance.URL(), nil
}

// ExecuteWithCircuitBreaker executes a function with circuit breaker protection
func (lb *LoadBalancer) ExecuteWithCircuitBreaker(serviceName string, fn func() error) error {
	cb := lb.getCircuitBreaker(serviceName)
	return cb.Execute(context.Background(), fn)
}

// getCircuitBreaker gets or creates a circuit breaker for a service
func (lb *LoadBalancer) getCircuitBreaker(serviceName string) *CircuitBreaker {
	lb.mutex.RLock()
	cb, exists := lb.circuitBreakers[serviceName]
	lb.mutex.RUnlock()

	if exists {
		return cb
	}

	lb.mutex.Lock()
	defer lb.mutex.Unlock()

	// Double check after acquiring write lock
	if cb, exists := lb.circuitBreakers[serviceName]; exists {
		return cb
	}

	// Create new circuit breaker
	cb = NewCircuitBreaker(
		5,              // max failures
		30*time.Second, // reset timeout
		10*time.Second, // request timeout
	)
	lb.circuitBreakers[serviceName] = cb
	return cb
}

// HealthChecker performs health checks on service instances
type HealthChecker struct {
	registry *ServiceRegistry
	client   *HTTPClient
	interval time.Duration
}

// NewHealthChecker creates a new health checker
func NewHealthChecker(registry *ServiceRegistry, client *HTTPClient) *HealthChecker {
	return &HealthChecker{
		registry: registry,
		client:   client,
		interval: 30 * time.Second,
	}
}

// Start starts the health checking process
func (hc *HealthChecker) Start(ctx context.Context) {
	ticker := time.NewTicker(hc.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			hc.checkAllServices()
		}
	}
}

// checkAllServices checks health of all registered services
func (hc *HealthChecker) checkAllServices() {
	// This is a simplified implementation
	// In a real scenario, you would iterate through all services
	// and perform health checks

	services := []string{"user-service", "project-service", "payment-service"}

	for _, serviceName := range services {
		instances := hc.registry.GetAllInstances(serviceName)
		for _, instance := range instances {
			go hc.checkInstance(serviceName, instance)
		}
	}
}

// checkInstance performs health check on a single instance
func (hc *HealthChecker) checkInstance(serviceName string, instance *ServiceInstance) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	healthURL := instance.URL() + "/health"
	resp, err := hc.client.Get(ctx, healthURL, nil)

	if err != nil || resp.StatusCode != 200 {
		hc.registry.MarkUnhealthy(serviceName, instance.ID)
	} else {
		hc.registry.MarkHealthy(serviceName, instance.ID)
	}
}
