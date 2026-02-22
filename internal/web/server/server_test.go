package server

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"tictactoe/internal/config"
	"tictactoe/internal/web/handlers"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testHandler — stub, just returns 200 OK
type testHandler struct{}

func (h *testHandler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}

// TestNewServer_Defaults checks that server is created with correct default settings
func TestNewServer_Defaults(t *testing.T) {
	srv := NewServer(&handlers.Handler{}) // empty handler — routes not important for server
	require.NotNil(t, srv)

	httpSrv := srv.httpServer
	assert.Equal(t, config.Addr, httpSrv.Addr)
	assert.Equal(t, config.ReadTimeout*time.Second, httpSrv.ReadTimeout)
	assert.Equal(t, config.WriteTimeout*time.Second, httpSrv.WriteTimeout)
	assert.Equal(t, config.IdleTimeout*time.Second, httpSrv.IdleTimeout)
}

// TestServer_Start_Stop checks graceful startup/shutdown
func TestServer_Start_Stop(t *testing.T) {
	// use real HTTP handler but without routes — just stub
	srv := &Server{
		httpServer: &http.Server{
			Addr:    ":0", // OS chooses free port
			Handler: &testHandler{},
		},
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// start server in background
	startErrCh := make(chan error, 1)
	go func() {
		startErrCh <- srv.Start(ctx)
	}()

	// wait for server to start (at least 10 ms — usually enough)
	time.Sleep(10 * time.Millisecond)

	// check that server is actually listening (no startup errors)
	select {
	case err := <-startErrCh:
		if err != nil && err != http.ErrServerClosed {
			t.Fatalf("server failed to start: %v", err)
		}
	default:
		// ok, still running
	}

	// stop server
	stopErr := srv.Stop(context.Background())
	assert.NoError(t, stopErr, "server stop should not fail")

	// ensure Start() completed (returned http.ErrServerClosed)
	select {
	case err := <-startErrCh:
		assert.Equal(t, http.ErrServerClosed, err)
	case <-time.After(100 * time.Millisecond):
		t.Error("server.Start() did not return after Stop()")
	}
}

func TestServer_Stop_Timeout(t *testing.T) {
	hangHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Connection", "keep-alive")
		w.WriteHeader(http.StatusOK)
		if f, ok := w.(http.Flusher); ok {
			f.Flush() // crucial: headers are sent, response is "in progress"
		}
		// block until server cancels the request context (e.g. during shutdown)
		<-r.Context().Done()
	})

	lis, err := net.Listen("tcp", ":0")
	require.NoError(t, err)
	defer lis.Close()

	addr := lis.Addr().String()

	srv := &Server{
		httpServer: &http.Server{
			Handler: hangHandler,
		},
	}

	_, cancel := context.WithCancel(context.Background())
	defer cancel()

	startErrCh := make(chan error, 1)
	go func() {
		startErrCh <- srv.httpServer.Serve(lis)
	}()

	// wait for server to start accepting connections
	time.Sleep(10 * time.Millisecond)

	// === establish and HOLD connection ===
	conn, err := net.Dial("tcp", addr)
	require.NoError(t, err)
	defer conn.Close()

	// send minimal HTTP request and *do not close* connection
	req := "GET / HTTP/1.1\r\nHost: localhost\r\nConnection: keep-alive\r\n\r\n"
	_, err = conn.Write([]byte(req))
	require.NoError(t, err)

	// wait for server to process request (and enter hang state)
	time.Sleep(10 * time.Millisecond)

	// === try graceful shutdown with short timeout ===
	shortCtx, shortCancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer shortCancel()

	stopErr := srv.Stop(shortCtx)

	// now EXPECT timeout error
	require.Error(t, stopErr, "expected Stop() to fail due to timeout")
	assert.ErrorIs(t, stopErr, context.DeadlineExceeded)

	// force close server if still running
	select {
	case err := <-startErrCh:
		assert.Equal(t, http.ErrServerClosed, err)
	default:
		// force close if graceful didn't work
		srv.httpServer.Close()
		select {
		case err := <-startErrCh:
			assert.Equal(t, http.ErrServerClosed, err)
		case <-time.After(100 * time.Millisecond):
			t.Error("server did not stop even after .Close()")
		}
	}
}
