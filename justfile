default:
    @just --list

build:
    @echo "Building Go application..."
    go build -o modelbook-server ./server/cmd/server
    @echo "Built modelbook-server"

test:
    @echo "Running tests..."
    go test -v ./...

test-coverage:
    @echo "Running tests with coverage..."
    go test -cover ./...
    @echo ""
    @echo "Generating detailed coverage report..."
    go test -coverprofile=coverage.out ./...
    go tool cover -html=coverage.out -o coverage.html
    @echo "Coverage report generated: coverage.html"

run:
    @echo "Starting server..."
    go run server/cmd/server/main.go

clean:
    @echo "Cleaning build artifacts..."
    rm -f modelbook-server
    rm -f coverage.out coverage.html
    rm -f *.test
    rm -f models.yml providers.yml
    @echo "Nice and tidy!"

docker-build:
    @echo "Building Docker image..."
    docker build -t modelbook-api:latest -f docker/Dockerfile .
    @echo "Docker image built: modelbook-api:latest"

docker-run: docker-build
    @echo "Starting Docker container..."
    docker run -d \
        --name modelbook-api \
        -p 8080:8080 \
        modelbook-api:latest
    @echo "  Web UI: http://localhost:8080"
    @echo "  API Docs: http://localhost:8080/api/docs"

docker-stop:
    @echo "Stopping Docker container..."
    docker stop modelbook-api
    docker rm modelbook-api
    @echo "Container stopped and removed"

compose-up:
    @echo "Starting services with docker compose..."
    docker compose -f docker/docker-compose.yml up -d
    @echo "Services started"
    @echo "  Web UI: http://localhost:8080"
    @echo "  API Docs: http://localhost:8080/api/docs"

compose-down:
    @echo "Stopping docker compose services..."
    docker compose -f docker/docker-compose.yml down
    @echo "Services stopped"

consolidate:
    @echo "Consolidating models and providers..."
    @bash scripts/consolidate.sh
    @echo "Consolidation complete"

info:
    @echo "Modelbook API - Project Info"
    @echo "============================"
    @echo ""
    @echo "Build Status:"
    @if [ -f modelbook-server ]; then echo "  ✓ Binary exists"; else echo "  ✗ Binary not built (run: just build)"; fi
    @echo ""
    @echo "Docker:"
    @docker images | grep modelbook-api || echo "  ✗ Docker image not built (run: just docker-build)"
    @echo ""
    @echo "Tests:"
    @go test ./... 2>&1 | grep -E "PASS|FAIL|ok" | tail -1 || echo "  Run: just test"
    @echo ""
    @echo "Useful commands:"
    @echo "  just build          - Build the application"
    @echo "  just test           - Run tests"
    @echo "  just run            - Run locally"
    @echo "  just docker-build   - Build Docker image"
    @echo "  just docker-run     - Build and run Docker container"
    @echo "  just compose-up     - Start with docker-compose"
    @echo ""
