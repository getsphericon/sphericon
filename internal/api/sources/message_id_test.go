package sources_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/trackingattempts"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func TestTrackAndIdentifyWithoutStableMessageIDsAreRefusedBeforeAnyEffect(t *testing.T) {
	for _, platform := range []struct {
		name, path, key string
	}{
		{"segment", segmentPath, segmentKey},
		{"rudderstack", rudderPath, rudderKey},
	} {
		t.Run(platform.name, func(t *testing.T) {
			for _, tc := range []struct {
				name, body, call string
			}{
				{"track missing", `{"type":"track","event":"License Checked","userId":"license-checker"}`, "event"},
				{"track blank", `{"type":"track","event":"License Checked","anonymousId":"license-browser","messageId":" \t"}`, "event"},
				{"identify missing", `{"type":"identify","userId":"license-checker","anonymousId":"license-browser","traits":{"firstName":"Pat"}}`, "identify"},
				{"identify blank", `{"type":"identify","userId":"license-checker","anonymousId":"license-browser","messageId":"","traits":{"firstName":"Pat"}}`, "identify"},
				{"page missing", `{"type":"page","anonymousId":"license-browser"}`, "event"},
				{"screen blank", `{"type":"screen","anonymousId":"license-browser","messageId":" "}`, "event"},
			} {
				t.Run(tc.name, func(t *testing.T) {
					env := setup(t)
					before := starkContactIDs(t, env)

					rec := deliver(t, env, delivery{path: platform.path, key: platform.key, body: tc.body})

					require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
					detail := problemOf(t, rec)
					after := starkContactIDs(t, env)
					assert.Contains(t, detail, "messageId is required")
					assert.Equal(t, before, after)
					s := scoped.New(env.DB, fixtures.StarkID)
					seen, err := s.Visitor().Query().Where(visitor.VisitorID("license-browser")).Exist(t.Context())
					require.NoError(t, err)
					assert.False(t, seen)
					recorded, err := s.Event().Query().Where(event.ActionIn("License Checked", "page.view", "screen.view")).Exist(t.Context())
					require.NoError(t, err)
					assert.False(t, recorded)
					live, err := trackingattempts.List(t.Context(), s, intakeNow, trackingattempts.Filter{Source: platform.name}, pagination.Params{})
					require.NoError(t, err)
					rejected := lo.ContainsBy(live.Items, func(attempt *ent.TrackingAttempt) bool {
						return attempt.Outcome == "rejected" && string(attempt.Call) == tc.call &&
							strings.Contains(attempt.Reason, "messageId is required")
					})
					assert.True(t, rejected, "Live Events should show the messageId refusal for the attempted call")
				})
			}
		})
	}
}
