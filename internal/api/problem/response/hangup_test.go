package response_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A frontend page left while a report loads was logged as a server fault: the commit of the rolled back
// transaction said only that it was done.
func TestOnlyAFaultOfTheServerIsLoggedAsOne(t *testing.T) {
	stays := func(ctx context.Context) context.Context { return ctx }
	leaves := func(ctx context.Context) context.Context {
		ctx, leave := context.WithCancel(ctx)
		leave()
		return ctx
	}

	for name, tc := range map[string]struct {
		client func(ctx context.Context) context.Context
		err    error
		fault  bool
	}{
		"the client left before the commit":         {leaves, fmt.Errorf("commit: %w", sql.ErrTxDone), false},
		"the client left during a query":            {leaves, fmt.Errorf("query: %w", context.Canceled), false},
		"the client left during the answer":         {leaves, fmt.Errorf("write: %w", syscall.EPIPE), false},
		"the client left during its request's body": {leaves, fmt.Errorf("read: %w", io.ErrUnexpectedEOF), false},
		"a service whose answer was cut short":      {stays, fmt.Errorf("call: %w", io.ErrUnexpectedEOF), true},
		"a service that dropped the connection":     {stays, fmt.Errorf("call: %w", syscall.EPIPE), true},
		"a transaction used after its end":          {stays, fmt.Errorf("commit: %w", sql.ErrTxDone), true},
		"a fault of a request whose client is gone": {leaves, errors.New("broken"), true},
	} {
		t.Run(name, func(t *testing.T) {
			var logs bytes.Buffer
			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelError})))
			t.Cleanup(func() { slog.SetDefault(previous) })

			ctx := tc.client(t.Context())

			response.Of(ctx, tc.err)

			assert.Equal(t, tc.fault, logs.Len() > 0, logs.String())
		})
	}
}

// A frontend page left while a large answer was on its way logged two lines: the failed write as a
// server fault, and the failed write of the problem that followed it.
func TestAnAnswerItsClientDidNotWaitForIsNotLogged(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelWarn})))
	t.Cleanup(func() { slog.SetDefault(previous) })

	failed := make(chan error, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
		var err error
		for err == nil {
			_, err = w.Write(make([]byte, 1<<16))
		}
		response.Write(r.Context(), w, response.Of(r.Context(), fmt.Errorf("write: %w", err)), json.RawMessage(`{}`))
		failed <- err
	}))
	t.Cleanup(server.Close)

	client, err := new(net.Dialer).DialContext(t.Context(), "tcp", server.Listener.Addr().String())
	require.NoError(t, err)
	_, err = client.Write([]byte("GET / HTTP/1.1\r\nHost: example.com\r\n\r\n"))
	require.NoError(t, err)
	require.NoError(t, client.Close())

	writeErr := testhelper.Receive(t, failed, "the answer's write did not fail")
	var connErr *net.OpError
	require.ErrorAs(t, writeErr, &connErr)
	assert.Empty(t, logs.String())
}

// A frontend page left while it was still sending a request's body logged the cut body as a server fault.
func TestABodyItsClientDidNotFinishIsNotLogged(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelWarn})))
	t.Cleanup(func() { slog.SetDefault(previous) })

	failed := make(chan error, 1)
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		_, err := io.ReadAll(r.Body)
		response.Of(r.Context(), err)
		failed <- err
	}))
	t.Cleanup(server.Close)

	client, err := new(net.Dialer).DialContext(t.Context(), "tcp", server.Listener.Addr().String())
	require.NoError(t, err)
	_, err = client.Write([]byte("POST / HTTP/1.1\r\nHost: example.com\r\nContent-Length: 100\r\n\r\n{"))
	require.NoError(t, err)
	require.NoError(t, client.Close())

	readErr := testhelper.Receive(t, failed, "the body's read did not fail")
	require.ErrorIs(t, readErr, io.ErrUnexpectedEOF)
	assert.Empty(t, logs.String())
}
