package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"modelbook/server/internal/api"
	"modelbook/server/internal/openapi"
	"modelbook/server/internal/registry"
	"modelbook/server/internal/web"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	reg := registry.NewModelRegistry()
	// Default to embedded data (self-contained binary). For local development you can
	// override with MODEL_CARDS_DATA_DIR to load YAML from disk.
	if dir := strings.TrimSpace(os.Getenv("MODEL_CARDS_DATA_DIR")); dir != "" {
		if err := reg.LoadAllProviders(dir); err != nil {
			log.Fatalf("Failed to load model data from MODEL_CARDS_DATA_DIR=%s: %v", dir, err)
		}
	} else {
		// Load from current working directory (typically repo root)
		// For embedded builds, a build script can handle embedding separately
		if err := reg.LoadAllProviders("."); err != nil {
			log.Fatalf("Failed to load embedded model data: %v", err)
		}
	}

	log.Printf("Loaded %d creators, %d providers, with %d total models",
		len(reg.GetCreatorsList()),
		len(reg.GetProviderIDs()),
		len(reg.GetAllModels()))

	apiHandler := api.NewAPIHandler(reg)
	webHandler := web.NewWebHandler(reg)
	openAPIHandler := openapi.NewOpenAPIHandler()

	mux := http.NewServeMux()

	// Static files
	mux.HandleFunc("/logo.png", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./logo.png")
	})
	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./favicon.ico")
	})

	mux.HandleFunc("/", webHandler.ServeHome)
	mux.HandleFunc("/browse", webHandler.ServeBrowse)
	mux.HandleFunc("/compare", webHandler.ServeCompare)
	mux.HandleFunc("/api-docs", webHandler.ServeAPI)

	mux.HandleFunc("/api/providers", apiHandler.ListProviders)
	mux.HandleFunc("/api/models", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/models" {
			apiHandler.ListAllModels(w, r)
		} else {
			apiHandler.GetModel(w, r)
		}
	})
	mux.HandleFunc("/api/models/", apiHandler.GetModel)
	mux.HandleFunc("/api/providers/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/models") {
			apiHandler.GetProviderModels(w, r)
			return
		}
		apiHandler.GetProvider(w, r)
	})
	mux.HandleFunc("/api/compare", apiHandler.GetModelComparison)

	mux.HandleFunc("/api/openapi.json", openAPIHandler.ServeJSON)
	mux.HandleFunc("/api/openapi.yaml", openAPIHandler.ServeYAML)
	mux.HandleFunc("/api/docs", openAPIHandler.ServeSwaggerUI)

	handler := corsMiddleware(loggingMiddleware(mux))

	log.Printf("Server starting on http://localhost:%s", port)
	log.Printf("Web UI: http://localhost:%s/", port)
	log.Printf("Swagger UI: http://localhost:%s/api/docs", port)
	log.Printf("\nOpenAPI Specification:")
	log.Printf("  - GET /api/openapi.json")
	log.Printf("  - GET /api/openapi.yaml")
	log.Printf("\nAPI Endpoints:")
	log.Printf("  - GET /api/providers")
	log.Printf("  - GET /api/models")
	log.Printf("  - GET /api/models/{model_name}")
	log.Printf("  - GET /api/providers/{provider}/models")
	log.Printf("  - GET /api/compare?models=model1&models=model2")
	log.Printf("\nAdd ?format=yaml to any endpoint for YAML output")

	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatal(err)
	}
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s %s", r.RemoteAddr, r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Accept")

		if r.Method == "OPTIONS" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			return
		}

		if strings.HasPrefix(r.URL.Path, "/api/") {
			format := r.URL.Query().Get("format")
			acceptHeader := r.Header.Get("Accept")

			if format == "yaml" || format == "yml" ||
			   strings.Contains(acceptHeader, "application/yaml") {
				w.Header().Set("Content-Type", "application/yaml")
			} else {
				w.Header().Set("Content-Type", "application/json")
			}
		}

		next.ServeHTTP(w, r)
	})
}

