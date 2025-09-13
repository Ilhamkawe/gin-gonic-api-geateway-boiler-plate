# API Gateway Architecture

## Overview

This is a **true API Gateway** implementation using Gin-Gonic that acts as a single entry point for all client requests and routes them to appropriate microservices. The gateway provides cross-cutting concerns like authentication, rate limiting, logging, and service discovery.

## Architecture Diagram

```
┌─────────────────┐     ┌─────────────────────┐     ┌─────────────────┐
│                 │     │                     │     │                 │
│   Client Apps   │────▶│   API Gateway       │────▶│  Microservices  │
│                 │     │                     │     │                 │
└─────────────────┘     └─────────────────────┘     └─────────────────┘
                                │                           │
                                │                           ├─ User Service
                                │                           ├─ Project Service
                                │                           └─ Payment Service
                                │
                        ┌───────▼───────┐
                        │               │
                        │ Cross-cutting │
                        │   Concerns    │
                        │               │
                        └───────────────┘
                                │
                        ┌───────▼───────┐
                        │               │
                        │ - Auth & JWT  │
                        │ - Rate Limit  │
                        │ - Logging     │
                        │ - CORS        │
                        │ - Circuit B.  │
                        │ - Discovery   │
                        │               │
                        └───────────────┘
```

## Key Components

### 1. **Gateway Handlers**
- `GatewayUserHandler` - Proxies requests to User microservice
- `GatewayProjectHandler` - Proxies requests to Project microservice
- `HealthHandler` - Health checks for the gateway

### 2. **Service Discovery & Load Balancing**
- `ServiceRegistry` - Manages service instances
- `LoadBalancer` - Distributes requests across healthy instances
- `HealthChecker` - Monitors service health

### 3. **Circuit Breaker**
- `CircuitBreaker` - Prevents cascade failures
- Automatic failover and recovery
- Configurable thresholds and timeouts

### 4. **Enhanced HTTP Client**
- `EnhancedHTTPClient` - HTTP client with retry and circuit breaking
- Request/response transformation
- Automatic service discovery

### 5. **Middleware Stack**
- **Authentication**: JWT token validation
- **Rate Limiting**: Per-IP, per-user, per-endpoint
- **CORS**: Cross-origin resource sharing
- **Logging**: Structured logging with correlation IDs
- **Recovery**: Panic recovery with proper error handling

## Features

### ✅ **True API Gateway Pattern**
- Acts as a proxy to microservices
- No business logic in the gateway
- Service discovery and load balancing
- Circuit breaker for fault tolerance

### ✅ **Request/Response Transformation**
- Header injection (X-Gateway, X-Source)
- Request enrichment with gateway metadata
- Response standardization

### ✅ **Service Discovery**
- Dynamic service registration
- Health monitoring
- Automatic failover
- Load balancing algorithms

### ✅ **Fault Tolerance**
- Circuit breaker pattern
- Retry mechanism with exponential backoff
- Timeout handling
- Graceful degradation

### ✅ **Security**
- JWT authentication
- Rate limiting
- CORS policies
- Request validation

### ✅ **Observability**
- Structured logging
- Request tracing
- Performance metrics
- Health monitoring

## Configuration

### Service URLs
```env
USER_SERVICE_URL=http://localhost:8081
PROJECT_SERVICE_URL=http://localhost:8082
PAYMENT_SERVICE_URL=http://localhost:8083
```

### Circuit Breaker Settings
- **Max Failures**: 5
- **Reset Timeout**: 30 seconds
- **Request Timeout**: 10 seconds

### Rate Limiting
- **Global**: 100 requests/hour per IP
- **Authenticated**: 100 requests/minute per user
- **Admin**: 200 requests/minute
- **Endpoint**: 50 requests/minute per endpoint per IP

## API Endpoints

### Health Checks
```
GET /health    - Comprehensive health check
GET /ready     - Readiness probe
GET /live      - Liveness probe
```

### User Service Proxy
```
GET    /api/v1/users           - List users
GET    /api/v1/users/:id       - Get user
POST   /api/v1/users           - Create user
PUT    /api/v1/users/:id       - Update user (auth)
DELETE /api/v1/users/:id       - Delete user (auth)
```

### Project Service Proxy
```
GET    /api/v1/projects        - List projects
GET    /api/v1/projects/:id    - Get project
POST   /api/v1/projects        - Create project (auth)
PUT    /api/v1/projects/:id    - Update project (auth)
DELETE /api/v1/projects/:id    - Delete project (auth)
```

### Admin Routes
```
GET    /api/v1/admin/users     - Admin user management
GET    /api/v1/admin/projects  - Admin project management
```

## How It Works

### 1. **Request Flow**
```
Client → Gateway → Middleware → Handler → Service → Response
```

