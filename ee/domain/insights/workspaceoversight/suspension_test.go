package workspaceoversight_test

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/auditentry"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func (h *harness) trySuspend(t *testing.T, c *staffeeapi.Client, id int64, reason string) (*staffeeapi.StaffWorkspaceChange, error) {
	t.Helper()
	// test writes: the suspend is what its callers check: its result, the suspension the console then shows, the owner's notice and the audit entry
	return c.StaffWorkspacesSuspend(t.Context(), &staffeeapi.StaffSuspendInput{Reason: reason},
		staffeeapi.StaffWorkspacesSuspendParams{WorkspaceId: testhelper.EID[staffeeapi.EntityId](id)})
}

func (h *harness) tryUnsuspend(t *testing.T, c *staffeeapi.Client, id int64) (*staffeeapi.StaffWorkspaceChange, error) {
	t.Helper()
	// test writes: the unsuspend is what its callers check: its result, the suspension the console then shows, and sending after it
	return c.StaffWorkspacesUnsuspend(t.Context(),
		staffeeapi.StaffWorkspacesUnsuspendParams{WorkspaceId: testhelper.EID[staffeeapi.EntityId](id)})
}

// suspend is trySuspend for a call that is expected to succeed.
func (h *harness) suspend(t *testing.T, c *staffeeapi.Client, id int64, reason string) *staffeeapi.StaffWorkspaceChange {
	t.Helper()
	res, err := h.trySuspend(t, c, id, reason)
	require.NoError(t, err)
	return res
}

// unsuspend is tryUnsuspend for a call that is expected to succeed.
func (h *harness) unsuspend(t *testing.T, c *staffeeapi.Client, id int64) *staffeeapi.StaffWorkspaceChange {
	t.Helper()
	res, err := h.tryUnsuspend(t, c, id)
	require.NoError(t, err)
	return res
}

// trySendOnAPI sends the welcome template to on /api.
func (h *harness) trySendOnAPI(t *testing.T, to string) (*externalapi.MessageResource, error) {
	t.Helper()
	return h.trySendVia(t, h.env.ExternalScoped(t, apitokens.ScopeEmailsSend), fixtures.TemplateWelcomeID, to)
}

// trySendVia sends the Template to on /api through the client.
func (h *harness) trySendVia(t *testing.T, c *externalapi.Client, templateID int64, to string) (*externalapi.MessageResource, error) {
	t.Helper()
	// test writes: the send on the API is the operation under test: whether the suspension or hold in force refuses it
	res, err := c.EmailsSend(t.Context(), &externalapi.SendTransactionalEmailInput{
		TemplateId: testhelper.EID[externalapi.EntityId](templateID), Destination: externalapi.EmailAddress(to),
	}, externalapi.EmailsSendParams{})
	if err != nil {
		return nil, err
	}
	return res, nil
}

// sendOnAPI is trySendOnAPI for a send that is expected to go through.
func (h *harness) sendOnAPI(t *testing.T, to string) *externalapi.MessageResource {
	t.Helper()
	res, err := h.trySendOnAPI(t, to)
	require.NoError(t, err)
	return res
}

// refusedSendOnAPI is trySendOnAPI for a send that is expected to be refused with a 4xx.
func (h *harness) refusedSendOnAPI(t *testing.T, to string, msgAndArgs ...any) externalapi.ProblemDetails {
	t.Helper()
	_, err := h.trySendOnAPI(t, to)
	return testhelper.ExternalRefusal(t, err, http.StatusBadRequest, msgAndArgs...)
}

func TestAnStaffSuspendsAndUnsuspendsAWorkspace(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	res := h.suspend(t, c, fixtures.AcmeID, "abuse report")
	assert.True(t, res.Changed)
	suspension := h.workspaceDetail(t, c, fixtures.AcmeID).Suspension
	require.False(t, suspension.IsNull())
	s := suspension.Value
	assert.Equal(t, staffeeapi.StaffSuspensionActorKindStaff, s.Actor.Kind)
	assert.Equal(t, strconv.Itoa(fixtures.StaffEnrolledID), s.Actor.ID.Value, "the session's StaffMember id is the actor")
	assert.Equal(t, "abuse report", s.Reason.Value)

	res = h.unsuspend(t, c, fixtures.AcmeID)
	assert.True(t, res.Changed)
	afterResume := h.workspaceDetail(t, c, fixtures.AcmeID)
	assert.True(t, afterResume.Suspension.IsNull())
	assert.Nil(t, h.env.DB.Workspace.GetX(t.Context(), fixtures.AcmeID).SuspendedAt)
}

func TestSuspendingTwiceAndUnsuspendingAnActiveWorkspaceChangeNothing(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	again := h.unsuspend(t, c, fixtures.AcmeID)
	assert.False(t, again.Changed, "an active Workspace stays as it was")

	h.suspend(t, c, fixtures.AcmeID, "first")
	second := h.suspend(t, c, fixtures.AcmeID, "second")
	assert.False(t, second.Changed)
	detail := h.workspaceDetail(t, c, fixtures.AcmeID)
	assert.Equal(t, "first", detail.Suspension.Value.Reason.Value, "the first reason stands")
	notices := h.env.SystemMail.Messages()
	recipients := lo.Map(notices, func(m messaging.EmailMessage, _ int) string { return m.To })
	assert.Equal(t, []string{fixtures.OwnerJohnEmail}, recipients, "the owner is told once")
}

