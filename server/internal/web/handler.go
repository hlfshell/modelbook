package web

import (
	"fmt"
	"html/template"
	"net/http"
	"sort"
	"strings"

	"modelbook/server/internal/models"
	"modelbook/server/internal/registry"
)

type WebHandler struct {
	registry *registry.ModelRegistry
}

func NewWebHandler(registry *registry.ModelRegistry) *WebHandler {
	return &WebHandler{registry: registry}
}

func (h *WebHandler) ServeHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	tmpl := template.Must(template.New("home").Parse(homeTemplate))

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *WebHandler) ServeBrowse(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.New("browse").Funcs(template.FuncMap{
		"formatCost": func(cost float64) string {
			return fmt.Sprintf("$%.4f", cost*1000000)
		},
		"firstProviderCosts": func(p []models.ProviderOffering) models.CostInfo {
			if len(p) == 0 {
				return models.CostInfo{}
			}
			return p[0].Costs
		},
		"join": func(items []string) string {
			return strings.Join(items, ", ")
		},
		"hasTag": func(tags []string, tag string) bool {
			for _, t := range tags {
				if t == tag {
					return true
				}
			}
			return false
		},
	}).Parse(browseTemplate))

	creators := h.registry.GetCreatorsList()
	sort.Strings(creators)

	var providerData []models.ProviderInfo
	for _, name := range creators {
		modelList, _ := h.registry.GetModelsByCreator(name)
		displayName := name
		providerData = append(providerData, models.ProviderInfo{
			ID:         name,
			Name:       displayName,
			ModelCount: len(modelList),
			Models:     modelList,
		})
	}

	data := struct {
		Providers []models.ProviderInfo
	}{
		Providers: providerData,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *WebHandler) ServeAPI(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.New("api").Parse(apiTemplate))

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *WebHandler) ServeCompare(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.New("compare").Funcs(template.FuncMap{
		"formatCost": func(cost float64) string {
			return fmt.Sprintf("$%.4f", cost*1000000)
		},
		"firstProviderCosts": func(p []models.ProviderOffering) models.CostInfo {
			if len(p) == 0 {
				return models.CostInfo{}
			}
			return p[0].Costs
		},
	}).Parse(compareTemplate))

	allModels := h.registry.GetAllModels()
	sort.Slice(allModels, func(i, j int) bool {
		return allModels[i].Model < allModels[j].Model
	})

	data := struct {
		AllModels []models.ModelCard
	}{
		AllModels: allModels,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

const sharedStyles = `
* {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
}

:root {
    --primary: #9333ea;
    --primary-dark: #7e22ce;
    --secondary: #a855f7;
    --success: #10b981;
    --warning: #f59e0b;
    --danger: #ef4444;
    --dark: #1f2937;
    --light: #f9fafb;
    --border: #e5e7eb;
}

body {
    font-family: 'Iceland', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
    line-height: 1.6;
    color: #333;
    background: var(--light);
}

nav {
    background: linear-gradient(135deg, var(--primary) 0%, var(--secondary) 100%);
    color: white;
    padding: 1rem 0;
    box-shadow: 0 2px 10px rgba(0,0,0,0.1);
    position: sticky;
    top: 0;
    z-index: 100;
}

.nav-container {
    max-width: 1400px;
    margin: 0 auto;
    padding: 0 2rem;
    display: flex;
    justify-content: space-between;
    align-items: center;
}

.nav-brand {
    font-size: 1.5rem;
    font-weight: 700;
    text-decoration: none;
    color: white;
    display: flex;
    align-items: center;
    font-family: 'Iceland', sans-serif;
    letter-spacing: 0.05em;
}

.nav-links {
    display: flex;
    gap: 2rem;
    list-style: none;
}

.nav-links a {
    color: white;
    text-decoration: none;
    font-weight: 500;
    transition: opacity 0.3s;
}

.nav-links a:hover {
    opacity: 0.8;
}

.container {
    max-width: 1400px;
    margin: 0 auto;
    padding: 2rem;
}

.hero {
    text-align: center;
    padding: 4rem 2rem;
    background: white;
    border-radius: 16px;
    margin-bottom: 3rem;
    box-shadow: 0 4px 20px rgba(0,0,0,0.05);
}

.hero h1 {
    font-size: 3rem;
    margin-bottom: 1rem;
    background: linear-gradient(135deg, var(--primary) 0%, var(--secondary) 100%);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
}

.hero p {
    font-size: 1.2rem;
    color: #666;
    max-width: 800px;
    margin: 0 auto 2rem;
}

.stats-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
    gap: 2rem;
    margin: 3rem 0;
}

.stat-card {
    background: white;
    padding: 2rem;
    border-radius: 12px;
    text-align: center;
    box-shadow: 0 2px 10px rgba(0,0,0,0.05);
    transition: transform 0.3s;
}

.stat-card:hover {
    transform: translateY(-4px);
}

.stat-number {
    font-size: 3rem;
    font-weight: 700;
    background: linear-gradient(135deg, var(--primary) 0%, var(--secondary) 100%);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
}

.stat-label {
    color: #666;
    font-size: 1.1rem;
    margin-top: 0.5rem;
}

.btn {
    display: inline-block;
    padding: 0.75rem 1.5rem;
    background: linear-gradient(135deg, var(--primary) 0%, var(--secondary) 100%);
    color: white;
    text-decoration: none;
    border-radius: 8px;
    font-weight: 600;
    transition: transform 0.3s, box-shadow 0.3s;
    border: none;
    cursor: pointer;
}

.btn:hover {
    transform: translateY(-2px);
            box-shadow: 0 4px 12px rgba(147, 51, 234, 0.3);
}

.btn-secondary {
    background: white;
    color: var(--primary);
    border: 2px solid var(--primary);
}

.section {
    background: white;
    border-radius: 16px;
    padding: 2rem;
    margin-bottom: 2rem;
    box-shadow: 0 2px 10px rgba(0,0,0,0.05);
}

.section h2 {
    font-size: 2rem;
    margin-bottom: 1.5rem;
    color: var(--dark);
}

.feature-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
    gap: 2rem;
    margin-top: 2rem;
}

.feature-card {
    padding: 1.5rem;
    border-radius: 12px;
    background: var(--light);
    border-left: 4px solid var(--primary);
}

.feature-card h3 {
    color: var(--primary);
    margin-bottom: 0.5rem;
}

footer {
    background: var(--dark);
    color: white;
    padding: 3rem 0 2rem;
    margin-top: 4rem;
}

.footer-content {
    max-width: 1400px;
    margin: 0 auto;
    padding: 0 2rem;
    text-align: center;
}

@media (max-width: 768px) {
    .hero h1 {
        font-size: 2rem;
    }

    .nav-links {
        gap: 1rem;
    }

    .stats-grid {
        grid-template-columns: 1fr;
    }
}
`

const homeTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Modelbook - AI Model API</title>
    <link rel="icon" type="image/x-icon" href="/favicon.ico">
    <link rel="preconnect" href="https://fonts.googleapis.com">
    <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
    <link href="https://fonts.googleapis.com/css2?family=Iceland&display=swap" rel="stylesheet">
    <style>` + sharedStyles + `
        .search-section {
            background: white;
            padding: 3rem 2rem;
            border-radius: 16px;
            margin-bottom: 2rem;
            box-shadow: 0 2px 10px rgba(0,0,0,0.05);
        }

        .search-section h1 {
            font-size: 2.5rem;
            margin-bottom: 1rem;
            background: linear-gradient(135deg, var(--primary) 0%, var(--secondary) 100%);
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
            background-clip: text;
            text-align: center;
        }

        .search-section p {
            text-align: center;
            color: #666;
            font-size: 1.1rem;
            margin-bottom: 2rem;
        }

        .search-box {
            width: 100%;
            max-width: 600px;
            margin: 0 auto;
            padding: 1rem 1.5rem;
            border: 2px solid var(--border);
            border-radius: 8px;
            font-size: 1rem;
            transition: border-color 0.3s;
            display: block;
        }

        .search-box:focus {
            outline: none;
            border-color: var(--primary);
        }

        .api-info {
            background: white;
            padding: 2rem;
            border-radius: 16px;
            margin-bottom: 2rem;
            box-shadow: 0 2px 10px rgba(0,0,0,0.05);
        }

        .api-info h2 {
            font-size: 1.5rem;
            margin-bottom: 1rem;
            color: var(--dark);
        }

        .code-block {
            background: var(--dark);
            color: #fff;
            padding: 1.5rem;
            border-radius: 8px;
            font-family: 'Courier New', monospace;
            overflow-x: auto;
            margin-top: 1rem;
        }

        .code-comment {
            color: #10b981;
        }
    </style>
</head>
<body>
    <nav>
        <div class="nav-container">
            <a href="/" class="nav-brand">
                <img src="/logo.png" alt="Modelbook" style="height: 48px; vertical-align: middle; margin-right: 0.75rem;">
                <span>Modelbook</span>
            </a>
            <ul class="nav-links">
                <li><a href="/">Home</a></li>
                <li><a href="/browse">Browse</a></li>
                <li><a href="/api-docs">Docs</a></li>
                <li><a href="/api/docs">Swagger</a></li>
            </ul>
        </div>
    </nav>

    <div class="container">
        <div class="search-section">
            <div style="text-align: center; margin-bottom: 2rem;">
                <img src="/logo.png" alt="Modelbook" style="height: 120px; margin-bottom: 1rem;">
                <h1>Modelbook API</h1>
            </div>
            <p>RESTful API for AI model metadata • JSON & YAML • OpenAPI 3.0</p>
            <input type="text" id="searchBox" class="search-box" placeholder="Search models by name, provider, or tag..." onkeypress="if(event.key==='Enter') window.location.href='/browse?q=' + encodeURIComponent(this.value)">
        </div>

        <div class="api-info">
            <h2>Quick Start</h2>
            <p style="color: #666; margin-bottom: 1rem;">Get started with the API in seconds:</p>

            <div class="code-block">
                <div class="code-comment"># List all models</div>
                <div>curl https://api.modelbook.dev/api/models</div>
                <br>
                <div class="code-comment"># Get specific model</div>
                <div>curl https://api.modelbook.dev/api/models/gpt-4o</div>
                <br>
                <div class="code-comment"># Filter by tag</div>
                <div>curl "https://api.modelbook.dev/api/models?tag=vision"</div>
                <br>
                <div class="code-comment"># YAML format</div>
                <div>curl "https://api.modelbook.dev/api/models?format=yaml"</div>
                <br>
                <div class="code-comment"># Compare models</div>
                <div>curl "https://api.modelbook.dev/api/compare?models=gpt-4o&models=claude-3-opus-20240229"</div>
            </div>

            <div style="margin-top: 1.5rem; display: flex; gap: 1rem; flex-wrap: wrap;">
                <a href="/browse" class="btn">Browse Models</a>
                <a href="/api-docs" class="btn btn-secondary">Full Documentation</a>
                <a href="/api/openapi.json" class="btn btn-secondary" target="_blank">OpenAPI Spec</a>
            </div>
        </div>
    </div>

    <footer>
        <div class="footer-content">
            <p style="margin-bottom: 0.5rem;">Modelbook - AI Model API</p>
            <p style="opacity: 0.7; font-size: 0.9rem;">RESTful API • JSON & YAML support • OpenAPI 3.0</p>
            <p style="margin-top: 1rem; opacity: 0.5; font-size: 0.85rem;">
                <a href="/api/openapi.json" style="color: white; margin: 0 0.5rem;">OpenAPI JSON</a> •
                <a href="/api/openapi.yaml" style="color: white; margin: 0 0.5rem;">OpenAPI YAML</a> •
                <a href="/api/docs" style="color: white; margin: 0 0.5rem;">Swagger UI</a>
            </p>
        </div>
    </footer>
</body>
</html>`

const browseTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Browse Models - Modelbook</title>
    <link rel="icon" type="image/x-icon" href="/favicon.ico">
    <link rel="preconnect" href="https://fonts.googleapis.com">
    <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
    <link href="https://fonts.googleapis.com/css2?family=Iceland&display=swap" rel="stylesheet">
    <style>` + sharedStyles + `
        .models-grid {
            display: grid;
            grid-template-columns: repeat(auto-fill, minmax(350px, 1fr));
            gap: 1.5rem;
            margin-top: 1.5rem;
        }

        .model-card {
            background: var(--light);
            border-radius: 12px;
            padding: 1.5rem;
            transition: all 0.3s ease;
            border: 2px solid transparent;
        }

        .model-card:hover {
            transform: translateY(-4px);
            box-shadow: 0 8px 20px rgba(102, 126, 234, 0.15);
            border-color: var(--primary);
        }

        .model-name {
            font-size: 1.2rem;
            font-weight: 600;
            color: var(--dark);
            margin-bottom: 0.5rem;
        }

        .model-description {
            color: #666;
            font-size: 0.9rem;
            margin-bottom: 1rem;
            line-height: 1.5;
        }

        .model-specs {
            display: grid;
            gap: 0.75rem;
        }

        .spec-row {
            display: flex;
            justify-content: space-between;
            align-items: center;
            padding: 0.5rem;
            background: white;
            border-radius: 6px;
            font-size: 0.85rem;
        }

        .spec-label {
            font-weight: 600;
            color: var(--primary);
        }

        .spec-value {
            color: var(--dark);
        }

        .costs {
            display: grid;
            gap: 0.5rem;
            margin-top: 0.75rem;
        }

        .cost-item {
            display: flex;
            justify-content: space-between;
            padding: 0.4rem;
            background: white;
            border-radius: 6px;
            font-size: 0.85rem;
        }

        .cost-label {
            color: var(--primary);
            font-weight: 600;
        }

        .cost-value {
            font-family: 'Courier New', monospace;
            color: var(--dark);
        }

        .tags {
            display: flex;
            flex-wrap: wrap;
            gap: 0.5rem;
            margin-top: 1rem;
        }

        .tag {
            background: var(--primary);
            color: white;
            padding: 0.25rem 0.75rem;
            border-radius: 12px;
            font-size: 0.75rem;
            font-weight: 500;
        }

        .features {
            display: flex;
            gap: 1rem;
            margin-top: 1rem;
            padding-top: 1rem;
            border-top: 1px solid var(--border);
        }

        .feature {
            display: flex;
            align-items: center;
            gap: 0.3rem;
            font-size: 0.8rem;
            color: #666;
        }

        .feature.enabled {
            color: var(--success);
        }

        .provider-section {
            margin-bottom: 3rem;
        }

        .provider-header {
            display: flex;
            align-items: center;
            margin-bottom: 1.5rem;
            padding-bottom: 0.75rem;
            border-bottom: 3px solid var(--primary);
        }

        .provider-name {
            font-size: 1.8rem;
            font-weight: 700;
            color: var(--primary);
            text-transform: capitalize;
        }

        .model-count {
            margin-left: auto;
            background: var(--primary);
            color: white;
            padding: 0.25rem 1rem;
            border-radius: 20px;
            font-size: 0.9rem;
        }

        .filter-bar {
            background: white;
            padding: 1.5rem;
            border-radius: 12px;
            margin-bottom: 2rem;
            box-shadow: 0 2px 10px rgba(0,0,0,0.05);
        }

        .search-box {
            width: 100%;
            padding: 0.75rem 1rem;
            border: 2px solid var(--border);
            border-radius: 8px;
            font-size: 1rem;
            transition: border-color 0.3s;
        }

        .search-box:focus {
            outline: none;
            border-color: var(--primary);
        }
    </style>
</head>
<body>
    <nav>
        <div class="nav-container">
            <a href="/" class="nav-brand">📚 Modelbook</a>
            <ul class="nav-links">
                <li><a href="/">Home</a></li>
                <li><a href="/browse">Browse</a></li>
                <li><a href="/compare">Compare</a></li>
                <li><a href="/api-docs">Docs</a></li>
                <li><a href="/api/docs">Swagger</a></li>
            </ul>
        </div>
    </nav>

    <div class="container">
        <div class="section">
            <h1>Browse Models</h1>
            <p style="color: #666; margin-bottom: 1rem;">Search and explore AI models by name, provider, or capabilities</p>

            <div class="filter-bar">
                <input type="text" id="searchBox" class="search-box" placeholder="Search models by name, provider, or tag...">
            </div>
        </div>

        <div id="modelsContainer">
            {{range .Providers}}
            <div class="provider-section" data-provider="{{.ID}}">
                <div class="provider-header">
                    <h2 class="provider-name">{{.Name}}</h2>
                    <span class="model-count">{{len .Models}} models</span>
                </div>

                <div class="models-grid">
                    {{range .Models}}
                    <div class="model-card" data-model-name="{{.Model}}" data-tags="{{join .Tags ","}}">
                        <div class="model-name">{{.Model}}</div>
                        <div class="model-description">{{.Description}}</div>

                        <div class="model-specs">
                            <div class="spec-row">
                                <span class="spec-label">Max Input</span>
                                <span class="spec-value">{{.MaxInputTokens}} tokens</span>
                            </div>
                            {{if gt .MaxOutputTokens 0}}
                            <div class="spec-row">
                                <span class="spec-label">Max Output</span>
                                <span class="spec-value">{{.MaxOutputTokens}} tokens</span>
                            </div>
                            {{end}}
                        </div>

                        {{$c := firstProviderCosts .Providers}}
                        <div class="costs">
                            <div class="cost-item">
                                <span class="cost-label">Input</span>
                                <span class="cost-value">{{formatCost $c.Input}}/1M tokens</span>
                            </div>
                            <div class="cost-item">
                                <span class="cost-label">Output</span>
                                <span class="cost-value">{{formatCost $c.Output}}/1M tokens</span>
                            </div>
                            {{if gt $c.Reasoning 0.0}}
                            <div class="cost-item">
                                <span class="cost-label">Reasoning</span>
                                <span class="cost-value">{{formatCost $c.Reasoning}}/1M tokens</span>
                            </div>
                            {{end}}
                        </div>

                        <div class="features">
                            <div class="feature {{if .StructuredToolCalls}}enabled{{end}}">
                                <span>{{if .StructuredToolCalls}}✓{{else}}✗{{end}}</span>
                                <span>Tools</span>
                            </div>
                            <div class="feature {{if .SupportsImageInput}}enabled{{end}}">
                                <span>{{if .SupportsImageInput}}✓{{else}}✗{{end}}</span>
                                <span>Vision</span>
                            </div>
                            {{if hasTag .Tags "reasoning"}}
                            <div class="feature enabled">
                                <span>✓</span>
                                <span>Reasoning</span>
                            </div>
                            {{end}}
                        </div>

                        {{if .Tags}}
                        <div class="tags">
                            {{range .Tags}}
                            <span class="tag">{{.}}</span>
                            {{end}}
                        </div>
                        {{end}}
                    </div>
                    {{end}}
                </div>
            </div>
            {{end}}
        </div>
    </div>

    <footer>
        <div class="footer-content">
            <p>Modelbook - AI Model API</p>
        </div>
    </footer>

    <script>
        const searchBox = document.getElementById('searchBox');
        const modelCards = document.querySelectorAll('.model-card');
        const providerSections = document.querySelectorAll('.provider-section');

        searchBox.addEventListener('input', (e) => {
            const searchTerm = e.target.value.toLowerCase();

            modelCards.forEach(card => {
                const modelName = card.dataset.modelName.toLowerCase();
                const tags = card.dataset.tags.toLowerCase();
                const provider = card.closest('.provider-section').dataset.provider.toLowerCase();
                const description = card.querySelector('.model-description').textContent.toLowerCase();

                const matches = modelName.includes(searchTerm) ||
                               tags.includes(searchTerm) ||
                               provider.includes(searchTerm) ||
                               description.includes(searchTerm);

                card.style.display = matches ? '' : 'none';
            });

            providerSections.forEach(section => {
                const visibleCards = section.querySelectorAll('.model-card[style=""]').length;
                section.style.display = visibleCards > 0 ? '' : 'none';
            });
        });
    </script>
</body>
</html>`

const apiTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>API Documentation - Modelbook</title>
    <link rel="icon" type="image/x-icon" href="/favicon.ico">
    <link rel="preconnect" href="https://fonts.googleapis.com">
    <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
    <link href="https://fonts.googleapis.com/css2?family=Iceland&display=swap" rel="stylesheet">
    <style>` + sharedStyles + `
        .endpoint {
            background: var(--light);
            padding: 1.5rem;
            border-radius: 8px;
            margin-bottom: 1.5rem;
            border-left: 4px solid var(--primary);
        }

        .method {
            display: inline-block;
            padding: 0.25rem 0.75rem;
            background: var(--success);
            color: white;
            border-radius: 4px;
            font-weight: bold;
            font-size: 0.85rem;
            margin-right: 0.5rem;
        }

        .path {
            font-family: 'Courier New', monospace;
            color: var(--primary);
            font-weight: 600;
            font-size: 1.1rem;
        }

        .endpoint-desc {
            margin-top: 0.75rem;
            color: #666;
            line-height: 1.6;
        }

        .code-block {
            background: var(--dark);
            color: #fff;
            padding: 1.5rem;
            border-radius: 8px;
            font-family: 'Courier New', monospace;
            overflow-x: auto;
            margin: 1rem 0;
        }

        .code-comment {
            color: #10b981;
        }

        .params {
            margin-top: 1rem;
        }

        .param {
            background: white;
            padding: 0.75rem;
            border-radius: 6px;
            margin-top: 0.5rem;
            font-size: 0.9rem;
        }

        .param-name {
            font-family: 'Courier New', monospace;
            color: var(--primary);
            font-weight: 600;
        }

        .param-type {
            color: #666;
            font-style: italic;
        }

        .tabs {
            display: flex;
            gap: 0.5rem;
            margin-bottom: 1rem;
        }

        .tab {
            padding: 0.75rem 1.5rem;
            background: var(--light);
            border: none;
            border-radius: 8px 8px 0 0;
            cursor: pointer;
            font-weight: 600;
            transition: all 0.3s;
        }

        .tab.active {
            background: white;
            color: var(--primary);
            box-shadow: 0 -2px 10px rgba(0,0,0,0.05);
        }

        .tab-content {
            display: none;
        }

        .tab-content.active {
            display: block;
        }
    </style>
</head>
<body>
    <nav>
        <div class="nav-container">
            <a href="/" class="nav-brand">📚 Modelbook</a>
            <ul class="nav-links">
                <li><a href="/">Home</a></li>
                <li><a href="/browse">Browse</a></li>
                <li><a href="/compare">Compare</a></li>
                <li><a href="/api-docs">Docs</a></li>
                <li><a href="/api/docs">Swagger</a></li>
            </ul>
        </div>
    </nav>

    <div class="container">
        <div class="section">
            <h1>API Documentation</h1>
            <p style="color: #666; margin-bottom: 1rem;">Complete RESTful API for accessing AI model information</p>

            <div class="feature-grid" style="margin-top: 2rem;">
                <div class="feature-card">
                    <h3>🔄 Dual Format</h3>
                    <p>All endpoints support both JSON and YAML. Use <code>?format=yaml</code> or set <code>Accept: application/yaml</code></p>
                </div>
                <div class="feature-card">
                    <h3>🌐 CORS Enabled</h3>
                    <p>Cross-origin requests allowed. Integrate from any domain.</p>
                </div>
                <div class="feature-card">
                    <h3>📖 OpenAPI Spec</h3>
                    <p>Full OpenAPI 3.0 specification available for code generation.</p>
                </div>
            </div>
        </div>

        <div class="section">
            <h2>Base URL</h2>
            <div class="code-block">http://localhost:8080</div>
        </div>

        <div class="section">
            <h2>Endpoints</h2>

            <div class="endpoint">
                <div><span class="method">GET</span><span class="path">/api/providers</span></div>
                <div class="endpoint-desc">
                    <p>Returns a list of all AI providers with their complete model listings.</p>

                    <h4 style="margin-top: 1rem; color: var(--dark);">Parameters</h4>
                    <div class="params">
                        <div class="param">
                            <span class="param-name">format</span>
                            <span class="param-type">(query, optional)</span> - Response format: <code>json</code> or <code>yaml</code>
                        </div>
                    </div>

                    <h4 style="margin-top: 1rem; color: var(--dark);">Example</h4>
                    <div class="code-block">
                        <div class="code-comment"># JSON response</div>
                        curl http://localhost:8080/api/providers
                        <br><br>
                        <div class="code-comment"># YAML response</div>
                        curl http://localhost:8080/api/providers?format=yaml
                    </div>
                </div>
            </div>

            <div class="endpoint">
                <div><span class="method">GET</span><span class="path">/api/models</span></div>
                <div class="endpoint-desc">
                    <p>Returns all models from all providers. Optionally filter by tags.</p>

                    <h4 style="margin-top: 1rem; color: var(--dark);">Parameters</h4>
                    <div class="params">
                        <div class="param">
                            <span class="param-name">tag</span>
                            <span class="param-type">(query, optional)</span> - Filter by tag (e.g., <code>vision</code>, <code>multimodal</code>, <code>fast</code>)
                        </div>
                        <div class="param">
                            <span class="param-name">format</span>
                            <span class="param-type">(query, optional)</span> - Response format: <code>json</code> or <code>yaml</code>
                        </div>
                    </div>

                    <h4 style="margin-top: 1rem; color: var(--dark);">Examples</h4>
                    <div class="code-block">
                        <div class="code-comment"># All models</div>
                        curl http://localhost:8080/api/models
                        <br><br>
                        <div class="code-comment"># Vision-capable models only</div>
                        curl http://localhost:8080/api/models?tag=vision
                        <br><br>
                        <div class="code-comment"># Fast/affordable models</div>
                        curl http://localhost:8080/api/models?tag=fast
                    </div>
                </div>
            </div>

            <div class="endpoint">
                <div><span class="method">GET</span><span class="path">/api/models/{model_name}</span></div>
                <div class="endpoint-desc">
                    <p>Get detailed information about a specific model.</p>

                    <h4 style="margin-top: 1rem; color: var(--dark);">Parameters</h4>
                    <div class="params">
                        <div class="param">
                            <span class="param-name">model_name</span>
                            <span class="param-type">(path, required)</span> - The model identifier (e.g., <code>gpt-4o</code>, <code>claude-3-opus-20240229</code>)
                        </div>
                        <div class="param">
                            <span class="param-name">format</span>
                            <span class="param-type">(query, optional)</span> - Response format
                        </div>
                    </div>

                    <h4 style="margin-top: 1rem; color: var(--dark);">Examples</h4>
                    <div class="code-block">
                        curl http://localhost:8080/api/models/gpt-4o
                        <br><br>
                        curl http://localhost:8080/api/models/claude-3-opus-20240229?format=yaml
                    </div>
                </div>
            </div>

            <div class="endpoint">
                <div><span class="method">GET</span><span class="path">/api/providers/{provider}/models</span></div>
                <div class="endpoint-desc">
                    <p>Get all models for a specific provider.</p>

                    <h4 style="margin-top: 1rem; color: var(--dark);">Parameters</h4>
                    <div class="params">
                        <div class="param">
                            <span class="param-name">provider</span>
                            <span class="param-type">(path, required)</span> - Provider name (e.g., <code>openai</code>, <code>anthropic</code>, <code>google</code>)
                        </div>
                    </div>

                    <h4 style="margin-top: 1rem; color: var(--dark);">Examples</h4>
                    <div class="code-block">
                        curl http://localhost:8080/api/providers/openai/models
                        <br><br>
                        curl http://localhost:8080/api/providers/anthropic/models
                    </div>
                </div>
            </div>

            <div class="endpoint">
                <div><span class="method">GET</span><span class="path">/api/compare</span></div>
                <div class="endpoint-desc">
                    <p>Compare multiple models side by side.</p>

                    <h4 style="margin-top: 1rem; color: var(--dark);">Parameters</h4>
                    <div class="params">
                        <div class="param">
                            <span class="param-name">models</span>
                            <span class="param-type">(query, required, repeatable)</span> - Model names to compare (specify multiple times)
                        </div>
                    </div>

                    <h4 style="margin-top: 1rem; color: var(--dark);">Example</h4>
                    <div class="code-block">
                        curl "http://localhost:8080/api/compare?models=gpt-4o&models=claude-3-opus-20240229&models=gemini-pro"
                    </div>
                </div>
            </div>
        </div>

        <div class="section">
            <h2>Response Format</h2>
            <p style="margin-bottom: 1rem;">All endpoints return data in this structure:</p>

            <div class="tabs">
                <button class="tab active" onclick="showTab('json')">JSON Example</button>
                <button class="tab" onclick="showTab('yaml')">YAML Example</button>
            </div>

            <div id="json" class="tab-content active">
                <div class="code-block">
{
  "id": "openai:gpt-4o",
  "name": "OpenAI: GPT-4o",
  "creator": "OpenAI",
  "model": "gpt-4o",
  "provider": "openai",
  "type": "llm",
  "status": "active",
  "max_input_tokens": 128000,
  "max_output_tokens": 16384,
  "description": "GPT-4o is OpenAI's advanced multimodal model...",
  "structured_tool_calls": true,
  "supports_image_input": true,
  "reasoning": false,
  "providers": [
    {
      "provider_id": "openai",
      "provider_model_id": "gpt-4o",
      "costs": { "currency": "USD", "input": 0.0000025, "output": 0.00001 }
    },
    {
      "provider_id": "openrouter",
      "provider_model_id": "openai/gpt-4o",
      "costs": { "currency": "USD", "input": 0.0000029, "output": 0.000011 }
    }
  ],
  "tags": ["vision", "coding"]
}
                </div>
            </div>

            <div id="yaml" class="tab-content">
                <div class="code-block">
id: openai:gpt-4o
name: "OpenAI: GPT-4o"
creator: OpenAI
model: gpt-4o
provider: openai
type: llm
status: active
max_input_tokens: 128000
max_output_tokens: 16384
description: "GPT-4o is OpenAI's advanced multimodal model..."
structured_tool_calls: true
supports_image_input: true
providers:
  - provider_id: openai
    provider_model_id: gpt-4o
    costs:
      currency: USD
      input: 0.0000025
      output: 0.00001
  - provider_id: openrouter
    provider_model_id: openai/gpt-4o
    costs:
      currency: USD
      input: 0.0000029
      output: 0.000011
tags:
  - vision
  - coding
                </div>
            </div>
        </div>

        <div class="section">
            <h2>OpenAPI Specification</h2>
            <p style="margin-bottom: 1rem;">Generate client libraries in any language using our OpenAPI spec:</p>

            <div class="feature-grid">
                <div class="feature-card">
                    <h3>📄 JSON Format</h3>
                    <p><a href="/api/openapi.json" style="color: var(--primary);">/api/openapi.json</a></p>
                </div>
                <div class="feature-card">
                    <h3>📝 YAML Format</h3>
                    <p><a href="/api/openapi.yaml" style="color: var(--primary);">/api/openapi.yaml</a></p>
                </div>
                <div class="feature-card">
                    <h3>🎨 Swagger UI</h3>
                    <p><a href="/api/docs" style="color: var(--primary);">/api/docs</a> - Interactive testing</p>
                </div>
            </div>
        </div>
    </div>

    <footer>
        <div class="footer-content">
            <p>Modelbook - RESTful API Documentation</p>
        </div>
    </footer>

    <script>
        function showTab(tabName) {
            const tabs = document.querySelectorAll('.tab');
            const contents = document.querySelectorAll('.tab-content');

            tabs.forEach(tab => tab.classList.remove('active'));
            contents.forEach(content => content.classList.remove('active'));

            event.target.classList.add('active');
            document.getElementById(tabName).classList.add('active');
        }
    </script>
</body>
</html>`

const compareTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Compare Models - Modelbook</title>
    <link rel="icon" type="image/x-icon" href="/favicon.ico">
    <link rel="preconnect" href="https://fonts.googleapis.com">
    <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
    <link href="https://fonts.googleapis.com/css2?family=Iceland&display=swap" rel="stylesheet">
    <style>` + sharedStyles + `
        .selector-section {
            background: white;
            padding: 2rem;
            border-radius: 12px;
            margin-bottom: 2rem;
        }

        .model-selector {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
            gap: 1rem;
            margin-top: 1rem;
        }

        .model-option {
            padding: 1rem;
            background: var(--light);
            border: 2px solid var(--border);
            border-radius: 8px;
            cursor: pointer;
            transition: all 0.3s;
            text-align: center;
        }

        .model-option:hover {
            border-color: var(--primary);
        }

        .model-option.selected {
            background: linear-gradient(135deg, var(--primary) 0%, var(--secondary) 100%);
            color: white;
            border-color: var(--primary);
        }

        .comparison-table {
            background: white;
            border-radius: 12px;
            overflow: hidden;
            margin-top: 2rem;
            display: none;
        }

        .comparison-table.active {
            display: block;
        }

        table {
            width: 100%;
            border-collapse: collapse;
        }

        th, td {
            padding: 1rem;
            text-align: left;
            border-bottom: 1px solid var(--border);
        }

        th {
            background: var(--light);
            font-weight: 600;
            color: var(--dark);
        }

        tr:hover {
            background: var(--light);
        }

        .winner {
            background: #dcfce7;
            font-weight: 600;
        }

        .compare-btn {
            margin-top: 1rem;
            width: 100%;
        }

        .selected-count {
            color: var(--primary);
            font-weight: 600;
        }
    </style>
</head>
<body>
    <nav>
        <div class="nav-container">
            <a href="/" class="nav-brand">📚 Modelbook</a>
            <ul class="nav-links">
                <li><a href="/">Home</a></li>
                <li><a href="/browse">Browse</a></li>
                <li><a href="/compare">Compare</a></li>
                <li><a href="/api-docs">Docs</a></li>
                <li><a href="/api/docs">Swagger</a></li>
            </ul>
        </div>
    </nav>

    <div class="container">
        <div class="section">
            <h1>Compare Models</h1>
            <p style="color: #666;">Select 2-5 models to compare side by side</p>
        </div>

        <div class="selector-section">
            <h2>Select Models <span class="selected-count" id="selectedCount">(0 selected)</span></h2>
            <div class="model-selector" id="modelSelector">
                {{range .AllModels}}
                <div class="model-option"
                     data-model="{{.Model}}"
                     data-provider="{{.Provider}}"
                     data-context="{{.MaxInputTokens}}"
                     data-input-cost="{{(firstProviderCosts .Providers).Input}}"
                     data-output-cost="{{(firstProviderCosts .Providers).Output}}"
                     data-tools="{{.StructuredToolCalls}}"
                     data-vision="{{.SupportsImageInput}}"
                     onclick="toggleModel(this)">
                    <div style="font-weight: 600;">{{.Model}}</div>
                    <div style="font-size: 0.85rem; opacity: 0.8; text-transform: capitalize;">{{.Provider}}</div>
                </div>
                {{end}}
            </div>
            <button class="btn compare-btn" id="compareBtn" onclick="showComparison()" disabled>Compare Selected Models</button>
        </div>

        <div class="comparison-table" id="comparisonTable">
            <table>
                <thead>
                    <tr>
                        <th>Feature</th>
                        <th id="model1Header"></th>
                        <th id="model2Header"></th>
                        <th id="model3Header" style="display: none;"></th>
                        <th id="model4Header" style="display: none;"></th>
                        <th id="model5Header" style="display: none;"></th>
                    </tr>
                </thead>
                <tbody id="comparisonBody">
                </tbody>
            </table>
        </div>
    </div>

    <footer>
        <div class="footer-content">
            <p>Modelbook - Model Comparison Tool</p>
        </div>
    </footer>

    <script>
        let selectedModels = [];

        function toggleModel(element) {
            const modelData = {
                name: element.dataset.model,
                provider: element.dataset.provider,
                context: parseInt(element.dataset.context),
                inputCost: parseFloat(element.dataset.inputCost),
                outputCost: parseFloat(element.dataset.outputCost),
                tools: element.dataset.tools === 'true',
                vision: element.dataset.vision === 'true'
            };

            const index = selectedModels.findIndex(m => m.name === modelData.name);

            if (index > -1) {
                selectedModels.splice(index, 1);
                element.classList.remove('selected');
            } else if (selectedModels.length < 5) {
                selectedModels.push(modelData);
                element.classList.add('selected');
            }

            document.getElementById('selectedCount').textContent = '(' + selectedModels.length + ' selected)';
            document.getElementById('compareBtn').disabled = selectedModels.length < 2;
        }

        function formatCost(cost) {
            return '$' + (cost * 1000000).toFixed(4);
        }

        function showComparison() {
            if (selectedModels.length < 2) return;

            // Show headers
            for (let i = 0; i < 5; i++) {
                const header = document.getElementById('model' + (i + 1) + 'Header');
                if (i < selectedModels.length) {
                    header.textContent = selectedModels[i].name;
                    header.style.display = '';
                } else {
                    header.style.display = 'none';
                }
            }

            // Build comparison rows
            const tbody = document.getElementById('comparisonBody');
            tbody.innerHTML = '';

            // Provider row
            let row = '<tr><td><strong>Provider</strong></td>';
            selectedModels.forEach(m => {
                row += '<td style="text-transform: capitalize;">' + m.provider + '</td>';
            });
            row += '</tr>';
            tbody.innerHTML += row;

            // Input tokens row
            row = '<tr><td><strong>Max Input Tokens</strong></td>';
            const maxContext = Math.max(...selectedModels.map(m => m.context));
            selectedModels.forEach(m => {
                const isWinner = m.context === maxContext;
                row += '<td class="' + (isWinner ? 'winner' : '') + '">' + m.context.toLocaleString() + '</td>';
            });
            row += '</tr>';
            tbody.innerHTML += row;

            // Input cost row
            row = '<tr><td><strong>Input Cost (per 1M tokens)</strong></td>';
            const minInput = Math.min(...selectedModels.map(m => m.inputCost));
            selectedModels.forEach(m => {
                const isWinner = m.inputCost === minInput;
                row += '<td class="' + (isWinner ? 'winner' : '') + '">' + formatCost(m.inputCost) + '</td>';
            });
            row += '</tr>';
            tbody.innerHTML += row;

            // Output cost row
            row = '<tr><td><strong>Output Cost (per 1M tokens)</strong></td>';
            const minOutput = Math.min(...selectedModels.map(m => m.outputCost));
            selectedModels.forEach(m => {
                const isWinner = m.outputCost === minOutput;
                row += '<td class="' + (isWinner ? 'winner' : '') + '">' + formatCost(m.outputCost) + '</td>';
            });
            row += '</tr>';
            tbody.innerHTML += row;

            // Tool support row
            row = '<tr><td><strong>Tool/Function Calling</strong></td>';
            selectedModels.forEach(m => {
                row += '<td>' + (m.tools ? '✓ Yes' : '✗ No') + '</td>';
            });
            row += '</tr>';
            tbody.innerHTML += row;

            // Vision support row
            row = '<tr><td><strong>Vision Capabilities</strong></td>';
            selectedModels.forEach(m => {
                row += '<td>' + (m.vision ? '✓ Yes' : '✗ No') + '</td>';
            });
            row += '</tr>';
            tbody.innerHTML += row;

            document.getElementById('comparisonTable').classList.add('active');
            document.getElementById('comparisonTable').scrollIntoView({ behavior: 'smooth' });
        }
    </script>
</body>
</html>`
