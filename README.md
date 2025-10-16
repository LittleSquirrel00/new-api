# New API

A modern, scalable API gateway for AI services built with Go, featuring dependency injection, comprehensive monitoring, and flexible deployment options.

## Features

- 🏗️ **Modern Architecture**: Clean architecture with dependency injection using Google Wire
- 📊 **Comprehensive Monitoring**: Built-in Prometheus metrics and Grafana dashboards
- 🔄 **Task Queue**: Asynchronous task processing with Asynq
- 🗄️ **Multiple Databases**: Support for MySQL, PostgreSQL, and SQLite
- 🚀 **Flexible Deployment**: Core mode for minimal deployment, Full mode for production
- 📝 **Structured Logging**: Zap logger with Lumberjack rotation
- 🔧 **Configuration Management**: Viper-based configuration with environment variable support
- 🛡️ **Security**: JWT authentication, rate limiting, and input validation
- 📚 **API Documentation**: Auto-generated Swagger documentation
- 🐳 **Container Ready**: Docker and Docker Compose support

## Architecture

```
┌─────────────────────────────────────────┐
│                API Layer                │  ← RESTful API接口
├─────────────────────────────────────────┤
│             Controller Layer            │  ← 控制器层
├─────────────────────────────────────────┤
│              Service Layer              │  ← 业务逻辑层
├─────────────────────────────────────────┤
│            Repository Layer             │  ← 数据访问层
├─────────────────────────────────────────┤
│            Infrastructure               │  ← 基础设施层
└─────────────────────────────────────────┘
```

## Quick Start

### Prerequisites

- Go 1.21+
- Docker and Docker Compose (optional)
- Make (optional)

### Installation

1. **Clone the repository**
   ```bash
   git clone https://github.com/QuantumNous/new-api.git
   cd new-api
   ```

2. **Install dependencies**
   ```bash
   make deps
   ```

3. **Generate dependency injection code**
   ```bash
   make wire
   ```

4. **Build the application**
   ```bash
   make build
   ```

5. **Run the application**
   ```bash
   make run
   ```

### Using Docker

1. **Full deployment with all services**
   ```bash
   docker-compose up -d
   ```

2. **Core deployment (minimal)**
   ```bash
   docker-compose up new-api-core -d
   ```

## Configuration

The application supports multiple configuration methods:

### 1. Configuration File

Create a `config.yaml` file in the project root or use the provided examples:

```yaml
server:
  port: 3000
  mode: release

database:
  type: sqlite
  dsn: "local"

redis:
  enabled: false

deployment:
  mode: full  # or "core" for minimal deployment
```

### 2. Environment Variables

All configuration options can be set via environment variables with the `NEW_API_` prefix:

```bash
export NEW_API_SERVER_PORT=3000
export NEW_API_DATABASE_TYPE=mysql
export NEW_API_DATABASE_DSN="user:pass@tcp(localhost:3306)/db"
export NEW_API_REDIS_ENABLED=true
export NEW_API_DEPLOYMENT_MODE=full
```

### 3. Command Line Flags

```bash
# Run in core mode
./new-api -core

# Show version
./new-api -version

# Show help
./new-api -help
```

## Deployment Modes

### Core Mode (精简部署)

Minimal deployment with core business functions only:

- ✅ User management
- ✅ Channel management
- ✅ Token management
- ✅ Basic authentication
- ❌ Task queue
- ❌ Service discovery
- ❌ Advanced monitoring
- ❌ Metrics collection

**Use case**: Resource-constrained environments, development, testing

### Full Mode (全量部署)

Complete deployment with all features:

- ✅ All core features
- ✅ Task queue (Asynq)
- ✅ Service discovery (Etcd)
- ✅ Comprehensive monitoring (Prometheus)
- ✅ Metrics collection
- ✅ Advanced logging
- ✅ Health checks

**Use case**: Production environments, high-availability setups

## API Documentation

Once the application is running, you can access:

- **API Documentation**: http://localhost:3000/swagger/index.html
- **Health Check**: http://localhost:3000/health
- **Readiness Check**: http://localhost:3000/ready
- **Metrics**: http://localhost:3000/metrics (Full mode only)

## Development

### Project Structure

```
internal/
├── app/                 # Application layer
├── config/              # Configuration management
├── controller/          # HTTP controllers
├── service/             # Business logic
├── repository/          # Data access layer
├── infrastructure/      # Infrastructure components
│   ├── database/        # Database connections
│   ├── cache/           # Redis cache
│   ├── queue/           # Task queue
│   ├── metrics/         # Prometheus metrics
│   └── logger/          # Logging
├── middleware/          # HTTP middleware
├── interceptor/         # Service interceptors
├── dto/                 # Data transfer objects
└── wire/                # Dependency injection
```

### Available Make Commands

```bash
make help              # Show all available commands
make build             # Build the application
make build-core        # Build in core mode
make build-full        # Build in full mode
make test              # Run tests
make test-coverage     # Run tests with coverage
make fmt               # Format code
make vet               # Run go vet
make lint              # Run linter
make wire              # Generate wire code
make swagger           # Generate API documentation
make docker            # Build Docker image
make docker-core       # Build Docker image for core mode
make run               # Run the application
make run-core          # Run in core mode
make dev               # Run in development mode
make clean             # Clean build artifacts
```

### Adding New Features

1. **Create the service interface** in `internal/service/`
2. **Implement the service** in `internal/service/`
3. **Create the repository interface** in `internal/repository/`
4. **Implement the repository** in `internal/repository/`
5. **Add the controller** in `internal/controller/`
6. **Update wire configuration** in `internal/wire/wire.go`
7. **Add routes** in `internal/app/application.go`

## Monitoring

### Metrics

The application exposes Prometheus metrics at `/metrics`:

- HTTP request metrics
- Business metrics
- System metrics
- Custom metrics

### Logging

Structured logging with Zap:

- JSON format for production
- Console format for development
- Log rotation with Lumberjack
- Request tracing with correlation IDs

### Health Checks

- `/health` - Basic health check
- `/ready` - Readiness check (includes dependency checks)

## Security

- JWT-based authentication
- Rate limiting
- Input validation
- CORS support
- Request ID tracking
- Secure headers

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Run the test suite
6. Submit a pull request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Support

- 📧 Email: support@example.com
- 🐛 Issues: [GitHub Issues](https://github.com/QuantumNous/new-api/issues)
- 📖 Documentation: [Wiki](https://github.com/QuantumNous/new-api/wiki)

## Changelog

### v1.0.0
- Initial release
- Core and Full deployment modes
- Comprehensive monitoring
- Task queue support
- Multiple database support
- Docker support