### 2. **Service Discovery**
```
1. Gateway registers known services
2. Health checker monitors services
3. Load balancer selects healthy instance
4. Circuit breaker protects against failures
```

### 3. **Circuit Breaker States**
- **Closed**: Normal operation
- **Open**: Failing fast (blocking requests)
- **Half-Open**: Testing if service recovered

### 4. **Request Transformation**
```javascript
// Original Request
{
  "name": "John Doe",
  "email": "john@example.com"
}

// Transformed Request (sent to microservice)
{
  "name": "John Doe",
  "email": "john@example.com",
  "source": "gateway",
  "gateway": "crowdfunding-gateway"
}
```

## Deployment

### Docker Compose
```yaml
# Gateway only (microservices deployed separately)
version: '3.8'
services:
  gateway:
    build: .
    ports:
      - "8080:8080"
    environment:
      - USER_SERVICE_URL=http://user-service:8081
      - PROJECT_SERVICE_URL=http://project-service:8082
      - PAYMENT_SERVICE_URL=http://payment-service:8083
```

### Kubernetes
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api-gateway
spec:
  replicas: 3
  selector:
    matchLabels:
      app: api-gateway
  template:
    spec:
      containers:
      - name: gateway
        image: crowdfunding-gateway:latest
        ports:
        - containerPort: 8080
        env:
        - name: USER_SERVICE_URL
          value: "http://user-service:8081"
```

## Monitoring

### Health Checks
- Gateway health endpoint monitors all services
- Individual service health checks
- Circuit breaker metrics

### Logging
```json
{
  "timestamp": "2024-01-01T12:00:00Z",
  "level": "info",
  "type": "request",
  "method": "POST",
  "path": "/api/v1/users",
  "status_code": 201,
  "duration": "150ms",
  "correlation_id": "req-123",
  "service": "user-service",
  "client_ip": "192.168.1.1"
}
```

### Metrics
- Request count and duration
- Error rates by service
- Circuit breaker state changes
- Service discovery events

## Best Practices

### 1. **Gateway Responsibilities**
✅ **Should Do:**
- Authentication & authorization
- Rate limiting
- Request routing
- Service discovery
- Circuit breaking
- Logging & monitoring
- CORS handling
- Request/response transformation

❌ **Should NOT Do:**
- Business logic
- Data transformation
- Database operations
- Complex validation
- Caching business data

### 2. **Error Handling**
- Fail fast with circuit breaker
- Graceful degradation
- Proper error propagation
- Retry with backoff

### 3. **Security**
- Validate all inputs
- Rate limit aggressively
- Use HTTPS only
- Validate JWT tokens
- Audit all requests

## Microservices Integration

### Expected Service Contract
Each microservice should implement:

```
GET /health                 - Health check endpoint
POST /api/v1/{resource}     - Create resource
GET /api/v1/{resource}      - List resources
GET /api/v1/{resource}/:id  - Get resource
PUT /api/v1/{resource}/:id  - Update resource
DELETE /api/v1/{resource}/:id - Delete resource
```

### Response Format
```json
{
  "success": true,
  "message": "Operation completed",
  "data": { ... },
  "meta": {
    "page": 1,
    "limit": 10,
    "total": 100
  }
}
```

## Testing

### Unit Tests
```bash
go test ./internal/infrastructure/services/...
go test ./internal/delivery/http/handlers/...
```

### Integration Tests
```bash
# Start test services
docker-compose -f docker-compose.test.yml up -d

# Run integration tests
go test -tags=integration ./tests/...
```

### Load Testing
```bash
# Using vegeta
echo "GET http://localhost:8080/api/v1/users" | \
  vegeta attack -duration=60s -rate=100 | \
  vegeta report
```

## Performance Considerations

### 1. **Connection Pooling**
- HTTP client connection reuse
- Configurable pool sizes
- Connection timeout settings

### 2. **Caching**
- Redis for rate limiting
- Service discovery cache
- Circuit breaker state cache

### 3. **Monitoring**
- Request duration tracking
- Memory usage monitoring
- Goroutine leak detection

## Troubleshooting

### Common Issues

1. **Service Discovery Failures**
   - Check service health endpoints
   - Verify service URLs in config
   - Monitor service registry logs

2. **Circuit Breaker Opens**
   - Check downstream service health
   - Review failure thresholds
   - Monitor error rates

3. **High Latency**
   - Check network connectivity
   - Review timeout settings
   - Monitor service response times

### Debugging

```bash
# Check gateway logs
docker logs crowdfunding-gateway

# Monitor circuit breaker state
curl http://localhost:8080/health

# Test service connectivity
curl http://localhost:8081/health  # User service
curl http://localhost:8082/health  # Project service
```

---

**This API Gateway provides a robust, scalable foundation for microservices architecture with proper separation of concerns and production-ready features.**
