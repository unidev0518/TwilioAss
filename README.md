# User Activity Tracking Service

A Go-based microservice that tracks user actions, counts their occurrences, and determines user status (active/inactive) based on activity counts. Uses Redis as the backend with TTL-based expiration.

## 🚀 Features

- **HTTP REST API** with three main endpoints
- **Redis Integration** using INCR and EXPIRE commands
- **Time-based Activity Tracking** with configurable TTL
- **User Status Determination** based on action thresholds
- **Comprehensive Testing** with miniredis for unit tests
- **Containerized Deployment** with Docker and Kubernetes support

## 📋 API Endpoints

### 1. POST /action
Record a user action and increment the counter in Redis.

**Request Body:**
```json
{
  "userID": "user123",
  "actionType": "login",
  "timestamp": 1640995200
}
```

**Response:**
```json
{
  "message": "Action recorded successfully",
  "count": 5
}
```

### 2. GET /action/count
Retrieve the count of a specific action type for a user.

**Query Parameters:**
- `userID` (required): The user identifier
- `actionType` (required): The type of action to count

**Response:**
```json
{
  "userID": "user123",
  "actionType": "login",
  "count": 5
}
```

### 3. GET /user/status
Return the status ("active" or "inactive") for a user based on total action counts.

**Query Parameters:**
- `userID` (required): The user identifier

**Response:**
```json
{
  "userID": "user123",
  "status": "active"
}
```

### 4. GET /health
Health check endpoint for the service.

**Response:**
```json
{
  "status": "healthy"
}
```

## 🛠️ Configuration

The service can be configured using environment variables:

- `REDIS_ADDR`: Redis server address (default: `localhost:6379`)
- `ACTIVE_THRESHOLD`: Number of actions required for "active" status (default: `10`)
- `TIME_WINDOW_HOURS`: Time window for action counting in hours (default: `24`)
- `PORT`: Service port (default: `8080`)

## 🏃‍♂️ Quick Start

### Local Development

1. **Install dependencies:**
```bash
go mod download
```

2. **Start Redis:**
```bash
docker run -d -p 6379:6379 redis:7-alpine
```

3. **Run the service:**
```bash
go run main.go
```

4. **Run tests:**
```bash
go test -v
```

5. **Test with the client:**
```bash
go run client/main.go
```

### Docker Compose

1. **Build and start services:**
```bash
docker-compose up --build
```

2. **Test the service:**
```bash
curl -X POST http://localhost:8080/action \
  -H "Content-Type: application/json" \
  -d '{"userID": "user123", "actionType": "login"}'
```

### Kubernetes (Minikube)

1. **Start Minikube:**
```bash
minikube start
```

2. **Build and load the image:**
```bash
eval $(minikube docker-env)
docker build -t user-activity-service:latest .
```

3. **Deploy to Kubernetes:**
```bash
kubectl apply -f k8s/redis.yaml
kubectl apply -f k8s/deployment.yaml
```

4. **Access the service:**
```bash
minikube service user-activity-service
```

## 🧪 Testing

The service includes comprehensive unit tests using `miniredis` for Redis mocking:

```bash
# Run all tests
go test -v

# Run specific test
go test -v -run TestRecordAction

# Run with coverage
go test -v -cover
```

## 📊 Architecture

### Redis Key Structure
- **Action Counts**: `action:{userID}:{actionType}` with TTL
- **Example**: `action:user123:login` = `5` (expires in 24 hours)

### Service Logic
1. **Action Recording**: Uses Redis `INCR` to increment counters
2. **TTL Management**: Sets expiration using `EXPIRE` command
3. **Status Calculation**: Sums all action counts for a user and compares against threshold
4. **Health Monitoring**: Checks Redis connectivity

## 🔧 Development

### Project Structure
```
.
├── main.go              # Main service application
├── service_test.go      # Unit tests with miniredis
├── client/
│   └── main.go         # Test client application
├── k8s/                # Kubernetes manifests
│   ├── deployment.yaml
│   └── redis.yaml
├── Dockerfile          # Service containerization
├── docker-compose.yml  # Local development setup
├── go.mod             # Go module dependencies
└── README.md          # This file
```

### Key Dependencies
- **Gin**: HTTP web framework
- **go-redis**: Redis client for Go
- **miniredis**: Redis mock for testing
- **testify**: Testing utilities

## 🚀 Performance Considerations

- **Redis Pipeline**: Uses Redis pipelining for atomic INCR + EXPIRE operations
- **TTL-based Cleanup**: Automatic expiration prevents memory bloat
- **Health Checks**: Built-in monitoring for service and Redis connectivity
- **Resource Limits**: Kubernetes manifests include CPU/memory limits

## 🔒 Security Notes

- Input validation on all endpoints
- Error handling without sensitive data exposure
- Environment-based configuration
- Health check endpoint for monitoring

## 📈 Monitoring

The service provides health check endpoints for monitoring:
- `/health` - Service health status
- Redis connectivity monitoring
- Kubernetes liveness/readiness probes

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Add tests for new functionality
4. Ensure all tests pass
5. Submit a pull request

## 📄 License

This project is for demonstration purposes as part of a technical assessment. 