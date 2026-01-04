package registry

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"modelbook/server/internal/models"
)

// LoadEmbedded loads data from the provided embedded filesystem.
// The embed directive should be in the main package, and the FS passed here.

type ModelRegistry struct {
	// Models grouped by creator (folder under ./models).
	Creators map[string][]models.ModelCard

	// models.Provider metadata loaded from ./providers/*.yml (source of truth).
	ProviderCatalog map[string]models.Provider

	// In-memory indexes for fast lookup/filtering; until we have thousands
	// of models this is probably fine.
	allModels []models.ModelCard

	modelByID        map[string]models.ModelCard
	modelsByName     map[string][]models.ModelCard
	modelsByProvider map[string][]models.ModelCard
	modelsByTag      map[string][]models.ModelCard
	modelsByType     map[string][]models.ModelCard
	modelsByStatus   map[string][]models.ModelCard
	modelsByFeature  map[string][]models.ModelCard

	// Text search index (in-memory): token -> set(modelID).
	// Tokens are derived from ID/model/name/creator/provider/description/tags and provider offering ids.
	tokenToIDs map[string]map[string]struct{}
	// Precomputed lowercased “haystack” for substring matching / scoring.
	idToHaystack map[string]string
}

func NewModelRegistry() *ModelRegistry {
	return &ModelRegistry{
		Creators:        make(map[string][]models.ModelCard),
		ProviderCatalog: make(map[string]models.Provider),

		modelByID:        make(map[string]models.ModelCard),
		modelsByName:     make(map[string][]models.ModelCard),
		modelsByProvider: make(map[string][]models.ModelCard),
		modelsByTag:      make(map[string][]models.ModelCard),
		modelsByType:     make(map[string][]models.ModelCard),
		modelsByStatus:   make(map[string][]models.ModelCard),
		modelsByFeature:  make(map[string][]models.ModelCard),
		tokenToIDs:       make(map[string]map[string]struct{}),
		idToHaystack:     make(map[string]string),
	}
}

// LoadAllProviders loads provider metadata (./providers/*.yml) and creator models (./models/*/models.yml)
// into memory. The name is historical (kept for compatibility).
func (mr *ModelRegistry) LoadAllProviders(baseDir string) error {
	// If no baseDir was provided, default to embedded data.
	if strings.TrimSpace(baseDir) == "" {
		return mr.LoadEmbedded()
	}
	return mr.loadAllFromFS(os.DirFS(baseDir))
}

func (mr *ModelRegistry) LoadAllProviderMetadata(baseDir string) error {
	if strings.TrimSpace(baseDir) == "" {
		// If no baseDir, caller should use LoadEmbedded() instead
		return fmt.Errorf("LoadAllProviderMetadata requires a baseDir or use LoadEmbedded()")
	}
	return mr.loadAllProviderMetadataFromFS(os.DirFS(baseDir))
}

func (mr *ModelRegistry) loadProviderMetadataFile(filePath string) (models.Provider, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return models.Provider{}, fmt.Errorf("failed to read file: %w", err)
	}
	var p models.Provider
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&p); err != nil {
		return models.Provider{}, fmt.Errorf("failed to decode YAML: %w", err)
	}
	return p, nil
}

func (mr *ModelRegistry) loadCreatorModels(filePath, creatorName string) ([]models.ModelCard, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	return parseModelsYAML(data, creatorName)
}

func (mr *ModelRegistry) LoadEmbedded() error {
	// This method is kept for compatibility but should use LoadFromFS instead
	// Try to load from current directory as fallback
	return mr.loadAllFromFS(os.DirFS("."))
}

func (mr *ModelRegistry) LoadFromFS(fsys fs.FS) error {
	return mr.loadAllFromFS(fsys)
}

func (mr *ModelRegistry) loadAllFromFS(fsys fs.FS) error {
	if err := mr.loadAllProviderMetadataFromFS(fsys); err != nil {
		return err
	}

	entries, err := fs.ReadDir(fsys, "models")
	if err != nil {
		return fmt.Errorf("failed to read models directory: %w", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		creatorName := entry.Name()
		modelsFile := path.Join("models", creatorName, "models.yml")
		if _, err := fs.Stat(fsys, modelsFile); err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return fmt.Errorf("failed to stat %s: %w", modelsFile, err)
		}
		data, err := fs.ReadFile(fsys, modelsFile)
		if err != nil {
			return fmt.Errorf("failed to read %s: %w", modelsFile, err)
		}
		models, err := parseModelsYAML(data, creatorName)
		if err != nil {
			return fmt.Errorf("failed to load models for %s: %w", creatorName, err)
		}
		mr.Creators[creatorName] = models
	}

	mr.rebuildIndexes()
	return nil
}

