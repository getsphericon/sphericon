package server_test

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/hook"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestAFailureToSettleTheAttemptsOfATrackingRequestIsLoggedWithTheirNumber(t *testing.T) {
	env := testhelper.Setup(t)
	env.Unscoped.TrackingAttempt.Use(hook.On(hook.FixedError(errors.New("the log is down")), ent.OpUpdate))
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
		if a.Key == slog.TimeKey || a.Key == "request_id" {
			return slog.Attr{}
		}
		return a
	}})))
	t.Cleanup(func() { slog.SetDefault(previous) })

	body := `{"sentAt":"2026-01-01T00:00:00Z","events":[{"visitorId":"v1","clientEventId":"id-v1","action":"viewed"},{"visitorId":"v2","clientEventId":"id-v2","action":"viewed"}]}`
	rec := postCollect(t, env, collectReq{key: fixtures.AcmeCollectKey, body: body})

	assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	lines := lo.Filter(strings.Split(logs.String(), "\n"), func(line string, _ int) bool {
		return strings.Contains(line, "could not finish tracking attempts")
	})
	assert.Equal(t, []string{`level=WARN msg="could not finish tracking attempts" attempts=2 error="the log is down"`}, lines)
}
