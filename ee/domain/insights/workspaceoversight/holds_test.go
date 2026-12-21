package workspaceoversight_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/auditentry"
	enthold "github.com/getsphericon/sphericon/ent/hold"
	serviceapi "github.com/getsphericon/sphericon/gen/service"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces/workspacesunchecked"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

var acme = testhelper.EID[serviceapi.EntityId](fixtures.AcmeID)

func (h *harness) holdClient(t *testing.T) *serviceapi.Client {
	t.Helper()
	return h.env.ServiceClient(t, primary)
}

// trySetHold sets key on Acme expiring in d from the harness clock.
func (h *harness) trySetHold(t *testing.T, key string, d time.Duration) (*serviceapi.HoldSetResult, error) {
	t.Helper()
	return h.trySetHoldFor(t, key, "review", d)
}

// trySetHoldFor is trySetHold under a stated reason code.
func (h *harness) trySetHoldFor(t *testing.T, key, reasonCode string, d time.Duration) (*serviceapi.HoldSetResult, error) {
	t.Helper()
	// test writes: the hold set through the service API is what its callers check: its result, the hold list after it, its renewal or refusal
	return h.holdClient(t).ServiceHoldsSet(t.Context(), &serviceapi.HoldInput{
		ReasonCode: reasonCode, Message: "Sending is paused for now.", ExpiresAt: serviceapi.Timestamp(h.clock.Now().Add(d)),
	}, serviceapi.ServiceHoldsSetParams{WorkspaceId: acme, HoldKey: key})
}

// setHold is trySetHold for a call that is expected to succeed.
func (h *harness) setHold(t *testing.T, key string, d time.Duration) *serviceapi.HoldSetResult {
	t.Helper()
	res, err := h.trySetHold(t, key, d)
	require.NoError(t, err)
	return res
}

func (h *harness) clearHold(t *testing.T, key string) bool {
	t.Helper()
	// test writes: the hold clear through the service API is what its callers check: whether it changed anything, and the sending, hold list and audit trail after it
	cleared, err := h.holdClient(t).ServiceHoldsClear(t.Context(), serviceapi.ServiceHoldsClearParams{WorkspaceId: acme, HoldKey: key})
	require.NoError(t, err)
	return cleared.Changed
}

func (h *harness) listHolds(t *testing.T) []serviceapi.HoldResource {
	t.Helper()
	return h.listHoldsOf(t, acme)
}

// listHoldsOf is listHolds of another Workspace.
func (h *harness) listHoldsOf(t *testing.T, workspace serviceapi.EntityId) []serviceapi.HoldResource {
	t.Helper()
	list, err := h.holdClient(t).ServiceHoldsList(t.Context(), serviceapi.ServiceHoldsListParams{WorkspaceId: workspace})
	require.NoError(t, err)
	return list.Items
}

// holdKeys is the keys of listed holds, in the list's order.
func holdKeys(items []serviceapi.HoldResource) []string {
	return lo.Map(items, func(hold serviceapi.HoldResource, _ int) string { return hold.Key })
}

func (h *harness) requireHeld(t *testing.T, to string) {
	t.Helper()
	held := h.refusedSendOnAPI(t, to, "a send is refused with a 4xx")
	assert.Equal(t, "the message was not sent: sending is on hold for this workspace", held.Detail.Value)
}

func TestAHoldFreezesSendingAndClearingItResumes(t *testing.T) {
	h := newHarness(t)

	set := h.setHold(t, "k1", time.Hour).Hold
	assert.Equal(t, "k1", set.Key)
	assert.Equal(t, "review", set.ReasonCode)
	assert.Equal(t, "Sending is paused for now.", set.Message)
	assert.Equal(t, fixtures.ServiceCredentialPrimaryName, set.SetBy)
	listed := h.listHolds(t)
	require.Equal(t, []string{"k1"}, holdKeys(listed))

	h.requireHeld(t, "held@example.com")
	assert.Empty(t, h.env.CustomerMail.Messages(), "a held message goes nowhere")

	h.clearHold(t, "k1")
	remaining := h.listHolds(t)
	assert.Empty(t, remaining, "the cleared hold is gone")
	h.sendOnAPI(t, "after@example.com")
}