func (mr *ModelRegistry) loadAllProviderMetadataFromFS(fsys fs.FS) error {
	entries, err := fs.ReadDir(fsys, "providers")
	if err != nil {
		// Be tolerant in minimal/test environments that don't bundle provider metadata.
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("failed to read providers directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".yml") {
			continue
		}
		pth := path.Join("providers", name)
		data, err := fs.ReadFile(fsys, pth)
		if err != nil {
			return fmt.Errorf("failed to read %s: %w", pth, err)
		}
		var p models.Provider
		decoder := yaml.NewDecoder(bytes.NewReader(data))
		if err := decoder.Decode(&p); err != nil {
			return fmt.Errorf("failed to decode YAML from %s: %w", pth, err)
		}
		if p.ID == "" {
			// Derive from filename if missing (best-effort).
			p.ID = strings.TrimSuffix(name, ".yml")
		}
		mr.ProviderCatalog[p.ID] = p
	}
	return nil
}

func parseModelsYAML(data []byte, creatorName string) ([]models.ModelCard, error) {
	documents := strings.Split(string(data), "\n---\n")
	var modelList []models.ModelCard

	for _, doc := range documents {
		doc = strings.TrimSpace(doc)
		if doc == "" {
			continue
		}

		var model models.ModelCard
		decoder := yaml.NewDecoder(bytes.NewReader([]byte(doc)))
		if err := decoder.Decode(&model); err != nil {
			return nil, fmt.Errorf("failed to decode YAML: %w", err)
		}

		// Derive models.Provider and Model from ID if not set.
		// Note: In this codebase, the folder name under ./models is the "creator" namespace.
		// Some YAMLs may also set `provider:`; we keep it as a legacy alias for creator.
		if model.ID != "" {
			parts := strings.SplitN(model.ID, ":", 2)
			if len(parts) == 2 {
				// models.Provider field is treated as creator namespace for backward compatibility.
				if model.Provider == "" {
					model.Provider = parts[0]
				}
				if model.Model == "" {
					model.Model = parts[1]
				}
			}
		}
		// Set defaults for optional fields
		if model.Creator == "" {
			model.Creator = creatorName
		}
		// Back-compat: if `provider` isn't set in YAML, treat it as the creator namespace.
		if model.Provider == "" {
			model.Provider = creatorName
		}
		if model.ID == "" {
			// Canonical id is always creator:model
			model.ID = fmt.Sprintf("%s:%s", model.Provider, model.Model)
		} else if model.Model == "" {
			// If ID exists but Model doesn't, derive from ID
			parts := strings.SplitN(model.ID, ":", 2)
			if len(parts) == 2 {
				model.Model = parts[1]
			}
		}
		if model.Type == "" {
			model.Type = "llm"
		}
		if model.Status == "" {
			model.Status = "active"
		}
		// Backfill costs from provider offerings for compatibility/UI
		// If any provider has reasoning costs, ensure the reasoning tag is present
		if len(model.Providers) > 0 {
			hasReasoningCost := false
			for _, p := range model.Providers {
				if p.Costs.Reasoning > 0 {
					hasReasoningCost = true
					break
				}
			}
			if hasReasoningCost {
				// Check if reasoning tag already exists
				hasReasoningTag := false
				for _, tag := range model.Tags {
					if tag == "reasoning" {
						hasReasoningTag = true
						break
					}
				}
				if !hasReasoningTag {
					model.Tags = append(model.Tags, "reasoning")
				}
			}
		}

		modelList = append(modelList, model)
	}

	return modelList, nil
}

func (mr *ModelRegistry) GetAllModels() []models.ModelCard {
	// If indexes were built, return the precomputed, deterministically sorted list.
	if mr.allModels != nil {
		out := make([]models.ModelCard, len(mr.allModels))
		copy(out, mr.allModels)
		return out
	}
	var allModels []models.ModelCard
	for _, models := range mr.Creators {
		allModels = append(allModels, models...)
	}
	return allModels
}

