# Modelbook API & Website

A robust Go application that serves a RESTful API for AI model cards across major providers. Get up-to-date information on costs, capabilities, context limits, and features for models from OpenAI, Anthropic, Google, DeepSeek, Ollama, and OpenRouter.

## Features


- **Professional Web Interface**: Beautiful, responsive UI displaying all model cards
- **RESTful API**: Comprehensive API with JSON and YAML support
- **OpenAPI 3.0 Specification**: Full OpenAPI/Swagger spec for API documentation and code generation
- **Interactive API Docs**: Built-in Swagger UI for testing endpoints
- **Docker Support**: Production-ready Dockerfile with multi-stage builds (~30-40MB image)
- **Docker Compose**: One-command deployment with Docker Compose V2
- **Build Automation**: Justfile for streamlined development workflow
- **Real-time Data**: Model information loaded from YAML files at runtime
- **Filter & Compare**: Query by provider, tag, or compare multiple models
- **CORS Enabled**: Ready for cross-origin requests
- **Comprehensive Tests**: Full test suite with 24+ tests covering all functionality

## Quick Start

### Using Docker (Recommended)

The fastest way to get started:

```bash
# Using docker compose (Docker Compose V2)
docker compose up -d

# Or build and run manually
docker build -t modelbook-api .
docker run -d -p 8080:8080 modelbook-api
```

### Using Just (Build Automation)

