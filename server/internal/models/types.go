package models

type VersionInfo struct {
	ID     string `yaml:"id" json:"id"`
	Date   string `yaml:"date,omitempty" json:"date,omitempty"`
	Status string `yaml:"status" json:"status"`
}

type ModelCard struct {
	ID                  string             `yaml:"id" json:"id"`
	Name                string             `yaml:"name" json:"name"`
	Creator             string             `yaml:"creator" json:"creator"`
	Model               string             `yaml:"model,omitempty" json:"model,omitempty"` // Derived from ID
	Provider            string             `yaml:"provider,omitempty" json:"provider,omitempty"` // Derived from ID
	Type                string             `yaml:"type" json:"type"`
	Status              string             `yaml:"status" json:"status"`
	MaxInputTokens      int                `yaml:"max_input_tokens" json:"max_input_tokens"`
	MaxOutputTokens     int                `yaml:"max_output_tokens" json:"max_output_tokens"`
	Description         string             `yaml:"description" json:"description"`
	StructuredToolCalls bool               `yaml:"structured_tool_calls" json:"structured_tool_calls"`
	SupportsImageInput  bool               `yaml:"supports_image_input" json:"supports_image_input"`
	Providers           []ProviderOffering `yaml:"providers" json:"providers"`
	Tags                []string           `yaml:"tags" json:"tags"`
	Versions            []VersionInfo      `yaml:"versions,omitempty" json:"versions,omitempty"`
}

type CostInfo struct {
	Currency  string  `yaml:"currency" json:"currency"`
	Input     float64 `yaml:"input" json:"input"`
	Output    float64 `yaml:"output" json:"output"`
	Reasoning float64 `yaml:"reasoning,omitempty" json:"reasoning,omitempty"`
}

type ProviderOffering struct {
	ProviderID      string   `yaml:"provider_id" json:"provider_id"`
	ProviderModelID string   `yaml:"provider_model_id" json:"provider_model_id"`
	Costs           CostInfo `yaml:"costs" json:"costs"`
}

type Provider struct {
	ID         string `yaml:"id" json:"id"`
	Name       string `yaml:"name" json:"name"`
	APIURL     string `yaml:"api_url" json:"api_url"`
	APIStyle   string `yaml:"api_style" json:"api_style"`
	PricingURL string `yaml:"pricing_url,omitempty" json:"pricing_url,omitempty"`
}

type ProviderInfo struct {
	// ID is the canonical provider id (e.g. "openai"); Name is a human display name (e.g. "OpenAI").
	ID         string   `yaml:"id" json:"id"`
	Name       string   `yaml:"name" json:"name"`
	Provider    *Provider `yaml:"provider,omitempty" json:"provider,omitempty"`
	ModelCount  int       `yaml:"model_count,omitempty" json:"model_count,omitempty"`
	Models      []ModelCard `yaml:"models,omitempty" json:"models,omitempty"`
}

type APIResponse struct {
	Providers []ProviderInfo `yaml:"providers,omitempty" json:"providers,omitempty"`
	Models    []ModelCard    `yaml:"models,omitempty" json:"models,omitempty"`
	Model     *ModelCard     `yaml:"model,omitempty" json:"model,omitempty"`
}