func (mr *ModelRegistry) GetModelsByCreator(creator string) ([]models.ModelCard, bool) {
	models, exists := mr.Creators[creator]
	return models, exists
}

func (mr *ModelRegistry) GetModelByName(modelName string) (*models.ModelCard, bool) {
	matches := mr.modelsByName[modelName]
	if len(matches) == 0 {
		return nil, false
	}
	// Deterministic: return first after index build sorts by ID.
	modelCopy := matches[0]
	return &modelCopy, true
}

func (mr *ModelRegistry) GetModelByID(modelID string) (*models.ModelCard, bool) {
	m, ok := mr.modelByID[modelID]
	if !ok {
		return nil, false
	}
	modelCopy := m
	return &modelCopy, true
}

// GetModelsByProvider returns models that are served by the given provider_id
// (based on each model's `providers:` offerings).
func (mr *ModelRegistry) GetModelsByProvider(providerID string) ([]models.ModelCard, bool) {
	modelList, ok := mr.modelsByProvider[providerID]
	if !ok {
		return nil, false
	}
	out := make([]models.ModelCard, len(modelList))
	copy(out, modelList)
	return out, true
}

func (mr *ModelRegistry) GetProviderMetadata(providerID string) (*models.Provider, bool) {
	p, ok := mr.ProviderCatalog[providerID]
	if !ok {
		return nil, false
	}
	pCopy := p
	return &pCopy, true
}

func (mr *ModelRegistry) GetCreatorsList() []string {
	creators := make([]string, 0, len(mr.Creators))
	for creator := range mr.Creators {
		creators = append(creators, creator)
	}
	return creators
}

func (mr *ModelRegistry) GetProviderIDs() []string {
	ids := make([]string, 0, len(mr.ProviderCatalog))
	for id := range mr.ProviderCatalog {
		ids = append(ids, id)
	}
	return ids
}