func TestSettingTheSameHoldTwiceIsHarmlessAndRenewingMovesItsExpiry(t *testing.T) {
	h := newHarness(t)
	h.setHold(t, "k1", time.Hour)
	h.setHold(t, "k1", time.Hour)
	listed := h.listHolds(t)
	require.Equal(t, []string{"k1"}, holdKeys(listed), "the key is unique per Workspace")

	h.setHold(t, "k1", 3*time.Hour)
	h.clock.Advance(2 * time.Hour)
	h.requireHeld(t, "renewed@example.com")
	items := h.listHolds(t)
	require.Equal(t, []string{"k1"}, holdKeys(items))
	k1, _ := lo.Find(items, func(hold serviceapi.HoldResource) bool { return hold.Key == "k1" })
	assert.WithinDuration(t, h.clock.Now().Add(time.Hour), time.Time(k1.ExpiresAt), time.Second)
}

func TestAHoldPastItsExpiryIsIgnoredAtOnceWithNoCleanup(t *testing.T) {
	h := newHarness(t)
	h.clock.Set(h.env.FixturesNow())
	lapsing := testhelper.EID[serviceapi.EntityId](fixtures.HoldLapsingID)
	send := h.env.ExternalWithToken(t, h.env.ScopedBearerFor(t, fixtures.HoldLapsingID, apitokens.ScopeEmailsSend))
	_, err := h.trySendVia(t, send, fixtures.TemplateHoldLapsingID, "before@example.com")
	held := testhelper.ExternalRefusal(t, err, http.StatusBadRequest, "a send is refused with a 4xx")
	assert.Equal(t, "the message was not sent: sending is on hold for this workspace", held.Detail.Value)

	h.clock.Advance(time.Hour + time.Second)

	_, err = h.trySendVia(t, send, fixtures.TemplateHoldLapsingID, "lapsed@example.com")
	require.NoError(t, err)
	listed := h.listHoldsOf(t, lapsing)
	assert.Empty(t, listed, "a lapsed hold is not listed")
	row, err := h.env.Unscoped.Hold.Query().Where(enthold.WorkspaceID(fixtures.HoldLapsingID), enthold.Key(fixtures.HoldLapsingK1Key)).Only(t.Context())
	require.NoError(t, err, "the row stays: nothing depends on a sweep")
	assert.True(t, row.ExpiresAt.Before(h.clock.Now()), "the stored row is the lapsed hold")
}

func TestASecondHoldKeepsSendingFrozenAfterTheFirstIsCleared(t *testing.T) {
	h := newHarnessInHoldWindow(t)

	h.clearHold(t, fixtures.HoldAcmeLapsedKey)
	h.requireHeld(t, "still@example.com")
	h.clearHold(t, fixtures.HoldAcmeSecondLapsedKey)
	h.requireHeld(t, "still@example.com")

	h.clearHold(t, fixtures.HoldAcmeThirdLapsedKey)
	h.sendOnAPI(t, "free@example.com")
}

func TestClearingAMissingHoldSucceeds(t *testing.T) {
	h := newHarness(t)

	h.clearHold(t, "never-set")
	h.clearHold(t, "never-set")
}

func TestAHoldNeedsAFutureExpiryWithinTheMaximum(t *testing.T) {
	h := newHarness(t)

	for name, d := range map[string]time.Duration{
		"already past":    -time.Minute,
		"beyond the max":  30*24*time.Hour + time.Hour,
		"far beyond":      5 * 365 * 24 * time.Hour,
		"exactly lapsing": 0,
	} {
		_, err := h.trySetHold(t, "k", d)
		refused := testhelper.ServiceRefusal(t, err, http.StatusBadRequest, name)
		assert.NotEmpty(t, refused.Detail.Value, name)
	}
	stored := h.env.Unscoped.Hold.Query().Where(enthold.Key("k")).AllX(t.Context())
	assert.Empty(t, stored, "a refused hold stores nothing")

	_, err := h.trySetHold(t, "k", 30*24*time.Hour)
	assert.NoError(t, err, "the maximum itself is accepted")
}

func TestTheMaximumExpiryIsConfigurable(t *testing.T) {
	h := newHarness(t, testhelper.WithConfig(func(c *config.Config) { c.StaffHoldMaxExpiry = 2 * time.Hour }))

	_, err := h.trySetHold(t, "k", 3*time.Hour)
	testhelper.ServiceRefusal(t, err, http.StatusBadRequest)
	_, err = h.trySetHold(t, "k", time.Hour)
	assert.NoError(t, err)
}

