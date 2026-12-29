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

// live is the context of a request whose client waits for the answer, and left of one whose client is gone.
func live(ctx context.Context) context.Context { return ctx }

func left(ctx context.Context) context.Context {
	ctx, leave := context.WithCancel(ctx)
	leave()
	return ctx
}

// A console page left while a report loads was logged as a server fault: the commit of the rolled back
// transaction said only that it was done.
func TestOnlyAFaultOfTheServerIsLoggedAsOne(t *testing.T) {
	for name, tc := range map[string]struct {
		ctx   func(context.Context) context.Context
		err   error
		fault bool
	}{
		"the client left before the commit":         {left, fmt.Errorf("commit: %w", sql.ErrTxDone), false},
		"the client left during a query":            {left, fmt.Errorf("query: %w", context.Canceled), false},
		"a transaction used after its end":          {live, fmt.Errorf("commit: %w", sql.ErrTxDone), true},
		"a fault of a request whose client is gone": {left, errors.New("broken"), true},
	} {
		t.Run(name, func(t *testing.T) {
			var logs bytes.Buffer
			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelError})))
			t.Cleanup(func() { slog.SetDefault(previous) })

			response.Of(tc.ctx(t.Context()), tc.err)

			assert.Equal(t, tc.fault, logs.Len() > 0, logs.String())
		})
	}
}
