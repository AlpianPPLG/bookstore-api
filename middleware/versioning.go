package middleware

import (
	"context"
	"net/http"
	"strings"
)

type VersioningMiddleware struct {
	DefaultVersion string
	Versions       map[string]string
}

func NewVersioningMiddleware(defaultVersion string) *VersioningMiddleware {
	return &VersioningMiddleware{
		DefaultVersion: defaultVersion,
		Versions: map[string]string{
			"v1": "/api/v1",
			"v2": "/api/v2",
		},
	}
}

func (vm *VersioningMiddleware) VersionHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract version from URL path
		version := vm.extractVersion(r.URL.Path, r)

		// Set version in request context
		ctx := r.Context()
		ctx = context.WithValue(ctx, "api_version", version)

		// Add version to response headers
		w.Header().Set("API-Version", version)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (vm *VersioningMiddleware) extractVersion(path string, r *http.Request) string {
	// Extract version from path like /api/v1/books
	parts := strings.Split(path, "/")
	if len(parts) >= 3 && parts[1] == "api" {
		version := parts[2]
		if _, exists := vm.Versions[version]; exists {
			return version
		}
	}

	// Check Accept header for version
	acceptHeader := r.Header.Get("Accept")
	if strings.Contains(acceptHeader, "version=") {
		// Parse version from Accept header
		// Example: application/json; version=v2
		parts := strings.Split(acceptHeader, ";")
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if strings.HasPrefix(part, "version=") {
				version := strings.TrimPrefix(part, "version=")
				if _, exists := vm.Versions[version]; exists {
					return version
				}
			}
		}
	}

	return vm.DefaultVersion
}

func (vm *VersioningMiddleware) RouteByVersion(version string, handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestVersion := r.Context().Value("api_version").(string)

		if requestVersion == version {
			handler.ServeHTTP(w, r)
		} else {
			http.NotFound(w, r)
		}
	})
}

// Version-specific handlers
func (vm *VersioningMiddleware) V1Handler(next http.Handler) http.Handler {
	return vm.RouteByVersion("v1", next)
}

func (vm *VersioningMiddleware) V2Handler(next http.Handler) http.Handler {
	return vm.RouteByVersion("v2", next)
}

// Backward compatibility middleware
func (vm *VersioningMiddleware) BackwardCompatibility(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		version := r.Context().Value("api_version").(string)

		// Add deprecation warning for old versions
		if version == "v1" {
			w.Header().Set("Deprecation", "true")
			w.Header().Set("Sunset", "2024-12-31")
			w.Header().Set("Link", "</api/v2>; rel=\"successor-version\"")
		}

		next.ServeHTTP(w, r)
	})
}
