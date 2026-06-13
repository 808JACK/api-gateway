package router

import (
	"fmt"
	"strings"

	"github.com/yourusername/api-gateway/internal/config"
)

// Router holds the in-memory routing table and matches incoming
// request paths to their target service URLs.
type Router struct {
	table map[string]string

	orderedKeys []string
}

// New builds a Router from the loaded config.
// It populates the in-memory routing table from routes.yaml.
func New(cfg *config.Config) (*Router, error) {
	r := &Router{
		table:       make(map[string]string),
		orderedKeys: make([]string, 0, len(cfg.Routes)),
	}

	for _, route := range cfg.Routes {
		if route.Path == "" {
			return nil, fmt.Errorf("router: route has empty path")
		}
		if route.Target == "" {
			return nil, fmt.Errorf("router: route %q has empty target", route.Path)
		}

		r.table[route.Path] = route.Target
		r.orderedKeys = append(r.orderedKeys, route.Path)
	}

	return r, nil
}


func (r *Router) Match(requestPath string) (string, error) {
	if target, ok := r.table[requestPath]; ok {
		return target, nil
	}

	for _, pattern := range r.orderedKeys {
		if matchWildcard(pattern, requestPath) {
			return r.table[pattern], nil
		}
	}

	return "", fmt.Errorf("router: no route matched for path %q", requestPath)
}

// matchWildcard returns true when pattern ends with "/*" and the
// requestPath starts with the prefix before the "*".
//
// Example:
//
//	pattern     = "/users/*"
//	requestPath = "/users/123"       → true
//	requestPath = "/orders/456"      → false
func matchWildcard(pattern, requestPath string) bool {
	if !strings.HasSuffix(pattern, "/*") {
		return false
	}

	prefix := strings.TrimSuffix(pattern, "*")
	return strings.HasPrefix(requestPath, prefix)
}

// Table returns a copy of the current routing table.
// Useful for logging and debugging on startup.
func (r *Router) Table() map[string]string {
	copy := make(map[string]string, len(r.table))
	for k, v := range r.table {
		copy[k] = v
	}
	return copy
}
