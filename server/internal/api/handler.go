package api

import (
	"modelbook/server/internal/models"
	"modelbook/server/internal/registry"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"gopkg.in/yaml.v3"
)

type APIHandler struct {
	registry *registry.ModelRegistry
}

func NewAPIHandler(registry *registry.ModelRegistry) *APIHandler {
	return &APIHandler{registry: registry}
}

func parseBoolParam(v string) (bool, bool) {
	if v == "" {
		return false, false
	}
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "t", "yes", "y":
		return true, true
	case "0", "false", "f", "no", "n":
		return false, true
	default:
		return false, false
	}
}

func parseIntParam(v string) (int, bool) {
	if strings.TrimSpace(v) == "" {
		return 0, false
	}
	// avoid importing strconv in multiple places
	var n int
	_, err := fmt.Sscanf(strings.TrimSpace(v), "%d", &n)
	if err != nil {
		return 0, false
	}
	return n, true
}

func (h *APIHandler) respondWithFormat(w http.ResponseWriter, r *http.Request, data interface{}) {
	format := r.URL.Query().Get("format")
	acceptHeader := r.Header.Get("Accept")

	isYAML := format == "yaml" || format == "yml" ||
		strings.Contains(acceptHeader, "application/yaml") ||
		strings.Contains(acceptHeader, "text/yaml")

	if isYAML {
		w.Header().Set("Content-Type", "application/yaml")
		encoder := yaml.NewEncoder(w)
		encoder.SetIndent(2)
		if err := encoder.Encode(data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		w.Header().Set("Content-Type", "application/json")
		encoder := json.NewEncoder(w)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
}

func (h *APIHandler) ListProviders(w http.ResponseWriter, r *http.Request) {
	providers := h.registry.GetProviderIDs()

	var providerInfos []models.ProviderInfo
	for _, providerName := range providers {
		meta, _ := h.registry.GetProviderMetadata(providerName)
		modelList, _ := h.registry.GetModelsByProvider(providerName)

		displayName := providerName
		if meta != nil && meta.Name != "" {
			displayName = meta.Name
		}

		includeModels := true
		if b, ok := parseBoolParam(r.URL.Query().Get("include_models")); ok {
			includeModels = b
		}

		providerInfos = append(providerInfos, models.ProviderInfo{
			ID:         providerName,
			Name:       displayName,
			Provider:   meta,
			ModelCount: len(modelList),
			Models:     func() []models.ModelCard { if includeModels { return modelList }; return nil }(),
		})
	}

	response := models.APIResponse{Providers: providerInfos}
	h.respondWithFormat(w, r, response)
}

func (h *APIHandler) ListAllModels(w http.ResponseWriter, r *http.Request) {
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	provider := strings.ToLower(strings.TrimSpace(firstNonEmpty(
		r.URL.Query().Get("provider"),
		r.URL.Query().Get("provider_id"),
	)))
	creator := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("creator")))
	typ := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("type")))
	status := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status")))

	// tags: support repeated ?tag=x&tag=y and comma-separated ?tags=x,y
	tags := make([]string, 0)
	for _, t := range r.URL.Query()["tag"] {
		t = strings.TrimSpace(t)
		if t != "" {
			tags = append(tags, t)
		}
	}
	if tagsCSV := strings.TrimSpace(r.URL.Query().Get("tags")); tagsCSV != "" {
		for _, t := range strings.Split(tagsCSV, ",") {
			t = strings.TrimSpace(t)
			if t != "" {
				tags = append(tags, t)
			}
		}
	}

	var wantVision *bool
	if b, ok := parseBoolParam(firstNonEmpty(r.URL.Query().Get("supports_image_input"), r.URL.Query().Get("vision"))); ok {
		wantVision = &b
	}
	var wantTools *bool
	if b, ok := parseBoolParam(firstNonEmpty(r.URL.Query().Get("structured_tool_calls"), r.URL.Query().Get("tools"))); ok {
		wantTools = &b
	}

	minIn, hasMinIn := parseIntParam(r.URL.Query().Get("min_input_tokens"))
	maxIn, hasMaxIn := parseIntParam(r.URL.Query().Get("max_input_tokens"))

	// Optional pagination
	offset := 0
	if off, ok := parseIntParam(r.URL.Query().Get("offset")); ok && off > 0 {
		offset = off
	}
	limit := 0
	if lim, ok := parseIntParam(r.URL.Query().Get("limit")); ok && lim >= 0 {
		limit = lim
	}

	// Normalize tags to lowercase for consistent matching.
	for i := range tags {
		tags[i] = strings.ToLower(strings.TrimSpace(tags[i]))
	}

	filtered := h.registry.SearchModels(registry.ModelSearchQuery{
		Text: q,

		ProviderID: provider,
		Creator:    creator,
		Type:       typ,
		Status:     status,

		Tags:        tags,
		TagMatchAny: true, // preserve existing OR semantics

		SupportsImageInput:  wantVision,
		StructuredToolCalls: wantTools,

		MinInputTokens: minIn,
		HasMinInput:    hasMinIn,
		MaxInputTokens: maxIn,
		HasMaxInput:    hasMaxIn,

		Offset: offset,
		Limit:  limit,
	})

	response := models.APIResponse{Models: filtered}
	h.respondWithFormat(w, r, response)
}

