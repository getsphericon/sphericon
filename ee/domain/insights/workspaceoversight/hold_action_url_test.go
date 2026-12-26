package workspaceoversight_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/eetest"
	serviceapi "github.com/getsphericon/sphericon/ee/gen/service"
	staffeeapi "github.com/getsphericon/sphericon/ee/gen/staffee"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const resolveURL = "https://account.sphericon.test/acme/resolve"

// trySetHoldWithURL sets a hold that carries an action URL.
func (h *harness) trySetHoldWithURL(t *testing.T, key, actionURL string) (*serviceapi.HoldSetResult, error) {
	t.Helper()
	// test writes: the hold set with an action URL is what its callers check: that setting it again changes nothing, and that a malformed URL is refused and stores nothing
	return h.holdClient(t).ServiceHoldsSet(t.Context(), &serviceapi.HoldInput{
		ReasonCode: "review", Message: "Sending is paused for now.", ActionURL: serviceapi.NewOptNilHoldActionURL(serviceapi.HoldActionURL(actionURL)),
		ExpiresAt: serviceapi.Timestamp(h.clock.Now().Add(time.Hour)),
	}, serviceapi.ServiceHoldsSetParams{WorkspaceID: acme, HoldKey: key})
}

// setHoldWithURL is trySetHoldWithURL for a call that is expected to succeed.
func (h *harness) setHoldWithURL(t *testing.T, key, actionURL string) *serviceapi.HoldSetResult {
	t.Helper()
	res, err := h.trySetHoldWithURL(t, key, actionURL)
	require.NoError(t, err)
	return res
}

// A hold coexists with a suspension and lifts on its own: lifting it never lifts the suspension. Frozen
// is suspended and holds one hold, HoldFrozenReview.
func TestLiftingAHoldLeavesTheSuspensionInForce(t *testing.T) {
	h := newHarness(t)
	frozen := testhelper.EID[serviceapi.EntityID](fixtures.FrozenID)

	// test writes: the lift of the hold is the operation under test, and the suspension must outlive it
	cleared, err := h.holdClient(t).ServiceHoldsClear(t.Context(), serviceapi.ServiceHoldsClearParams{WorkspaceID: frozen, HoldKey: fixtures.HoldFrozenReviewKey})
	require.NoError(t, err)
	assert.True(t, cleared.Changed)

	// test writes: the send is the operation under test: the suspension must still refuse it after the hold lifted
	_, err = h.env.ExternalWithToken(t, h.env.ScopedBearerFor(t, fixtures.FrozenID, apitokens.ScopeEmailsSend)).EmailsSend(t.Context(), &externalapi.SendTransactionalEmailInput{
		TemplateID: testhelper.EID[externalapi.EntityID](int64(fixtures.TemplateFrozenReceiptID)), Destination: "still-held@example.com",
	}, externalapi.EmailsSendParams{})
	held := testhelper.ExternalRefusal(t, err, http.StatusBadRequest, "the suspension still refuses sends")
	assert.Equal(t, "the message was not sent: sending is suspended for this workspace", held.Detail.Value)
	assert.NotNil(t, h.env.DB.Workspace.GetX(t.Context(), fixtures.FrozenID).SuspendedAt)
}

func TestTheActionURLReachesTheConsoleAndTheOwnerAndRenewingWithoutItRemovesIt(t *testing.T) {
	h := newHarness(t)
	h.clock.Set(h.env.FixturesNow())
	c, _ := h.staffSession(t)
	linked := testhelper.EID[serviceapi.EntityID](fixtures.HoldLinkedID)

	console := h.holdsOf(t, c, fixtures.HoldLinkedID)
	consoleKeys := lo.Map(console, func(hold staffeeapi.StaffHold, _ int) string { return hold.Key })
	require.Equal(t, []string{fixtures.HoldLinkedWithLinkKey, fixtures.HoldLinkedWithoutLinkKey}, consoleKeys)
	withLink := holdOfKey(t, console, fixtures.HoldLinkedWithLinkKey)
	withoutLink := holdOfKey(t, console, fixtures.HoldLinkedWithoutLinkKey)
	assert.Equal(t, resolveURL, withLink.ActionURL.Value)
	assert.True(t, withoutLink.ActionURL.Null)

	list, err := h.env.SiteActor(t, fixtures.HoldLinkedOwnerEmail).SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	linkedWorkspace, found := lo.Find(list, func(w siteapi.SiteWorkspaceResource) bool {
		return w.ID == testhelper.EID[siteapi.EntityID](fixtures.HoldLinkedID)
	})
	require.True(t, found)
	ownerKeys := lo.Map(linkedWorkspace.Holds, func(hold siteapi.SiteWorkspaceHold, _ int) string { return hold.Key })
	require.Equal(t, []string{fixtures.HoldLinkedWithLinkKey, fixtures.HoldLinkedWithoutLinkKey}, ownerKeys)
	ownerWithLink, _ := lo.Find(linkedWorkspace.Holds, func(hold siteapi.SiteWorkspaceHold) bool { return hold.Key == fixtures.HoldLinkedWithLinkKey })
	ownerWithoutLink, _ := lo.Find(linkedWorkspace.Holds, func(hold siteapi.SiteWorkspaceHold) bool { return hold.Key == fixtures.HoldLinkedWithoutLinkKey })
	assert.Equal(t, siteapi.SiteHoldActionURL(resolveURL), ownerWithLink.ActionURL.Value)
	assert.True(t, ownerWithoutLink.ActionURL.Null)

	// test writes: renewing the hold without its URL is the operation under test: it must remove the stored one
	_, err = h.holdClient(t).ServiceHoldsSet(t.Context(), &serviceapi.HoldInput{
		ReasonCode: "review", Message: "Sending is paused for now.", ExpiresAt: serviceapi.Timestamp(h.clock.Now().Add(time.Hour)),
	}, serviceapi.ServiceHoldsSetParams{WorkspaceID: linked, HoldKey: fixtures.HoldLinkedWithLinkKey})
	require.NoError(t, err)
	renewed := h.holdsOf(t, c, fixtures.HoldLinkedID)
	renewedWithLink := holdOfKey(t, renewed, fixtures.HoldLinkedWithLinkKey)
	assert.True(t, renewedWithLink.ActionURL.Null, "setting the hold again without a URL removes the stored one")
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
		eetest.ServiceRefusal(t, err, http.StatusBadRequest, "%q is refused", bad)
	}
	stored := h.listHolds(t)
	assert.Empty(t, stored, "no hold was stored")
}

// holdOfKey is the console's hold of the key, failing when there is none.
func holdOfKey(t *testing.T, items []staffeeapi.StaffHold, key string) staffeeapi.StaffHold {
	t.Helper()
	hold, ok := lo.Find(items, func(h staffeeapi.StaffHold) bool { return h.Key == key })
	require.True(t, ok, key)
	return hold
}
