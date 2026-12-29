package response_test

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/api/problem/response"
)

// A console page left while a report loads was logged as a server fault: the commit of the rolled back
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
