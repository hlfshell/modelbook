package openapi

import (
	"encoding/json"
	"net/http"

	"gopkg.in/yaml.v3"
)

type OpenAPISpec struct {
	OpenAPI    string                 `json:"openapi" yaml:"openapi"`
	Info       OpenAPIInfo            `json:"info" yaml:"info"`
	Servers    []OpenAPIServer        `json:"servers" yaml:"servers"`
	Paths      map[string]OpenAPIPath `json:"paths" yaml:"paths"`
	Components OpenAPIComponents      `json:"components" yaml:"components"`
}

type OpenAPIInfo struct {
	Title       string         `json:"title" yaml:"title"`
	Description string         `json:"description" yaml:"description"`
	Version     string         `json:"version" yaml:"version"`
	Contact     OpenAPIContact `json:"contact,omitempty" yaml:"contact,omitempty"`
}

type OpenAPIContact struct {
	Name string `json:"name,omitempty" yaml:"name,omitempty"`
	URL  string `json:"url,omitempty" yaml:"url,omitempty"`
}

type OpenAPIServer struct {
	URL         string `json:"url" yaml:"url"`
	Description string `json:"description" yaml:"description"`
}

type OpenAPIPath struct {
	Get    *OpenAPIOperation `json:"get,omitempty" yaml:"get,omitempty"`
	Post   *OpenAPIOperation `json:"post,omitempty" yaml:"post,omitempty"`
	Put    *OpenAPIOperation `json:"put,omitempty" yaml:"put,omitempty"`
	Delete *OpenAPIOperation `json:"delete,omitempty" yaml:"delete,omitempty"`
}

type OpenAPIOperation struct {
	Summary     string                     `json:"summary" yaml:"summary"`
	Description string                     `json:"description,omitempty" yaml:"description,omitempty"`
	OperationID string                     `json:"operationId" yaml:"operationId"`
	Tags        []string                   `json:"tags,omitempty" yaml:"tags,omitempty"`
	Parameters  []OpenAPIParameter         `json:"parameters,omitempty" yaml:"parameters,omitempty"`
	Responses   map[string]OpenAPIResponse `json:"responses" yaml:"responses"`
}

type OpenAPIParameter struct {
	Name        string                 `json:"name" yaml:"name"`
	In          string                 `json:"in" yaml:"in"`
	Description string                 `json:"description,omitempty" yaml:"description,omitempty"`
	Required    bool                   `json:"required,omitempty" yaml:"required,omitempty"`
	Schema      map[string]interface{} `json:"schema" yaml:"schema"`
}

type OpenAPIResponse struct {
	Description string                      `json:"description" yaml:"description"`
	Content     map[string]OpenAPIMediaType `json:"content,omitempty" yaml:"content,omitempty"`
}

type OpenAPIMediaType struct {
	Schema map[string]interface{} `json:"schema" yaml:"schema"`
}

type OpenAPIComponents struct {
	Schemas map[string]interface{} `json:"schemas" yaml:"schemas"`
}

