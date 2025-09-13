# Crowdfunding Gateway API

A clean architecture API Gateway built with Gin-Gonic for a crowdfunding platform. This project implements best practices including dependency injection, middleware, rate limiting, authentication, and comprehensive logging.

## 🚀 Features

- **Clean Architecture**: Separation of concerns with clear layer boundaries
- **RESTful API**: Well-designed REST endpoints with proper HTTP status codes
- **Authentication & Authorization**: JWT-based authentication with role-based access control
- **Rate Limiting**: Configurable rate limiting with Redis backend
- **Comprehensive Logging**: Structured logging with correlation IDs
- **Database Integration**: PostgreSQL with GORM ORM
- **Caching**: Redis for caching and rate limiting
- **API Documentation**: Swagger/OpenAPI documentation
- **Docker Support**: Multi-stage Docker builds and docker-compose setup
- **Health Checks**: Kubernetes-ready health check endpoints
- **Graceful Shutdown**: Proper cleanup of resources
- **CORS Support**: Configurable CORS policies
- **Middleware Stack**: Recovery, logging, rate limiting, and authentication middleware

## 🏗️ Architecture

```
├── cmd/
│   └── server/          # Application entry point
├── internal/
│   ├── app/             # Application setup and dependency injection
│   ├── config/          # Configuration management
│   ├── domain/          # Domain layer (entities, repositories, use cases)
│   ├── infrastructure/  # Infrastructure layer (database, redis, logger)
│   └── delivery/        # Delivery layer (HTTP handlers, middleware, routes)
├── docs/                # API documentation
├── scripts/             # Utility scripts
└── docker-compose.yml   # Docker composition
```

### Layer Responsibilities

- **Domain Layer**: Core business logic, entities, and interfaces
- **Infrastructure Layer**: External dependencies (database, cache, logging)
- **Delivery Layer**: HTTP transport, middleware, and route handling
- **Application Layer**: Dependency injection and application setup

## 🛠️ Tech Stack

- **Framework**: Gin-Gonic
- **Database**: PostgreSQL with GORM
- **Cache**: Redis
- **Authentication**: JWT
- **Documentation**: Swagger/OpenAPI
- **Logging**: Logrus
- **Dependency Injection**: Uber FX
- **Containerization**: Docker & Docker Compose

## 📋 Prerequisites

- Go 1.21 or higher
- Docker and Docker Compose
- PostgreSQL 15+ (if running locally)
- Redis 7+ (if running locally)

## 🚀 Quick Start

### Using Docker (Recommended)

1. **Clone the repository**:
   ```bash
   git clone <repository-url>
   cd crowdfunding-gateway
   ```

2. **Start the application**:
   ```bash
   make docker-run
   ```

3. **Access the services**:
   - API: http://localhost:8080
   - Swagger Documentation: http://localhost:8080/swagger/index.html
   - pgAdmin: http://localhost:5050 (admin@example.com/admin)
   - Redis Commander: http://localhost:8081

### Local Development

1. **Install dependencies**:
   ```bash
   make deps
   ```

2. **Set up environment**:
   ```bash
   cp env.example .env
   # Edit .env with your configuration
   ```

3. **Run the application**:
   ```bash
   make run
   ```

### Development with Live Reload

```bash
make dev
```

## 📚 API Documentation

### Health Check Endpoints

- `GET /health` - Comprehensive health check
- `GET /ready` - Readiness probe
- `GET /live` - Liveness probe

### API Endpoints

#### Users
- `GET /api/v1/users` - List users (public)
- `GET /api/v1/users/:id` - Get user by ID (public)
- `POST /api/v1/users` - Create user (public)
- `PUT /api/v1/users/:id` - Update user (authenticated)
- `DELETE /api/v1/users/:id` - Delete user (authenticated)

#### Projects
- `GET /api/v1/projects` - List projects (public)
- `GET /api/v1/projects/:id` - Get project by ID (public)
- `POST /api/v1/projects` - Create project (authenticated)
- `PUT /api/v1/projects/:id` - Update project (authenticated, owner only)
- `DELETE /api/v1/projects/:id` - Delete project (authenticated, owner only)