func (mr *ModelRegistry) rebuildIndexes() {
	mr.allModels = nil

	mr.modelByID = make(map[string]models.ModelCard)
	mr.modelsByName = make(map[string][]models.ModelCard)
	mr.modelsByProvider = make(map[string][]models.ModelCard)
	mr.modelsByTag = make(map[string][]models.ModelCard)
	mr.modelsByType = make(map[string][]models.ModelCard)
	mr.modelsByStatus = make(map[string][]models.ModelCard)
	mr.modelsByFeature = make(map[string][]models.ModelCard)
	mr.tokenToIDs = make(map[string]map[string]struct{})
	mr.idToHaystack = make(map[string]string)

	seenProviderModel := make(map[string]struct{}) // key: providerID + "\x00" + modelID

	// Flatten models and index.
	all := make([]models.ModelCard, 0)
	for _, models := range mr.Creators {
		all = append(all, models...)
	}
	sort.Slice(all, func(i, j int) bool {
		ai, aj := all[i].ID, all[j].ID
		if ai == "" && aj != "" {
			return false
		}
		if aj == "" && ai != "" {
			return true
		}
		return ai < aj
	})
	mr.allModels = all

	for _, m := range all {
		if m.ID != "" {
			mr.modelByID[m.ID] = m
		}

		if m.Model != "" {
			mr.modelsByName[m.Model] = append(mr.modelsByName[m.Model], m)
		}
		if t := strings.ToLower(strings.TrimSpace(m.Type)); t != "" {
			mr.modelsByType[t] = append(mr.modelsByType[t], m)
		}
		if s := strings.ToLower(strings.TrimSpace(m.Status)); s != "" {
			mr.modelsByStatus[s] = append(mr.modelsByStatus[s], m)
		}
		for _, tag := range m.Tags {
			tag = strings.ToLower(strings.TrimSpace(tag))
			if tag == "" {
				continue
			}
			mr.modelsByTag[tag] = append(mr.modelsByTag[tag], m)
		}
		if m.StructuredToolCalls {
			mr.modelsByFeature["structured_tool_calls"] = append(mr.modelsByFeature["structured_tool_calls"], m)
		}
		if m.SupportsImageInput {
			mr.modelsByFeature["supports_image_input"] = append(mr.modelsByFeature["supports_image_input"], m)
		}

		for _, off := range m.Providers {
			if off.ProviderID == "" {
				continue
			}
			pid := strings.ToLower(strings.TrimSpace(off.ProviderID))
			if pid == "" {
				continue
			}
			key := pid + "\x00" + m.ID
			if _, ok := seenProviderModel[key]; ok {
				continue
			}
			seenProviderModel[key] = struct{}{}
			mr.modelsByProvider[pid] = append(mr.modelsByProvider[pid], m)
		}

		// Build text search haystack + token index.
		if m.ID != "" {
			hay := strings.ToLower(strings.Join([]string{
				m.ID,
				m.Model,
				m.Name,
				m.Creator,
				m.Provider,
				m.Type,
				m.Status,
				m.Description,
				strings.Join(m.Tags, " "),
			}, " "))
			for _, off := range m.Providers {
				hay += " " + strings.ToLower(strings.TrimSpace(off.ProviderID))
				hay += " " + strings.ToLower(strings.TrimSpace(off.ProviderModelID))
			}
			mr.idToHaystack[m.ID] = hay
			for _, tok := range tokenize(hay) {
				s, ok := mr.tokenToIDs[tok]
				if !ok {
					s = make(map[string]struct{})
					mr.tokenToIDs[tok] = s
				}
				s[m.ID] = struct{}{}
			}
		}
	}

	// Deterministic ordering within indexes.
	for name := range mr.modelsByName {
		s := mr.modelsByName[name]
		sort.Slice(s, func(i, j int) bool { return s[i].ID < s[j].ID })
		mr.modelsByName[name] = s
	}
	for pid := range mr.modelsByProvider {
		s := mr.modelsByProvider[pid]
		sort.Slice(s, func(i, j int) bool { return s[i].ID < s[j].ID })
		mr.modelsByProvider[pid] = s
	}
	for tag := range mr.modelsByTag {
		s := mr.modelsByTag[tag]
		sort.Slice(s, func(i, j int) bool { return s[i].ID < s[j].ID })
		mr.modelsByTag[tag] = s
	}
	for t := range mr.modelsByType {
		s := mr.modelsByType[t]
		sort.Slice(s, func(i, j int) bool { return s[i].ID < s[j].ID })
		mr.modelsByType[t] = s
	}
	for sKey := range mr.modelsByStatus {
		s := mr.modelsByStatus[sKey]
		sort.Slice(s, func(i, j int) bool { return s[i].ID < s[j].ID })
		mr.modelsByStatus[sKey] = s
	}
	for f := range mr.modelsByFeature {
		s := mr.modelsByFeature[f]
		sort.Slice(s, func(i, j int) bool { return s[i].ID < s[j].ID })
		mr.modelsByFeature[f] = s
	}
}

type ModelSearchQuery struct {
	Text string

	ProviderID string
	Creator    string
	Type       string
	Status     string

	Tags        []string
	TagMatchAny bool // default true; if false, require all tags

	SupportsImageInput  *bool
	StructuredToolCalls *bool

	MinInputTokens int
	HasMinInput    bool
	MaxInputTokens int
	HasMaxInput    bool

	Offset int
	Limit  int // 0 means “no limit”
}

