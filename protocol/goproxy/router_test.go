package goproxy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewRouter_EmptyRoutes(t *testing.T) {
	_, err := NewRouter(nil)
	require.Error(t, err)
	require.Contains(t, err.Error(), "routes are empty")
}

func TestNewRouter_ModulePrefixMatching(t *testing.T) {
	private := NewUpstream(WithUpstreamURL("https://riverqueue.com/goproxy"))
	public := NewUpstream(WithUpstreamURL("https://proxy.golang.org"))

	r, err := NewRouter([]Route{
		{Match: RouteMatch{ModulePrefix: "riverqueue.com/riverpro"}, Upstream: private},
		{Match: RouteMatch{Any: true}, Upstream: public},
	})
	require.NoError(t, err)

	require.Equal(t, private, r.Match("riverqueue.com/riverpro"))
	require.Equal(t, private, r.Match("riverqueue.com/riverpro/driver/riverpropgxv5"))
	require.Equal(t, public, r.Match("github.com/pkg/errors"))
	require.Equal(t, public, r.Match("riverqueue.com/river"))
}

func TestNewRouter_PrefixIsBoundaryAware(t *testing.T) {
	private := NewUpstream(WithUpstreamURL("https://riverqueue.com/goproxy"))
	public := NewUpstream()

	r, err := NewRouter([]Route{
		{Match: RouteMatch{ModulePrefix: "riverqueue.com/riverpro"}, Upstream: private},
		{Match: RouteMatch{Any: true}, Upstream: public},
	})
	require.NoError(t, err)

	// A longer module sharing the prefix as a substring must not match.
	require.Equal(t, public, r.Match("riverqueue.com/riverproject"))
}

func TestNewRouter_MultiplePrefixes(t *testing.T) {
	a := NewUpstream(WithUpstreamURL("https://a.example.com"))
	b := NewUpstream(WithUpstreamURL("https://b.example.com"))
	catchAll := NewUpstream()

	r, err := NewRouter([]Route{
		{Match: RouteMatch{ModulePrefix: "example.com/a"}, Upstream: a},
		{Match: RouteMatch{ModulePrefix: "example.com/b"}, Upstream: b},
		{Match: RouteMatch{Any: true}, Upstream: catchAll},
	})
	require.NoError(t, err)

	require.Equal(t, a, r.Match("example.com/a"))
	require.Equal(t, a, r.Match("example.com/a/sub"))
	require.Equal(t, b, r.Match("example.com/b/sub"))
	require.Equal(t, catchAll, r.Match("example.com/c"))
}

func TestNewRouter_Validation_NoCatchAll(t *testing.T) {
	_, err := NewRouter([]Route{
		{Match: RouteMatch{ModulePrefix: "riverqueue.com/riverpro"}, Upstream: NewUpstream()},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "catch-all required")
}

func TestNewRouter_Validation_AnyNotLast(t *testing.T) {
	_, err := NewRouter([]Route{
		{Match: RouteMatch{Any: true}, Upstream: NewUpstream()},
		{Match: RouteMatch{ModulePrefix: "riverqueue.com/riverpro"}, Upstream: NewUpstream()},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "only the last route may have any: true")
}

func TestNewRouter_Validation_EmptyPrefix(t *testing.T) {
	_, err := NewRouter([]Route{
		{Match: RouteMatch{ModulePrefix: ""}, Upstream: NewUpstream()},
		{Match: RouteMatch{Any: true}, Upstream: NewUpstream()},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "module_prefix is required")
}

func TestNewRouter_Validation_TrailingSlash(t *testing.T) {
	_, err := NewRouter([]Route{
		{Match: RouteMatch{ModulePrefix: "riverqueue.com/riverpro/"}, Upstream: NewUpstream()},
		{Match: RouteMatch{Any: true}, Upstream: NewUpstream()},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "must not end with /")
}

func TestNewRouter_Validation_DuplicatePrefix(t *testing.T) {
	_, err := NewRouter([]Route{
		{Match: RouteMatch{ModulePrefix: "riverqueue.com/riverpro"}, Upstream: NewUpstream()},
		{Match: RouteMatch{ModulePrefix: "riverqueue.com/riverpro"}, Upstream: NewUpstream()},
		{Match: RouteMatch{Any: true}, Upstream: NewUpstream()},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "duplicate module_prefix")
}
