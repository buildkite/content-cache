package goproxy

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"
)

// Route defines a routing rule that maps module paths to upstream proxies.
type Route struct {
	Match    RouteMatch
	Upstream *Upstream // pre-constructed upstream, optionally with credentials
}

// RouteMatch defines the matching criteria for a Go route.
type RouteMatch struct {
	ModulePrefix string // e.g., "riverqueue.com/riverpro" — matches the module and its submodules
	Any          bool   // catch-all route
}

// Router selects an upstream proxy based on the module path, so private module
// hosts (authenticated) can be served alongside the public proxy.
type Router struct {
	routes []Route
	logger *slog.Logger
}

// RouterOption configures a Router.
type RouterOption func(*Router)

// WithRouterLogger sets the logger for the router.
func WithRouterLogger(logger *slog.Logger) RouterOption {
	return func(r *Router) {
		r.logger = logger
	}
}

// NewRouter creates a Go module router with the given routes.
//
// Validation rules (mirroring the npm router):
//   - If routes is non-empty, the last route must have Any: true (catch-all required)
//   - Only the last route may have Any: true
//   - Module prefixes must be non-empty and must not be duplicated
//   - Module prefixes must not end with "/" (matching is prefix + "/" aware)
func NewRouter(routes []Route, opts ...RouterOption) (*Router, error) {
	r := &Router{
		routes: routes,
		logger: slog.Default(),
	}
	for _, opt := range opts {
		opt(r)
	}

	if len(routes) == 0 {
		return nil, fmt.Errorf("go router: routes are empty")
	}

	seenPrefixes := make(map[string]bool)

	for i, route := range routes {
		isLast := i == len(routes)-1

		if route.Match.Any {
			if !isLast {
				return nil, fmt.Errorf("go route %d: only the last route may have any: true", i)
			}
			continue
		}

		if route.Match.ModulePrefix == "" {
			return nil, fmt.Errorf("go route %d: module_prefix is required (or use any: true for catch-all)", i)
		}

		if strings.HasSuffix(route.Match.ModulePrefix, "/") {
			return nil, fmt.Errorf("go route %d: module_prefix %q must not end with /", i, route.Match.ModulePrefix)
		}

		if seenPrefixes[route.Match.ModulePrefix] {
			return nil, fmt.Errorf("go route %d: duplicate module_prefix %q", i, route.Match.ModulePrefix)
		}
		seenPrefixes[route.Match.ModulePrefix] = true
	}

	// Last route must be catch-all.
	if !routes[len(routes)-1].Match.Any {
		return nil, fmt.Errorf("go routes: last route must have any: true (catch-all required)")
	}

	return r, nil
}

// Match returns the upstream for the given module path. A route matches when
// the module path equals the prefix or extends it with a "/" boundary, so
// "riverqueue.com/riverpro" matches "riverqueue.com/riverpro" and
// "riverqueue.com/riverpro/driver/riverpropgxv5" but not
// "riverqueue.com/riverproject".
func (r *Router) Match(modulePath string) *Upstream {
	for _, route := range r.routes {
		if route.Match.Any ||
			modulePath == route.Match.ModulePrefix ||
			strings.HasPrefix(modulePath, route.Match.ModulePrefix+"/") {
			return route.Upstream
		}
	}
	return nil
}

// FetchVersionList fetches the list of versions for a module from its routed upstream.
func (r *Router) FetchVersionList(ctx context.Context, modulePath string) ([]string, error) {
	return r.Match(modulePath).FetchVersionList(ctx, modulePath)
}

// FetchInfo fetches version info for a module version from its routed upstream.
func (r *Router) FetchInfo(ctx context.Context, modulePath, version string) (*VersionInfo, error) {
	return r.Match(modulePath).FetchInfo(ctx, modulePath, version)
}

// FetchMod fetches the go.mod file for a module version from its routed upstream.
func (r *Router) FetchMod(ctx context.Context, modulePath, version string) ([]byte, error) {
	return r.Match(modulePath).FetchMod(ctx, modulePath, version)
}

// FetchZip fetches the module zip file from its routed upstream.
func (r *Router) FetchZip(ctx context.Context, modulePath, version string) (io.ReadCloser, error) {
	return r.Match(modulePath).FetchZip(ctx, modulePath, version)
}

// FetchLatest fetches the latest version info for a module from its routed upstream.
func (r *Router) FetchLatest(ctx context.Context, modulePath string) (*VersionInfo, error) {
	return r.Match(modulePath).FetchLatest(ctx, modulePath)
}
