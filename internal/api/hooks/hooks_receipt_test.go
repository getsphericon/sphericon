package hooks_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestIntegrationDetailShowsTheLatestAcceptedNoticeReceipt(t *testing.T) {
	clock := testhelper.NewClock(hookClock)
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	receipt := func(id int64) siteapi.NilTimestamp {
		t.Helper()
		row, err := actor.SiteIntegrationsGet(t.Context(), siteapi.SiteIntegrationsGetParams{
			WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: testhelper.EID[siteapi.EntityID](id),
		})
		require.NoError(t, err)
		return row.LastDeliveryNoticeAt
	}
	assert.True(t, receipt(fixtures.IntegrationAcmeGenericAID).Null)

	body := sesEvent("Delivery", "received", map[string]any{"delivery": map[string]any{"recipients": []string{"receipt@example.com"}}})
	bad := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretB, body)
	assert.Equal(t, http.StatusForbidden, bad.Code)
	ignored := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, sesEvent("Open", "ignored", nil))
	assert.Equal(t, http.StatusOK, ignored.Code)
	invalidDestination := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA,
		sesEvent("Delivery", "invalid-address", map[string]any{"delivery": map[string]any{"recipients": []string{"no-at-sign"}}}))
	assert.Equal(t, http.StatusInternalServerError, invalidDestination.Code)
	assert.True(t, receipt(fixtures.IntegrationAcmeGenericAID).Null)

	accepted := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, body)
	require.Equal(t, http.StatusOK, accepted.Code, accepted.Body.String())
	at := receipt(fixtures.IntegrationAcmeGenericAID)
	require.False(t, at.Null)
	assert.WithinDuration(t, hookClock, time.Time(at.Value), 0)
	assert.True(t, receipt(fixtures.IntegrationAcmeGenericBID).Null)

	clock.Advance(time.Hour)
	bounce := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA,
		failureBody("soft-bounce", "receipt@example.com", false))
	require.Equal(t, http.StatusOK, bounce.Code, bounce.Body.String())
	assert.WithinDuration(t, clock.Now(), time.Time(receipt(fixtures.IntegrationAcmeGenericAID).Value), 0)

	clock.Advance(time.Hour)
	malformed := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA,
		sesEvent("Delivery", "invalid", map[string]any{"delivery": map[string]any{"recipients": []string{"still-invalid"}}}))
	require.Equal(t, http.StatusInternalServerError, malformed.Code)
	assert.WithinDuration(t, hookClock.Add(time.Hour), time.Time(receipt(fixtures.IntegrationAcmeGenericAID).Value), 0)
}