#### Admin Routes
- `GET /api/v1/admin/users` - Admin user management
- `GET /api/v1/admin/projects` - Admin project management

### Authentication

The API uses JWT Bearer tokens for authentication:

```bash
Authorization: Bearer <jwt-token>
```

### Rate Limiting

- Global: 100 requests per hour per IP
- Authenticated users: 100 requests per minute
- Admins: 200 requests per minute
- Endpoint-specific: 50 requests per minute per endpoint per IP

## 🔧 Configuration

Configuration is managed through environment variables. Copy `env.example` to `.env` and modify as needed:

```env
# Server Configuration
PORT=8080
APP_ENV=development
APP_NAME=crowdfunding-gateway

# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=crowdfunding_gateway

# JWT Configuration
JWT_SECRET=your-super-secret-jwt-key
JWT_EXPIRY=24h

# Rate Limiting
RATE_LIMIT_REQUESTS=100
RATE_LIMIT_WINDOW=1h
```

## 🧪 Testing

Run tests:
```bash
make test
```

Run with coverage:
```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## 🔍 Linting and Code Quality

```bash
# Run linter
make lint

# Format code
make fmt

# Run all checks
make check
```

## 📦 Building

### Local Build
```bash
make build
```

### Docker Build
```bash
make docker-build
```

### Production Build
```bash
make prod
```

## 🔒 Security Features

- **JWT Authentication**: Secure token-based authentication
- **Rate Limiting**: Protection against abuse and DDoS
- **CORS**: Configurable cross-origin resource sharing
- **Input Validation**: Request validation with proper error handling
- **Secure Headers**: Security-related HTTP headers
- **Graceful Error Handling**: No sensitive information leakage

## 📊 Monitoring and Observability

- **Structured Logging**: JSON-formatted logs with correlation IDs
- **Health Checks**: Kubernetes-ready health endpoints
- **Request Tracing**: Correlation ID tracking across requests
- **Performance Logging**: Request duration and database query logging
- **Error Tracking**: Comprehensive error logging with stack traces

## 🚀 Deployment

### Docker Deployment

1. **Build and push image**:
   ```bash
   docker build -t your-registry/crowdfunding-gateway:latest .
   docker push your-registry/crowdfunding-gateway:latest
   ```

2. **Deploy with docker-compose**:
   ```bash
   docker-compose up -d
   ```

### Kubernetes Deployment

Example Kubernetes manifests are provided in the `k8s/` directory (to be created).

## 🤝 Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Development Guidelines

- Follow Go best practices and conventions
- Write comprehensive tests for new features
- Update documentation for API changes
- Ensure all checks pass (`make check`)
- Use conventional commit messages

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🔧 Makefile Commands

```bash
make help           # Show all available commands
make build          # Build the application
make run            # Run the application
make test           # Run tests
make dev            # Run with live reload
make docker-run     # Run with Docker Compose
make docker-stop    # Stop Docker containers
make clean          # Clean build artifacts
make lint           # Run linter
make swagger        # Generate API documentation
```

## 🐛 Troubleshooting

### Common Issues

1. **Database connection failed**:
   - Ensure PostgreSQL is running
   - Check database credentials in `.env`
   - Verify database exists

2. **Redis connection failed**:
   - Ensure Redis is running
   - Check Redis configuration in `.env`

3. **Port already in use**:
   - Change the PORT in `.env`
   - Kill the process using the port: `lsof -ti:8080 | xargs kill`

4. **Docker issues**:
   - Clean up containers: `make docker-clean`
   - Rebuild images: `make docker-build`

### Logs

View application logs:
```bash
# Docker logs
make docker-logs

# Local development
tail -f logs/app.log
```

## 📚 Additional Resources

- [Gin-Gonic Documentation](https://gin-gonic.com/docs/)
- [GORM Documentation](https://gorm.io/docs/)
- [Go Best Practices](https://golang.org/doc/effective_go.html)
- [Clean Architecture](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)

## 📞 Support

For support, please open an issue in the GitHub repository or contact the development team.

---

**Built with ❤️ using Go and Clean Architecture principles**
