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
			WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](id),
		})
		require.NoError(t, err)
		return row.LastDeliveryNoticeAt
	}
	assert.True(t, receipt(fixtures.IntegrationAcmeGenericAID).Null)

	body := `{"kind":"delivery","id":"received","destination":"receipt@example.com"}`
	bad := signedPost(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretB, "wrong-signature", body)
	assert.Equal(t, http.StatusForbidden, bad.Code)
	ignored := signedPost(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, "ignored", `[]`)
	assert.Equal(t, http.StatusOK, ignored.Code)
	wrongChannel := signedPost(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, "sms-receipt",
		`{"kind":"delivery","id":"sms-delivered","channel":"sms","destination":"+14155552671","message_id":"sms-message"}`)
	assert.Equal(t, http.StatusOK, wrongChannel.Code)
	invalidDestination := signedPost(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, "invalid-address",
		`{"kind":"delivery","id":"invalid-address","destination":"no-at-sign"}`)
	assert.Equal(t, http.StatusInternalServerError, invalidDestination.Code)
	assert.True(t, receipt(fixtures.IntegrationAcmeGenericAID).Null)

	accepted := signedPost(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, "receipt", body)
	require.Equal(t, http.StatusOK, accepted.Code, accepted.Body.String())
	at := receipt(fixtures.IntegrationAcmeGenericAID)
	require.False(t, at.Null)
	assert.WithinDuration(t, hookClock, time.Time(at.Value), 0)
	assert.True(t, receipt(fixtures.IntegrationAcmeGenericBID).Null)

	clock.Advance(time.Hour)
	bounce := signedPostAt(t, env, clock.Now(), fixtures.IntegrationAcmeGenericAIngestKey, secretA, "next-receipt",
		failureBody("soft-bounce", "receipt@example.com", false))
	require.Equal(t, http.StatusOK, bounce.Code, bounce.Body.String())
	assert.WithinDuration(t, clock.Now(), time.Time(receipt(fixtures.IntegrationAcmeGenericAID).Value), 0)

	clock.Advance(time.Hour)
	malformed := signedPostAt(t, env, clock.Now(), fixtures.IntegrationAcmeGenericAIngestKey, secretA, "invalid-receipt",
		`{"kind":"delivery","id":"invalid","destination":""}`)
	require.Equal(t, http.StatusInternalServerError, malformed.Code)
	assert.WithinDuration(t, hookClock.Add(time.Hour), time.Time(receipt(fixtures.IntegrationAcmeGenericAID).Value), 0)
}
