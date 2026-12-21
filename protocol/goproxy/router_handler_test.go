package goproxy

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/buildkite/content-cache/backend"
	"github.com/buildkite/content-cache/store"
	"github.com/buildkite/content-cache/store/metadb"
	"github.com/stretchr/testify/require"
)

// request records what a mock upstream saw, for assertions after the round
// trips complete (never assert from the server goroutine).
type request struct {
	path string
	auth string
}

// TestHandlerWithRouter drives the UpstreamFetcher seam end to end: a Handler
// whose fetcher is a Router must send private-prefix modules to the route's
// authenticated upstream and everything else to the catch-all. Uses the /@v/list
// endpoint, which (unlike .info) triggers no background caching, so hit counts
// are deterministic.
func TestHandlerWithRouter(t *testing.T) {
	var mu sync.Mutex
	var privateSeen, publicSeen []request

	newUpstream := func(seen *[]request) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			*seen = append(*seen, request{path: r.URL.Path, auth: r.Header.Get("Authorization")})
			mu.Unlock()
			_, _ = w.Write([]byte("v1.0.0\nv2.0.0\n"))
		}))
	}

	private := newUpstream(&privateSeen)
	defer private.Close()
	public := newUpstream(&publicSeen)
	defer public.Close()

	router, err := NewRouter([]Route{
		{
			Match:    RouteMatch{ModulePrefix: "riverqueue.com/riverpro"},
			Upstream: NewUpstream(WithUpstreamURL(private.URL), WithBasicAuth("river", "river_secret_...")),
		},
		{
			Match:    RouteMatch{Any: true},
			Upstream: NewUpstream(WithUpstreamURL(public.URL)),
		},
	})
	require.NoError(t, err)

	handler := newTestHandlerWithFetcher(t, router)

	for _, path := range []string{
		"/riverqueue.com/riverpro/@v/list",
		"/riverqueue.com/riverpro/driver/riverpropgxv5/@v/list",
		"/github.com/pkg/errors/@v/list",
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		require.Equal(t, http.StatusOK, rec.Code, path)
		require.Contains(t, rec.Body.String(), "v1.0.0", path)
	}

	mu.Lock()
	defer mu.Unlock()

	expectedAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte("river:river_secret_..."))
	require.Len(t, privateSeen, 2)
	for _, req := range privateSeen {
		require.Contains(t, req.path, "riverqueue.com/riverpro", req.path)
		require.Equal(t, expectedAuth, req.auth, req.path)
	}

	require.Len(t, publicSeen, 1)
	require.Contains(t, publicSeen[0].path, "github.com/pkg/errors")
	require.Empty(t, publicSeen[0].auth)
}

func newTestHandlerWithFetcher(t *testing.T, fetcher UpstreamFetcher) *Handler {
	t.Helper()

	tmpDir := t.TempDir()
	b, err := backend.NewFilesystem(tmpDir)
	require.NoError(t, err)

	db := metadb.New()
	dbPath := filepath.Join(tmpDir, "metadata.db")
	require.NoError(t, db.Open(dbPath))
	t.Cleanup(func() { _ = db.Close() })

	boltDB, ok := db.(*metadb.BoltDB)
	require.True(t, ok, "expected *metadb.BoltDB")

	modIndex, err := metadb.NewEnvelopeIndex(boltDB, "goproxy", "mod", 24*time.Hour)
	require.NoError(t, err)
	infoIndex, err := metadb.NewEnvelopeIndex(boltDB, "goproxy", "info", 24*time.Hour)
	require.NoError(t, err)
	listIndex, err := metadb.NewEnvelopeIndex(boltDB, "goproxy", "list", 24*time.Hour)
	require.NoError(t, err)

	idx := NewIndex(modIndex, infoIndex, listIndex)
	cafsStore := store.NewCAFS(b)

	return NewHandler(idx, cafsStore, WithUpstream(fetcher))
}