func modelHasOfferingProvider(m models.ModelCard, providerID string) bool {
	for _, off := range m.Providers {
		if strings.EqualFold(off.ProviderID, providerID) {
			return true
		}
	}
	return false
}

func (h *APIHandler) GetProviderModels(w http.ResponseWriter, r *http.Request) {
	provider := strings.TrimPrefix(r.URL.Path, "/api/providers/")
	provider = strings.TrimSuffix(provider, "/models")

	modelList, exists := h.registry.GetModelsByProvider(provider)
	if !exists {
		http.Error(w, "Provider not found", http.StatusNotFound)
		return
	}

	response := models.APIResponse{Models: modelList}
	h.respondWithFormat(w, r, response)
}

func (h *APIHandler) GetProvider(w http.ResponseWriter, r *http.Request) {
	providerID := strings.TrimPrefix(r.URL.Path, "/api/providers/")
	if providerID == "" || strings.Contains(providerID, "/") {
		http.NotFound(w, r)
		return
	}

	modelList, _ := h.registry.GetModelsByProvider(providerID)
	meta, _ := h.registry.GetProviderMetadata(providerID)

	displayName := providerID
	if meta != nil && meta.Name != "" {
		displayName = meta.Name
	}

	response := models.APIResponse{
		Providers: []models.ProviderInfo{
			{
				ID:         providerID,
				Name:       displayName,
				Provider:   meta,
				ModelCount: len(modelList),
				Models:     modelList,
			},
		},
	}
	h.respondWithFormat(w, r, response)
}

func (h *APIHandler) GetModel(w http.ResponseWriter, r *http.Request) {
	modelName := strings.TrimPrefix(r.URL.Path, "/api/models/")

	// Prefer canonical "provider:model" ids, but keep backward compatibility for name-only lookups.
	var model *models.ModelCard
	var exists bool
	if strings.Contains(modelName, ":") {
		model, exists = h.registry.GetModelByID(modelName)
	} else {
		model, exists = h.registry.GetModelByName(modelName)
	}
	if !exists {
		http.Error(w, "Model not found", http.StatusNotFound)
		return
	}

	response := models.APIResponse{Model: model}
	h.respondWithFormat(w, r, response)
}

func (h *APIHandler) GetModelComparison(w http.ResponseWriter, r *http.Request) {
	modelNames := r.URL.Query()["models"]
	if len(modelNames) == 0 {
		http.Error(w, "No models specified for comparison", http.StatusBadRequest)
		return
	}

	var modelList []models.ModelCard
	for _, name := range modelNames {
		var model *models.ModelCard
		var exists bool
		if strings.Contains(name, ":") {
			model, exists = h.registry.GetModelByID(name)
		} else {
			model, exists = h.registry.GetModelByName(name)
		}
		if exists {
			modelList = append(modelList, *model)
		}
	}

	if len(modelList) == 0 {
		http.Error(w, "No valid models found", http.StatusNotFound)
		return
	}

	response := models.APIResponse{Models: modelList}
	h.respondWithFormat(w, r, response)
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