func TestSuspendRequiresAReason(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	_, err := h.trySuspend(t, c, fixtures.AcmeID, "   ")
	testhelper.StaffeeRefusal(t, err, http.StatusBadRequest)
	assert.Nil(t, h.env.DB.Workspace.GetX(t.Context(), fixtures.AcmeID).SuspendedAt)
}

func TestSuspendAndUnsuspendAnUnknownWorkspaceAreNotFound(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	_, err := h.trySuspend(t, c, 999999, "abuse")
	testhelper.StaffeeRefusal(t, err, http.StatusNotFound)
	_, err = h.tryUnsuspend(t, c, 999999)
	testhelper.StaffeeRefusal(t, err, http.StatusNotFound)
}

func TestSuspensionActionsNeedAnStaffSession(t *testing.T) {
	h := newHarness(t)

	// test writes: the suspend without a Staff session is the operation under test, refused as unauthenticated
	_, err := h.env.StaffEnterpriseWithToken(t, "").StaffWorkspacesSuspend(t.Context(), &staffeeapi.StaffSuspendInput{Reason: "x"},
		staffeeapi.StaffWorkspacesSuspendParams{WorkspaceId: testhelper.EID[staffeeapi.EntityId](fixtures.AcmeID)})
	testhelper.StaffeeRefusal(t, err, http.StatusUnauthorized)
	assert.Nil(t, h.env.DB.Workspace.GetX(t.Context(), fixtures.AcmeID).SuspendedAt)
}

func TestSuspensionTellsTheOwnerAndKeepsTheStaffOffTheNotice(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	h.suspend(t, c, fixtures.AcmeID, "abuse report")

	msgs := h.env.SystemMail.Messages()
	recipients := lo.Map(msgs, func(m messaging.EmailMessage, _ int) string { return m.To })
	require.Equal(t, []string{fixtures.OwnerJohnEmail}, recipients)
	assert.Contains(t, msgs[0].Text, "abuse report")
	assert.NotContains(t, msgs[0].Text, fixtures.StaffEnrolledEmail)
}

// The freeze is the core one: sends on /api are held, /collect and reads keep working,
// and sending goes through again once lifted.
func TestSuspendingFreezesSendsThroughOutboundAndNothingElse(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)
	send := h.env.ExternalWithToken(t, h.env.ScopedBearerFor(t, fixtures.FrozenStaffID, apitokens.ScopeEmailsSend))

	_, err := h.trySendVia(t, send, fixtures.TemplateFrozenStaffID, "held@example.com")
	held := testhelper.ExternalRefusal(t, err, http.StatusBadRequest, "a send is refused with a 4xx")
	assert.Equal(t, "the message was not sent: sending is suspended for this workspace", held.Detail.Value)
	assert.Empty(t, h.env.CustomerMail.Messages())

	// test writes: the event collection is the operation under test: a suspension must not stop it
	err = h.env.CollectWithKey(t, fixtures.FrozenStaffCollectKey).CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{})
	require.NoError(t, err, "/collect keeps working")
	reader := h.env.ExternalWithToken(t, h.env.ScopedBearerFor(t, fixtures.FrozenStaffID, apitokens.ScopeContactsRead))
	_, err = reader.ContactsList(t.Context(), externalapi.ContactsListParams{})
	require.NoError(t, err)

	h.unsuspend(t, c, fixtures.FrozenStaffID)
	resumed, err := h.trySendVia(t, send, fixtures.TemplateFrozenStaffID, "resumed@example.com")
	require.NoError(t, err)
	assert.NotNil(t, resumed)
}

func TestTheAuditEntryShowsSphericonStaffAndNeverTheStaffMember(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)
	h.suspend(t, c, fixtures.AcmeID, "abuse report")
	h.env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)

	page, err := h.env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAuditList(t.Context(), siteapi.SiteAuditListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	stored := h.env.DB.Scoped(fixtures.AcmeID).AuditEntry().Query().
		Where(auditentry.Action(events.ActionWorkspaceSuspend)).OnlyX(t.Context())
	got := lo.Filter(page.Items, func(e siteapi.AuditEntryResource, _ int) bool { return e.Action == events.ActionWorkspaceSuspend })
	ids := lo.Map(got, func(e siteapi.AuditEntryResource, _ int) siteapi.EntityId { return e.ID })
	require.Equal(t, []siteapi.EntityId{testhelper.EID[siteapi.EntityId](stored.ID)}, ids)
	assert.Equal(t, "Sphericon staff", got[0].Actor.Name.Value)
	assert.True(t, got[0].Actor.ID.IsNull())
}
