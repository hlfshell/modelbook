# Docker Deployment Guide

Complete guide for building and deploying the Model Cards API using Docker.

> **Note:** This guide uses `docker compose` (Docker Compose V2, the modern CLI plugin). If you have the older standalone `docker-compose` tool, the commands are compatible - just replace spaces with hyphens (e.g., `docker-compose up -d`).

## Quick Start

### Using Docker Compose (Recommended)

```bash
# Build and start the service
docker compose up -d

# View logs
docker compose logs -f

# Stop the service
docker compose down
```

**Compose File:** The project includes `docker-compose.yml` (legacy naming for compatibility), which works with both `docker compose` and `docker-compose`. Modern Docker also supports `compose.yml` as a filename.

Access the application:
- **Web UI**: http://localhost:8080
- **Swagger UI**: http://localhost:8080/api/docs
- **OpenAPI JSON**: http://localhost:8080/api/openapi.json

### Using Docker Directly

```bash
# Build the image
docker build -t model-cards-api:latest .

# Run the container
docker run -d \
  --name model-cards-api \
  -p 8080:8080 \
  model-cards-api:latest

# View logs
docker logs -f model-cards-api

# Stop and remove
docker stop model-cards-api
docker rm model-cards-api
```

### Using Just (Recommended for Development)

```bash
# Install just: https://github.com/casey/just
# macOS: brew install just
# Linux: cargo install just

# Quick start
just quickstart

# Build and run with Docker
just docker-build
just docker-run

# Or use docker compose
just compose-up
just compose-logs
just compose-down

# See all commands
just --list
```

## Dockerfile Details

The Dockerfile uses a **multi-stage build** for optimal image size:

### Stage 1: Builder
- Based on `golang:1.22-alpine`
- Compiles the Go application
- Static binary with stripped symbols
- Final binary size: ~10-15 MB

### Stage 2: Runtime
- Based on `alpine:latest`
- Minimal runtime dependencies (ca-certificates, tzdata)
- Non-root user for security
- Final image size: ~30-40 MB

### Features
- ✅ Multi-stage build for small images
- ✅ Non-root user (appuser:1000)
- ✅ Health check included
- ✅ All provider data included
- ✅ Static binary (no CGO dependencies)
- ✅ Timezone support
- ✅ HTTPS/TLS support via ca-certificates

## Configuration

### Environment Variables

```bash
# Change the port
docker run -d \
  -p 3000:3000 \
  -e PORT=3000 \
  model-cards-api:latest
```

### Volume Mounting (for dynamic updates)

Mount provider directories to update model data without rebuilding:

```bash
docker run -d \
  --name model-cards-api \
  -p 8080:8080 \
  -v $(pwd)/openai:/app/openai \
  -v $(pwd)/anthropic:/app/anthropic \
  -v $(pwd)/google:/app/google \
  model-cards-api:latest
```

Update `compose.yml` (or `docker-compose.yml`) for volumes:

```yaml
services:
  model-cards-api:
    volumes:
      - ./openai:/app/openai:ro
      - ./anthropic:/app/anthropic:ro
      - ./google:/app/google:ro
      - ./deepseek:/app/deepseek:ro
      - ./ollama:/app/ollama:ro
      - ./openrouter:/app/openrouter:ro
```

## Health Checks

The container includes a health check that verifies the API is responding:

```bash
# Check container health
docker ps

# View health check logs
docker inspect --format='{{json .State.Health}}' model-cards-api | jq
```

Health check configuration:
- **Interval**: 30 seconds
- **Timeout**: 3 seconds
- **Retries**: 3
- **Start period**: 5 seconds

## Production Deployment

### With Docker Compose

```yaml
version: '3.8'

services:
  model-cards-api:
    image: model-cards-api:latest
    restart: always
    ports:
      - "8080:8080"
    environment:
      - PORT=8080
    deploy:
      resources:
        limits:
          cpus: '0.5'
          memory: 256M
        reservations:
          cpus: '0.25'
          memory: 128M
```

### Behind a Reverse Proxy (Nginx)

```nginx
server {
    listen 80;
    server_name api.example.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

### With Traefik

```yaml
version: '3.8'

services:
  model-cards-api:
    image: model-cards-api:latest
    labels:
      - "traefik.enable=true"
      - "traefik.http.routers.model-cards.rule=Host(`api.example.com`)"
      - "traefik.http.services.model-cards.loadbalancer.server.port=8080"
```

## Kubernetes Deployment

### Deployment YAML

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: model-cards-api
spec:
  replicas: 3
  selector:
    matchLabels:
      app: model-cards-api
  template:
    metadata:
      labels:
        app: model-cards-api
    spec:
      containers:
      - name: model-cards-api
        image: model-cards-api:latest
        ports:
        - containerPort: 8080
        env:
        - name: PORT
          value: "8080"
        livenessProbe:
          httpGet:
            path: /api/providers
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 30
        readinessProbe:
          httpGet:
            path: /api/providers
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 10
        resources:
          requests:
            memory: "64Mi"
            cpu: "100m"
          limits:
            memory: "128Mi"
            cpu: "200m"
---
apiVersion: v1
kind: Service
metadata:
  name: model-cards-api
spec:
  selector:
    app: model-cards-api
  ports:
  - protocol: TCP
    port: 80
    targetPort: 8080
  type: LoadBalancer
```

