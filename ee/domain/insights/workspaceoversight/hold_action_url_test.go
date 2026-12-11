package workspaceoversight_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	serviceapi "github.com/getsphericon/sphericon/gen/service"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const resolveURL = "https://account.sphericon.test/acme/resolve"

// trySetHoldWithURL sets a hold that carries an action URL.
func (h *harness) trySetHoldWithURL(t *testing.T, key, actionURL string) (*serviceapi.HoldSetResult, error) {
	t.Helper()
	return h.holdClient(t).ServiceHoldsSet(t.Context(), &serviceapi.HoldInput{
		ReasonCode: "review", Message: "Sending is paused for now.", ActionUrl: serviceapi.NewOptNilHoldActionUrl(serviceapi.HoldActionUrl(actionURL)),
		ExpiresAt: serviceapi.Timestamp(h.clock.Now().Add(time.Hour)),
	}, serviceapi.ServiceHoldsSetParams{WorkspaceId: acme, Key: key})
}

// setHoldWithURL is trySetHoldWithURL for a call that is expected to succeed.
func (h *harness) setHoldWithURL(t *testing.T, key, actionURL string) *serviceapi.HoldSetResult {
	t.Helper()
	res, err := h.trySetHoldWithURL(t, key, actionURL)
	require.NoError(t, err)
	return res
}

// A hold coexists with a suspension and lifts on its own: lifting it never lifts the suspension.
func TestLiftingAHoldLeavesTheSuspensionInForce(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)
	h.suspend(t, c, fixtures.AcmeID, "abuse report")
	h.env.ExtendHold(t.Context(), fixtures.AcmeID, fixtures.HoldAcmeLapsedID, h.clock.Now().Add(time.Hour))

	cleared := h.clearHold(t, fixtures.HoldAcmeLapsedKey)
	assert.True(t, cleared)

	held := h.refusedSendOnAPI(t, "still-held@example.com", "the suspension still refuses sends")
	assert.Equal(t, "the message was not sent: sending is suspended for this workspace", held.Detail.Value)
	assert.NotNil(t, h.env.DB.Workspace.GetX(t.Context(), fixtures.AcmeID).SuspendedAt)
}

func TestTheActionURLReachesTheConsoleAndTheOwnerAndRenewingWithoutItRemovesIt(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)
	h.setHoldWithURL(t, "a-with-link", resolveURL)
	h.setHold(t, "b-without-link", time.Hour)

	console := h.acmeHolds(t, c)
	consoleKeys := lo.Map(console, func(hold staffeeapi.StaffHold, _ int) string { return hold.Key })
	require.Equal(t, []string{"a-with-link", "b-without-link"}, consoleKeys)
	assert.Equal(t, resolveURL, console[0].ActionUrl.Value)
	assert.True(t, console[1].ActionUrl.Null)

	list, err := h.env.SiteActor(t, fixtures.OwnerJohnEmail).SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	acme, found := lo.Find(list, func(w siteapi.SiteWorkspaceResource) bool {
		return w.ID == testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	})
	require.True(t, found)
	ownerKeys := lo.Map(acme.Holds, func(hold siteapi.SiteWorkspaceHold, _ int) string { return hold.Key })
	require.Equal(t, []string{"a-with-link", "b-without-link"}, ownerKeys)
	assert.Equal(t, resolveURL, acme.Holds[0].ActionUrl.Value)
	assert.True(t, acme.Holds[1].ActionUrl.Null)

	h.setHold(t, "a-with-link", time.Hour)
	renewed := h.acmeHolds(t, c)
	assert.True(t, renewed[0].ActionUrl.Null, "setting the hold again without a URL removes the stored one")
}

func TestSettingAHoldWithItsActionURLAgainChangesNothing(t *testing.T) {
	h := newHarness(t)
	h.setHoldWithURL(t, "same", resolveURL)
	again := h.setHoldWithURL(t, "same", resolveURL)
	assert.False(t, again.Changed)
}

func TestAnActionURLMustBeAnAbsoluteHTTPSURLWithoutCredentials(t *testing.T) {
	h := newHarness(t)
	for _, bad := range []string{"https://user:pass@account.sphericon.test/", "https:///no-host"} {
		_, err := h.trySetHoldWithURL(t, "bad", bad)
		testhelper.ServiceRefusal(t, err, http.StatusBadRequest, "%q is refused", bad)
	}
	stored := h.listHolds(t)
	assert.Empty(t, stored)
}
