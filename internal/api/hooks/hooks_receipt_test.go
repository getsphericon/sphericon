package hooks_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/integrationproviderstate"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// lastNoticeOf is when the Integration's latest accepted Delivery notice arrived, nil for none.
func lastNoticeOf(t *testing.T, env *testhelper.TestEnv, integrationID int64) *time.Time {
	t.Helper()
	row, err := env.Unscoped.IntegrationProviderState.Query().
		Where(integrationproviderstate.IntegrationID(integrationID)).Only(t.Context())
	require.NoError(t, err)
	return row.LastDeliveryNoticeAt
}

// IntegrationRelayworksNoticed's last notice arrived a day before the hooks' clock: an accepted
// one moves the stamp to now, and one refused, ignored or unreadable leaves it.
func TestAnIntegrationKeepsTheReceiptOfItsLatestAcceptedNotice(t *testing.T) {
	seeded := hookClock.Add(-24 * time.Hour)
	delivery := sesEvent("Delivery", "received", map[string]any{"delivery": map[string]any{"recipients": []string{"receipt@example.com"}}})
	for _, tc := range []struct {
		name, secret, body string
		status             int
		want               time.Time
	}{
		{"a delivery", secretA, delivery, http.StatusOK, hookClock},
		{"a soft bounce", secretA, failureBody("soft-bounce", "receipt@example.com", false), http.StatusOK, hookClock},
		{"a wrong secret", secretB, delivery, http.StatusForbidden, seeded},
		{"an event it ignores", secretA, sesEvent("Open", "ignored", nil), http.StatusOK, seeded},
		{"a notice it cannot read", secretA, sesEvent("Delivery", "invalid", map[string]any{"delivery": map[string]any{"recipients": []string{"no-at-sign"}}}), http.StatusInternalServerError, seeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := setupHooks(t)

			rec := postFeedback(t, env, fixtures.IntegrationRelayworksNoticedIngestKey, tc.secret, tc.body)

			require.Equal(t, tc.status, rec.Code, rec.Body.String())
			own := lastNoticeOf(t, env, fixtures.IntegrationRelayworksNoticedID)
			other := lastNoticeOf(t, env, fixtures.IntegrationAcmeGenericBID)
			require.NotNil(t, own)
			assert.True(t, tc.want.Equal(*own), own)
			assert.Nil(t, other)
		})
	}
}