Apply:
```bash
kubectl apply -f k8s-deployment.yaml
kubectl get pods
kubectl get service model-cards-api
```

## Building for Multiple Architectures

Build for ARM and AMD:

```bash
# Enable buildx
docker buildx create --use

# Build multi-arch image
docker buildx build \
  --platform linux/amd64,linux/arm64,linux/arm/v7 \
  -t model-cards-api:latest \
  --push \
  .
```

## Registry Push

### Docker Hub

```bash
# Tag the image
docker tag model-cards-api:latest username/model-cards-api:latest
docker tag model-cards-api:latest username/model-cards-api:1.0.0

# Push to Docker Hub
docker login
docker push username/model-cards-api:latest
docker push username/model-cards-api:1.0.0
```

### GitHub Container Registry

```bash
# Login
echo $GITHUB_TOKEN | docker login ghcr.io -u USERNAME --password-stdin

# Tag
docker tag model-cards-api:latest ghcr.io/username/model-cards-api:latest

# Push
docker push ghcr.io/username/model-cards-api:latest
```

### AWS ECR

```bash
# Login
aws ecr get-login-password --region us-east-1 | \
  docker login --username AWS --password-stdin \
  123456789012.dkr.ecr.us-east-1.amazonaws.com

# Tag
docker tag model-cards-api:latest \
  123456789012.dkr.ecr.us-east-1.amazonaws.com/model-cards-api:latest

# Push
docker push 123456789012.dkr.ecr.us-east-1.amazonaws.com/model-cards-api:latest
```

## Debugging

### Interactive Shell

```bash
# Run with shell
docker run -it --rm model-cards-api:latest /bin/sh

# Exec into running container
docker exec -it model-cards-api /bin/sh
```

### View Build Logs

```bash
# Build with verbose output
docker build --progress=plain --no-cache -t model-cards-api:latest .
```

### Check Image Size

```bash
# View image details
docker images model-cards-api:latest

# Analyze layers
docker history model-cards-api:latest
```

## Security Best Practices

✅ **Already Implemented:**
- Non-root user
- Minimal base image (Alpine)
- No unnecessary packages
- Static binary (no dynamic linking)
- Health checks
- Multi-stage build

✅ **Additional Recommendations:**
- Scan for vulnerabilities: `docker scan model-cards-api:latest`
- Use specific version tags, not `latest` in production
- Regularly update base images
- Use secrets management for sensitive data
- Enable read-only root filesystem if possible

## Monitoring

### Prometheus Metrics

Add prometheus metrics endpoint (future enhancement):

```go
// Add to main.go
import "github.com/prometheus/client_golang/prometheus/promhttp"

mux.Handle("/metrics", promhttp.Handler())
```

### Logging

View logs with docker:
```bash
# Real-time logs
docker logs -f model-cards-api

# Last 100 lines
docker logs --tail 100 model-cards-api

# Since timestamp
docker logs --since 2024-01-01T00:00:00 model-cards-api
```

## Troubleshooting

### Container Won't Start

```bash
# Check logs
docker logs model-cards-api

# Check if port is in use
lsof -i :8080

# Run with different port
docker run -p 9090:8080 model-cards-api:latest
```

### Health Check Failing

```bash
# Check health status
docker inspect model-cards-api | jq '.[0].State.Health'

# Test endpoint manually
curl http://localhost:8080/api/providers
```

### Out of Memory

```bash
# Run with memory limit
docker run -m 256m model-cards-api:latest

# Monitor resource usage
docker stats model-cards-api
```

## CI/CD Integration

### GitHub Actions

```yaml
name: Build and Push Docker Image

on:
  push:
    branches: [ main ]

jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3

      - name: Build Docker image
        run: docker build -t model-cards-api:latest .

      - name: Run tests
        run: |
          docker run --rm model-cards-api:latest go test -v

      - name: Push to registry
        run: |
          echo ${{ secrets.DOCKER_PASSWORD }} | docker login -u ${{ secrets.DOCKER_USERNAME }} --password-stdin
          docker push username/model-cards-api:latest
```

### GitLab CI

```yaml
build:
  image: docker:latest
  services:
    - docker:dind
  script:
    - docker build -t model-cards-api:latest .
    - docker push $CI_REGISTRY_IMAGE:latest
```

## Just Commands Reference

```bash
just build                # Build Go binary
just test                 # Run tests
just docker-build         # Build Docker image
just docker-run           # Run container
just compose-up           # Start with compose
just compose-down         # Stop compose
just ci                   # Full CI pipeline
just --list              # See all commands
```