func (mr *ModelRegistry) SearchModels(q ModelSearchQuery) []models.ModelCard {
	text := strings.ToLower(strings.TrimSpace(q.Text))
	providerID := strings.ToLower(strings.TrimSpace(q.ProviderID))
	creator := strings.ToLower(strings.TrimSpace(q.Creator))
	typ := strings.ToLower(strings.TrimSpace(q.Type))
	status := strings.ToLower(strings.TrimSpace(q.Status))

	tagMatchAny := true
	if len(q.Tags) > 0 {
		tagMatchAny = q.TagMatchAny
	}
	wantTags := make([]string, 0, len(q.Tags))
	for _, t := range q.Tags {
		t = strings.ToLower(strings.TrimSpace(t))
		if t != "" {
			wantTags = append(wantTags, t)
		}
	}

	// Candidate selection: use token index when q is present; otherwise start from all.
	candidates := make([]models.ModelCard, 0)
	candidateIDs := make(map[string]struct{})
	queryTokens := []string(nil)
	if text != "" {
		queryTokens = tokenize(text)
		for _, tok := range queryTokens {
			for id := range mr.tokenToIDs[tok] {
				candidateIDs[id] = struct{}{}
			}
		}
		// If token index yields nothing, fall back to scanning all models.
		if len(candidateIDs) > 0 {
			candidates = make([]models.ModelCard, 0, len(candidateIDs))
			for id := range candidateIDs {
				m, ok := mr.modelByID[id]
				if ok {
					candidates = append(candidates, m)
				}
			}
		}
	}
	if len(candidates) == 0 {
		candidates = mr.GetAllModels()
	}

	type scored struct {
		m     models.ModelCard
		score int
	}
	scoredOut := make([]scored, 0, len(candidates))

	for _, m := range candidates {
		if creator != "" {
			if strings.ToLower(m.Creator) != creator && strings.ToLower(m.Provider) != creator {
				continue
			}
		}
		if providerID != "" && !modelHasOfferingProvider(m, providerID) {
			continue
		}
		if typ != "" && strings.ToLower(m.Type) != typ {
			continue
		}
		if status != "" && strings.ToLower(m.Status) != status {
			continue
		}
		if q.SupportsImageInput != nil && m.SupportsImageInput != *q.SupportsImageInput {
			continue
		}
		if q.StructuredToolCalls != nil && m.StructuredToolCalls != *q.StructuredToolCalls {
			continue
		}
		if q.HasMinInput && m.MaxInputTokens < q.MinInputTokens {
			continue
		}
		if q.HasMaxInput && m.MaxInputTokens > q.MaxInputTokens {
			continue
		}
		if len(wantTags) > 0 {
			tagSet := make(map[string]struct{}, len(m.Tags))
			for _, t := range m.Tags {
				tagSet[strings.ToLower(strings.TrimSpace(t))] = struct{}{}
			}
			if tagMatchAny {
				ok := false
				for _, want := range wantTags {
					if _, exists := tagSet[want]; exists {
						ok = true
						break
					}
				}
				if !ok {
					continue
				}
			} else {
				ok := true
				for _, want := range wantTags {
					if _, exists := tagSet[want]; !exists {
						ok = false
						break
					}
				}
				if !ok {
					continue
				}
			}
		}

		score := 0
		if text != "" && m.ID != "" {
			hay := mr.idToHaystack[m.ID]
			if strings.Contains(hay, text) {
				score += 10
			}
			// Boost exact-ish matches.
			if strings.EqualFold(m.ID, text) || strings.EqualFold(m.Model, text) {
				score += 50
			}
			// Token overlap.
			for _, tok := range queryTokens {
				if ids, ok := mr.tokenToIDs[tok]; ok {
					if _, ok := ids[m.ID]; ok {
						score++
					}
				}
			}
			// If query is present and we couldn't match by substring or tokens, drop it.
			if score == 0 {
				continue
			}
		}

		scoredOut = append(scoredOut, scored{m: m, score: score})
	}

	// Sort: if text search, rank by score desc; otherwise by ID.
	sort.Slice(scoredOut, func(i, j int) bool {
		if text != "" && scoredOut[i].score != scoredOut[j].score {
			return scoredOut[i].score > scoredOut[j].score
		}
		return scoredOut[i].m.ID < scoredOut[j].m.ID
	})

	// Pagination
	off := q.Offset
	if off < 0 {
		off = 0
	}
	if off >= len(scoredOut) {
		return []models.ModelCard{}
	}
	scoredOut = scoredOut[off:]

	if q.Limit > 0 && q.Limit < len(scoredOut) {
		scoredOut = scoredOut[:q.Limit]
	}

	out := make([]models.ModelCard, 0, len(scoredOut))
	for _, s := range scoredOut {
		out = append(out, s.m)
	}
	return out
}

func tokenize(s string) []string {
	s = strings.ToLower(s)
	out := make([]string, 0, 8)
	var b strings.Builder
	flush := func() {
		if b.Len() == 0 {
			return
		}
		tok := b.String()
		b.Reset()
		if len(tok) >= 2 {
			out = append(out, tok)
		}
	}
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			continue
		}
		flush()
	}
	flush()
	return out
}

func modelHasOfferingProvider(m models.ModelCard, providerID string) bool {
	for _, off := range m.Providers {
		if strings.EqualFold(off.ProviderID, providerID) {
			return true
		}
	}
	return false
}