// Workspace deletion (ADR 0043) is a Hold source of its own: the holds readers report it
// beside the Staff holds while the Workspace is deleted, and restoring lifts it alone.
func TestAHoldListReportsThePendingDeletionOfADeletedWorkspace(t *testing.T) {
	h := newHarness(t)
	doomedHeld := testhelper.EID[serviceapi.EntityId](fixtures.DoomedHeldID)

	items := h.listHoldsOf(t, doomedHeld)
	require.Equal(t, []string{holds.KeyPendingDeletion, fixtures.HoldDoomedHeldReviewKey}, holdKeys(items))
	assert.Equal(t, string(holdreason.WorkspacePendingDeletion), items[0].ReasonCode)

	require.NoError(t, h.env.Bus.WithinTx(t.Context(), func(tx *ent.Client, _ events.Publisher) error {
		// test writes: the restore is the step under test: the hold list must stop reporting the pending deletion
		_, err := workspacesunchecked.New(h.env.Bus, h.clock.Now).RestoreIn(t.Context(), tx, fixtures.DoomedHeldID, events.CLIStaff())
		return err
	}))
	items = h.listHoldsOf(t, doomedHeld)
	assert.Equal(t, []string{fixtures.HoldDoomedHeldReviewKey}, holdKeys(items))
}

func TestHoldsOfAnUnknownWorkspaceAreNotFound(t *testing.T) {
	h := newHarness(t)
	c := h.holdClient(t)

	_, err := c.ServiceHoldsList(t.Context(), serviceapi.ServiceHoldsListParams{WorkspaceId: testhelper.EID[serviceapi.EntityId](999999)})
	testhelper.ServiceRefusal(t, err, http.StatusNotFound)
	// test writes: the hold set on an unknown Workspace is the operation under test, refused as not found
	_, err = c.ServiceHoldsSet(t.Context(), &serviceapi.HoldInput{
		ReasonCode: "r", Message: "m", ExpiresAt: serviceapi.Timestamp(h.clock.Now().Add(time.Hour)),
	}, serviceapi.ServiceHoldsSetParams{WorkspaceId: testhelper.EID[serviceapi.EntityId](999999), HoldKey: "k"})
	testhelper.ServiceRefusal(t, err, http.StatusNotFound)
	// test writes: the hold clear on an unknown Workspace is the operation under test, refused as not found
	_, err = c.ServiceHoldsClear(t.Context(), serviceapi.ServiceHoldsClearParams{WorkspaceId: testhelper.EID[serviceapi.EntityId](999999), HoldKey: "k"})
	testhelper.ServiceRefusal(t, err, http.StatusNotFound)
}

func TestHoldsNeedTheWriteHoldsScope(t *testing.T) {
	h := newHarness(t)

	_, err := h.env.ServiceClient(t, readOnly).ServiceHoldsList(t.Context(), serviceapi.ServiceHoldsListParams{WorkspaceId: acme})
	require.Error(t, err, "a credential without the scope is refused")
	// test writes: the hold set with a read-only credential is the operation under test, refused for its scope
	_, err = h.env.ServiceClient(t, readOnly).ServiceHoldsSet(t.Context(), &serviceapi.HoldInput{
		ReasonCode: "r", Message: "m", ExpiresAt: serviceapi.Timestamp(h.clock.Now().Add(time.Hour)),
	}, serviceapi.ServiceHoldsSetParams{WorkspaceId: acme, HoldKey: "k"})
	require.Error(t, err)
	stored := h.env.Unscoped.Hold.Query().Where(enthold.Key("k")).AllX(t.Context())
	assert.Empty(t, stored)
}

func TestHoldEndpointsAreAbsentFromThePublicPort(t *testing.T) {
	h := newHarness(t)

	_, err := h.env.ServiceClientOnPublicPort(t, primary).ServiceHoldsList(t.Context(), serviceapi.ServiceHoldsListParams{WorkspaceId: acme})

	require.Error(t, err)
}

func TestEveryChangingSetRenewalAndClearIsRecordedUnderTheCredentialsName(t *testing.T) {
	h := newHarness(t)
	h.setHold(t, "audited", time.Hour)
	h.setHold(t, "audited", time.Hour)
	h.setHold(t, "audited", 2*time.Hour)
	h.clearHold(t, "audited")
	h.clearHold(t, "audited")
	h.env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)

	entries := h.env.DB.Scoped(fixtures.AcmeID).AuditEntry().Query().
		Where(auditentry.TargetName("audited")).Order(auditentry.ByID()).AllX(t.Context())

	actions := make([]string, 0, len(entries))
	for _, e := range entries {
		actions = append(actions, e.Action)
		assert.Equal(t, fixtures.ServiceCredentialPrimaryName, *e.ActorName)
	}
	assert.Equal(t, []string{"hold.create", "hold.update", "hold.delete"}, actions)
}

func TestWithoutALicenseHoldsFreezeNothing(t *testing.T) {
	env, _ := testhelper.SetupInStaffHoldWindow(t, testhelper.WithoutLicense())
	h := &harness{env: env}

	h.sendOnAPI(t, "free@example.com")
}
