package goproxy

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUpstream_BasicAuthHeader(t *testing.T) {
	var gotAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Version":"v0.0.1","Time":"2024-01-01T00:00:00Z"}`))
	}))
	defer server.Close()

	u := NewUpstream(WithUpstreamURL(server.URL), WithBasicAuth("river", "river_secret_..."))

	_, err := u.FetchInfo(context.Background(), "riverqueue.com/riverpro", "v0.0.1")
	require.NoError(t, err)

	expected := "Basic " + base64.StdEncoding.EncodeToString([]byte("river:river_secret_..."))
	require.Equal(t, expected, gotAuth)
}

func TestUpstream_NoAuthByDefault(t *testing.T) {
	var gotAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Version":"v0.0.1","Time":"2024-01-01T00:00:00Z"}`))
	}))
	defer server.Close()

	u := NewUpstream(WithUpstreamURL(server.URL))

	_, err := u.FetchInfo(context.Background(), "github.com/pkg/errors", "v0.9.1")
	require.NoError(t, err)

	require.Empty(t, gotAuth)
}