If you have [just](https://github.com/casey/just) installed:

```bash
# Quick start for new developers
just quickstart

# Run with Docker
just compose-up

# Full CI pipeline (test + build + docker)
just ci

# See all commands
just --list
```

### Using Go Directly

```bash
# Build the application
go build -o modelbook-server

# Run the server
./modelbook-server

# Or run directly
go run .
```

The server will start on `http://localhost:8080` by default.

### Access Points

- **Web UI**: http://localhost:8080/
- **Swagger UI**: http://localhost:8080/api/docs
- **OpenAPI JSON**: http://localhost:8080/api/openapi.json
- **OpenAPI YAML**: http://localhost:8080/api/openapi.yaml

### Custom Port

```bash
PORT=3000 ./modelbook-server
```

## Docker Deployment

Complete Docker support with multi-stage builds for production deployment. See [DOCKER.md](DOCKER.md) for detailed documentation.

### Quick Docker Commands

```bash
# Build image
docker build -t modelbook-api .

# Run container
docker run -d -p 8080:8080 --name modelbook-api modelbook-api

# Using docker compose
docker compose up -d
docker compose logs -f
docker compose down
```

**Image Details:**
- Multi-stage build (builder + runtime)
- Final image size: ~30-40MB
- Based on Alpine Linux
- Runs as non-root user
- Includes health checks
- All provider data bundled

## Build Automation with Just

[Just](https://github.com/casey/just) is a command runner that simplifies common development tasks.

### Installation

```bash
# macOS
brew install just

# Linux
cargo install just

# Or download from https://github.com/casey/just
```

### Common Commands

```bash
# Build and test
just build          # Build Go binary
just test           # Run tests
just test-coverage  # Run tests with coverage report

# Development
just dev            # Format, test, and run
just run            # Run locally
just clean          # Clean build artifacts

# Docker
just docker-build   # Build Docker image
just docker-run     # Run in Docker
just compose-up     # Start with docker compose
just compose-down   # Stop docker compose

# CI/CD
just ci             # Full CI pipeline
just prod           # Production build

# See all commands
just --list
```

## API Endpoints

All endpoints support both JSON and YAML formats. Add `?format=yaml` to any endpoint or set the `Accept: application/yaml` header.

### List All Providers

```bash
GET /api/providers
```

Returns all providers with their complete model listings.

**Example:**
```bash
curl http://localhost:8080/api/providers
curl http://localhost:8080/api/providers?format=yaml
```

### List All Models

```bash
GET /api/models
```

Returns all models from all providers.

**Note:** Query parameters (e.g. `provider`, `creator`, `tag`, `q`, etc.) only affect **which models are included**.
Each returned item is always the **full model card**, including the complete `providers:` offerings list and all fields.

**Example:**
```bash
curl http://localhost:8080/api/models
```

### Filter Models by Tag

```bash
GET /api/models?tag={tag_name}
```

Filter models by specific tags (e.g., vision, multimodal, fast).

**Example:**
```bash
curl http://localhost:8080/api/models?tag=vision
curl http://localhost:8080/api/models?tag=affordable
```

### Get Specific Model

```bash
GET /api/models/{model_name}
```

Get detailed information about a specific model.

**Example:**
```bash
curl http://localhost:8080/api/models/gpt-4o
curl http://localhost:8080/api/models/claude-3-opus-20240229
```

### Get Provider Models

```bash
GET /api/providers/{provider}/models
```

Get all models for a specific provider.

**Example:**
```bash
curl http://localhost:8080/api/providers/openai/models
curl http://localhost:8080/api/providers/anthropic/models?format=yaml
```

### Compare Models

```bash
GET /api/compare?models={model1}&models={model2}
```

Compare multiple models side by side.

**Example:**
```bash
curl "http://localhost:8080/api/compare?models=gpt-4o&models=claude-3-opus-20240229"
```

## OpenAPI Specification

The API comes with a complete OpenAPI 3.0 specification that can be used for:
- **Automatic API Documentation**: View interactive docs at `/api/docs`
- **Code Generation**: Generate client libraries in any language
- **API Testing**: Use tools like Postman, Insomnia, or Swagger UI
- **Integration**: Import into API gateways and documentation platforms

### Accessing the Spec

```bash
# Get OpenAPI spec in JSON format
curl http://localhost:8080/api/openapi.json

# Get OpenAPI spec in YAML format
curl http://localhost:8080/api/openapi.yaml

# View interactive Swagger UI
open http://localhost:8080/api/docs
```

### Generating Client Libraries

Use the OpenAPI spec to generate client libraries:

```bash
# Download the spec
curl http://localhost:8080/api/openapi.yaml > openapi.yaml

# Generate Python client
openapi-generator-cli generate -i openapi.yaml -g python -o ./python-client

# Generate TypeScript client
openapi-generator-cli generate -i openapi.yaml -g typescript-axios -o ./ts-client

# Generate Go client
openapi-generator-cli generate -i openapi.yaml -g go -o ./go-client
```

You can also use online tools:
- [Swagger Editor](https://editor.swagger.io/) - Paste the spec to view and generate clients
- [OpenAPI Generator Online](https://openapi-generator.tech/docs/generators) - Generate clients for 50+ languages

## Data Structure

Each model card contains:

- **model**: Model identifier
- **provider**: Provider name (openai, anthropic, google, etc.)
- **max_context_tokens**: Maximum context window size
- **description**: Model description and capabilities
- **costs**: Pricing information
  - input: Cost per 1M input tokens
  - output: Cost per 1M output tokens
  - reasoning: Cost per 1M reasoning tokens (if applicable)
- **can_use_tools**: Whether the model supports function calling
- **accepts_file_types**: Supported file/image formats
- **tags**: Categorization tags (vision, multimodal, fast, etc.)

## Adding New Models

1. Navigate to the appropriate provider directory or create a new one
2. Edit the `models.yaml` file
3. Add model entries separated by `---`
4. Restart the server

**Example model entry:**

```yaml
model: gpt-4o
provider: openai
max_context_tokens: 128000
description: "GPT-4o is OpenAI's most advanced multimodal model"
costs:
  input: 0.0000025
  output: 0.00001
  reasoning: 0.0
can_use_tools: true
accepts_file_types:
  - image/jpeg
  - image/png
tags:
  - vision
  - multimodal
  - latest
```

## Project Structure

```
modelbook/
├── main.go           # Server entry point and routing
├── types.go          # Data structures
├── loader.go         # YAML file loader
├── api.go            # API handlers
├── web.go            # Web UI generator
├── openapi.go        # OpenAPI/Swagger specification
├── api_test.go       # API tests
├── loader_test.go    # Loader tests
├── openai/
│   └── models.yaml
├── anthropic/
│   └── models.yaml
├── google/
│   └── models.yaml
├── deepseek/
│   └── models.yaml
├── ollama/
│   └── models.yaml
└── openrouter/
    └── models.yaml
```

## Development

### Requirements

- Go 1.21 or higher
- No external dependencies except `gopkg.in/yaml.v3`

### Building

```bash
go mod tidy
go build -o modelbook-server
```

### Running Tests

The project includes comprehensive tests for all API endpoints and data loading functionality.

```bash
# Run all tests
go test -v

# Run tests with coverage
go test -cover

# Run tests with detailed coverage report
go test -coverprofile=coverage.out
go tool cover -html=coverage.out
```

**Test Coverage:**
- ✅ API endpoint tests (JSON and YAML responses)
- ✅ Provider listing and filtering
- ✅ Model retrieval and comparison
- ✅ Tag-based filtering
- ✅ YAML file loading and parsing
- ✅ Error handling (404s, invalid requests)
- ✅ Content-Type negotiation

All 24 tests pass successfully.

### Testing API Endpoints

```bash
# Test JSON response
curl http://localhost:8080/api/models

# Test YAML response
curl http://localhost:8080/api/models?format=yaml

# Test with Accept header
curl -H "Accept: application/yaml" http://localhost:8080/api/providers

# Filter by tag
curl http://localhost:8080/api/models?tag=vision

# Compare models
curl "http://localhost:8080/api/compare?models=gpt-4&models=gpt-3.5-turbo"
```

## License

MIT

## Contributing

Feel free to add more providers or update model information by editing the YAML files in the provider directories.