func GenerateOpenAPISpec() *OpenAPISpec {
	return &OpenAPISpec{
		OpenAPI: "3.0.3",
		Info: OpenAPIInfo{
			Title:       "Modelbook API",
			Description: "RESTful API for accessing AI model information including costs, capabilities, context limits, and features across major providers (OpenAI, Anthropic, Google, DeepSeek, Ollama, OpenRouter).",
			Version:     "1.0.0",
			Contact: OpenAPIContact{
				Name: "Modelbook API",
			},
		},
		Servers: []OpenAPIServer{
			{
				URL:         "http://localhost:8080",
				Description: "Local development server",
			},
		},
		Paths: map[string]OpenAPIPath{
			"/api/providers": {
				Get: &OpenAPIOperation{
					Summary:     "List all providers",
					Description: "Returns a list of all AI providers with their complete model listings",
					OperationID: "listProviders",
					Tags:        []string{"providers"},
					Parameters: []OpenAPIParameter{
						{
							Name:        "format",
							In:          "query",
							Description: "Response format (json or yaml)",
							Schema:      map[string]interface{}{"type": "string", "enum": []string{"json", "yaml"}},
						},
					},
					Responses: map[string]OpenAPIResponse{
						"200": {
							Description: "Successful response",
							Content: map[string]OpenAPIMediaType{
								"application/json": {
									Schema: map[string]interface{}{"$ref": "#/components/schemas/ProvidersResponse"},
								},
								"application/yaml": {
									Schema: map[string]interface{}{"$ref": "#/components/schemas/ProvidersResponse"},
								},
							},
						},
					},
				},
			},
			"/api/models": {
				Get: &OpenAPIOperation{
					Summary:     "List all models",
					Description: "Returns all models from all providers, optionally filtered by tag",
					OperationID: "listModels",
					Tags:        []string{"models"},
					Parameters: []OpenAPIParameter{
						{
							Name:        "tag",
							In:          "query",
							Description: "Filter models by tag (e.g., vision, multimodal, fast)",
							Schema:      map[string]interface{}{"type": "string"},
						},
						{
							Name:        "format",
							In:          "query",
							Description: "Response format (json or yaml)",
							Schema:      map[string]interface{}{"type": "string", "enum": []string{"json", "yaml"}},
						},
					},
					Responses: map[string]OpenAPIResponse{
						"200": {
							Description: "Successful response",
							Content: map[string]OpenAPIMediaType{
								"application/json": {
									Schema: map[string]interface{}{"$ref": "#/components/schemas/ModelsResponse"},
								},
								"application/yaml": {
									Schema: map[string]interface{}{"$ref": "#/components/schemas/ModelsResponse"},
								},
							},
						},
					},
				},
			},
			"/api/models/{modelName}": {
				Get: &OpenAPIOperation{
					Summary:     "Get specific model",
					Description: "Returns detailed information about a specific model",
					OperationID: "getModel",
					Tags:        []string{"models"},
					Parameters: []OpenAPIParameter{
						{
							Name:        "modelName",
							In:          "path",
							Description: "The model identifier (e.g., gpt-4o, claude-3-opus-20240229)",
							Required:    true,
							Schema:      map[string]interface{}{"type": "string"},
						},
						{
							Name:        "format",
							In:          "query",
							Description: "Response format (json or yaml)",
							Schema:      map[string]interface{}{"type": "string", "enum": []string{"json", "yaml"}},
						},
					},
					Responses: map[string]OpenAPIResponse{
						"200": {
							Description: "Successful response",
							Content: map[string]OpenAPIMediaType{
								"application/json": {
									Schema: map[string]interface{}{"$ref": "#/components/schemas/ModelResponse"},
								},
								"application/yaml": {
									Schema: map[string]interface{}{"$ref": "#/components/schemas/ModelResponse"},
								},
							},
						},
						"404": {
							Description: "Model not found",
						},
					},
				},
			},
			"/api/providers/{provider}/models": {
				Get: &OpenAPIOperation{
					Summary:     "Get provider models",
					Description: "Returns all models for a specific provider",
					OperationID: "getProviderModels",
					Tags:        []string{"providers", "models"},
					Parameters: []OpenAPIParameter{
						{
							Name:        "provider",
							In:          "path",
							Description: "The provider name (e.g., openai, anthropic, google)",
							Required:    true,
							Schema:      map[string]interface{}{"type": "string"},
						},
						{
							Name:        "format",
							In:          "query",
							Description: "Response format (json or yaml)",
							Schema:      map[string]interface{}{"type": "string", "enum": []string{"json", "yaml"}},
						},
					},
					Responses: map[string]OpenAPIResponse{
						"200": {
							Description: "Successful response",
							Content: map[string]OpenAPIMediaType{
								"application/json": {
									Schema: map[string]interface{}{"$ref": "#/components/schemas/ModelsResponse"},
								},
								"application/yaml": {
									Schema: map[string]interface{}{"$ref": "#/components/schemas/ModelsResponse"},
								},
							},
						},
						"404": {
							Description: "Provider not found",
						},
					},
				},
			},
			"/api/compare": {
				Get: &OpenAPIOperation{
					Summary:     "Compare models",
					Description: "Compare multiple models side by side",
					OperationID: "compareModels",
					Tags:        []string{"models"},
					Parameters: []OpenAPIParameter{
						{
							Name:        "models",
							In:          "query",
							Description: "Model names to compare (can be specified multiple times)",
							Required:    true,
							Schema: map[string]interface{}{
								"type": "array",
								"items": map[string]interface{}{
									"type": "string",
								},
							},
						},
						{
							Name:        "format",
							In:          "query",
							Description: "Response format (json or yaml)",
							Schema:      map[string]interface{}{"type": "string", "enum": []string{"json", "yaml"}},
						},
					},
					Responses: map[string]OpenAPIResponse{
						"200": {
							Description: "Successful response",
							Content: map[string]OpenAPIMediaType{
								"application/json": {
									Schema: map[string]interface{}{"$ref": "#/components/schemas/ModelsResponse"},
								},
								"application/yaml": {
									Schema: map[string]interface{}{"$ref": "#/components/schemas/ModelsResponse"},
								},
							},
						},
						"400": {
							Description: "No models specified",
						},
						"404": {
							Description: "No valid models found",
						},
					},
				},
			},
		},
		Components: OpenAPIComponents{
			Schemas: map[string]interface{}{
				"ModelCard": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"id": map[string]interface{}{
							"type":        "string",
							"description": "Canonical model identifier (provider:model)",
							"example":     "openai:gpt-4o",
						},
						"name": map[string]interface{}{
							"type":        "string",
							"description": "Human readable model name",
							"example":     "GPT-4o",
						},
						"creator": map[string]interface{}{
							"type":        "string",
							"description": "Model creator (lab/company/individual)",
							"example":     "OpenAI",
						},
						"model": map[string]interface{}{
							"type":        "string",
							"description": "Model identifier",
							"example":     "gpt-4o",
						},
						"provider": map[string]interface{}{
							"type":        "string",
							"description": "Primary catalog/creator namespace",
							"example":     "openai",
						},
						"type": map[string]interface{}{
							"type":        "string",
							"description": "Model type category",
							"enum":        []string{"llm", "image", "video", "audio"},
							"example":     "llm",
						},
						"status": map[string]interface{}{
							"type":        "string",
							"description": "Model status",
							"enum":        []string{"active", "deprecated", "experimental", "eol"},
							"example":     "active",
						},
						"max_input_tokens": map[string]interface{}{
							"type":        "integer",
							"description": "Maximum input context window size in tokens",
							"example":     128000,
						},
						"max_output_tokens": map[string]interface{}{
							"type":        "integer",
							"description": "Maximum output generation limit in tokens",
							"example":     16384,
						},
						"description": map[string]interface{}{
							"type":        "string",
							"description": "Model description and capabilities",
							"example":     "GPT-4o is OpenAI's most advanced multimodal model",
						},
						"costs": map[string]interface{}{
							"$ref": "#/components/schemas/CostInfo",
						},
						"structured_tool_calls": map[string]interface{}{
							"type":        "boolean",
							"description": "Whether the model can return structured tool calls separate from text",
							"example":     true,
						},
						"supports_image_input": map[string]interface{}{
							"type":        "boolean",
							"description": "Whether the model supports image input (vision capabilities)",
							"example":     true,
						},
						"reasoning": map[string]interface{}{
							"type":        "boolean",
							"description": "Whether the model has explicit reasoning capabilities",
							"example":     false,
						},
						"providers": map[string]interface{}{
							"type":        "array",
							"description": "Per-provider availability and pricing",
							"items": map[string]interface{}{
								"$ref": "#/components/schemas/ProviderOffering",
							},
						},
						"tags": map[string]interface{}{
							"type":        "array",
							"description": "Categorization tags",
							"items": map[string]interface{}{
								"type": "string",
							},
							"example": []string{"vision", "reasoning", "coding"},
						},
					},
					"required": []string{"id", "model", "provider", "type", "status", "max_input_tokens", "description"},
				},
				"CostInfo": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"currency": map[string]interface{}{
							"type":        "string",
							"description": "Currency code (default: USD)",
							"example":     "USD",
						},
						"input": map[string]interface{}{
							"type":        "number",
							"description": "Cost per input token (in specified currency)",
							"example":     0.0000025,
						},
						"output": map[string]interface{}{
							"type":        "number",
							"description": "Cost per output token (in specified currency)",
							"example":     0.00001,
						},
						"reasoning": map[string]interface{}{
							"type":        "number",
							"description": "Cost per reasoning token (in specified currency), 0 if not applicable",
							"example":     0.0,
						},
					},
					"required": []string{"currency", "input", "output"},
				},
				"ProviderOffering": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"provider_id": map[string]interface{}{
							"type":        "string",
							"description": "Referenced provider id",
							"example":     "openai",
						},
						"provider_model_id": map[string]interface{}{
							"type":        "string",
							"description": "Provider-specific model identifier",
							"example":     "gpt-4o",
						},
						"costs": map[string]interface{}{
							"$ref": "#/components/schemas/CostInfo",
						},
					},
					"required": []string{"provider_id", "provider_model_id", "costs"},
				},
				"Provider": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"id": map[string]interface{}{
							"type":        "string",
							"description": "Provider id",
							"example":     "openai",
						},
						"name": map[string]interface{}{
							"type":        "string",
							"description": "Provider display name",
							"example":     "OpenAI",
						},
						"api_url": map[string]interface{}{
							"type":        "string",
							"description": "Base API URL",
							"example":     "https://api.openai.com/v1",
						},
						"api_style": map[string]interface{}{
							"type":        "string",
							"description": "API style label",
							"enum":        []string{"openai", "anthropic", "ollama", "custom"},
							"example":     "openai",
						},
						"pricing_url": map[string]interface{}{
							"type":        "string",
							"description": "Link to provider pricing documentation",
							"example":     "https://openai.com/pricing",
						},
					},
					"required": []string{"id", "name", "api_url", "api_style"},
				},
				"ProvidersResponse": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"providers": map[string]interface{}{
							"type": "array",
							"items": map[string]interface{}{
								"$ref": "#/components/schemas/ProviderInfo",
							},
						},
					},
				},
				"ModelsResponse": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"models": map[string]interface{}{
							"type": "array",
							"items": map[string]interface{}{
								"$ref": "#/components/schemas/ModelCard",
							},
						},
					},
				},
				"ModelResponse": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"model": map[string]interface{}{
							"$ref": "#/components/schemas/ModelCard",
						},
					},
				},
			},
		},
	}
}

type OpenAPIHandler struct {
	spec *OpenAPISpec
}

func NewOpenAPIHandler() *OpenAPIHandler {
	return &OpenAPIHandler{
		spec: GenerateOpenAPISpec(),
	}
}

func (h *OpenAPIHandler) ServeJSON(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(h.spec); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (h *OpenAPIHandler) ServeYAML(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/yaml")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	encoder := yaml.NewEncoder(w)
	encoder.SetIndent(2)
	if err := encoder.Encode(h.spec); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (h *OpenAPIHandler) ServeSwaggerUI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Model Cards API - Swagger UI</title>
    <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
    <style>
        body {
            margin: 0;
            padding: 0;
        }
    </style>
</head>
<body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
    <script>
        window.onload = function() {
            window.ui = SwaggerUIBundle({
                url: '/api/openapi.json',
                dom_id: '#swagger-ui',
                deepLinking: true,
                presets: [
                    SwaggerUIBundle.presets.apis,
                    SwaggerUIBundle.SwaggerUIStandalonePreset
                ],
                layout: "BaseLayout"
            });
        }
    </script>
</body>
</html>`

	w.Write([]byte(html))
}
