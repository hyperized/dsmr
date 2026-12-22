package main

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewServerTimeouts(t *testing.T) {
	srv := newServer(":9999")

	assert.Equal(t, ":9999", srv.Addr)
	assert.Equal(t, readHeaderTimeout, srv.ReadHeaderTimeout)
	assert.Equal(t, readTimeout, srv.ReadTimeout)
	assert.Equal(t, writeTimeout, srv.WriteTimeout)
	assert.Equal(t, idleTimeout, srv.IdleTimeout)
	assert.Positive(t, srv.ReadHeaderTimeout)
	assert.LessOrEqual(t, srv.ReadHeaderTimeout, srv.ReadTimeout)
}

func TestNewServerRoutes(t *testing.T) {
	srv := newServer("")

	tests := []struct {
		name     string
		path     string
		wantCode int
		wantLoc  string
	}{
		{"root redirects to metrics", "/", http.StatusFound, "/metrics"},
		{"metrics served", "/metrics", http.StatusOK, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			srv.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			assert.Equal(t, tc.wantCode, rec.Code)
			assert.Equal(t, tc.wantLoc, rec.Header().Get("Location"))
		})
	}
}

// A client that opens a connection and never finishes its request header must
// be cut off by ReadHeaderTimeout instead of holding the connection forever.
func TestNewServerClosesStalledClient(t *testing.T) {
	srv := newServer("127.0.0.1:0")
	srv.ReadHeaderTimeout = 100 * time.Millisecond

	ln, err := net.Listen("tcp", srv.Addr)
	require.NoError(t, err)
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })

	conn, err := net.Dial("tcp", ln.Addr().String())
	require.NoError(t, err)
	defer conn.Close()
	_, err = conn.Write([]byte("GET /metrics HTTP/1.1\r\nHost: x\r\n"))
	require.NoError(t, err)

	require.NoError(t, conn.SetReadDeadline(time.Now().Add(5*time.Second)))
	// ReadAll only returns before the deadline if the server closed the conn.
	_, err = io.ReadAll(conn)
	assert.NoError(t, err, "server should close the stalled connection")
}
