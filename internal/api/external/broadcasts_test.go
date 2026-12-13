package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Fixtures (workspace acme): BroadcastScheduled and BroadcastFailed (2 skipped) by id;
// SegmentProPlan is the rule segment "Pro & team members".
var (
	schedBroadcast  = entityIDString(fixtures.BroadcastScheduledID)
	failedBroadcast = entityIDString(fixtures.BroadcastFailedID)
	proSegment      = entityIDString(fixtures.SegmentProPlanID)
)

var (
	draftBroadcast = entityIDString(fixtures.BroadcastDraftID)
	sentBroadcast  = entityIDString(fixtures.BroadcastSentID)
)

var authorScopes = []apitokens.Scope{apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite}

func TestExternalBroadcastsAreCreatedAsDraftsAndEditedWhileDraft(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	ctx := t.Context()

	// test writes: the create over /api is the operation under test: the Broadcast answers as asserted, or refuses
	b, err := testhelper.CreateEmailBroadcast(ctx, c, &externalapi.CreateEmailBroadcastInput{
		Name:    "Spring sale",
		Content: testhelper.ExternalEmailContent(externalapi.EmailBroadcastContentInput{Subject: externalapi.NewOptString("Big news")}),
	})
	require.NoError(t, err)
	assert.Equal(t, externalapi.BroadcastSendStateDraft, b.Response.SendState)
	assert.Equal(t, "Big news", b.Response.Content.Subject)
	assert.True(t, b.Response.SegmentId.IsNull(), "no Segment yet")

	_, err = testhelper.GetEmailBroadcast(ctx, c, externalapi.BroadcastsGetParams{ID: b.Response.ID})
	require.NoError(t, err)

	// test writes: the update over /api is the operation under test: the Broadcast answers as asserted, or refuses
	updated, err := testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{Name: externalapi.NewOptName("Spring sale v2")},
		externalapi.BroadcastsUpdateParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(b.Response.ID))))), ID: b.Response.ID})
	require.NoError(t, err)
	assert.Equal(t, "Spring sale v2", updated.Name)

	// A scheduled broadcast is no longer editable.
	// test writes: the update over /api is the operation under test: the Broadcast answers as asserted, or refuses
	_, err = testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{Name: externalapi.NewOptName("x")},
		externalapi.BroadcastsUpdateParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(schedBroadcast))))), ID: schedBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusConflict)

	listed, err := c.BroadcastsList(ctx, externalapi.BroadcastsListParams{})
	require.NoError(t, err)
	assert.NotEmpty(t, listed.Items)
}

// The one pagination smoke of the external surface: the envelope is copied from the module's page.
// The /api body of an update is a merge patch with the fields /site has: a null clears the From
// name, an absent key keeps it and the Segment.
func TestExternalBroadcastsUpdateClearsANullAndKeepsAnAbsentField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	ctx := t.Context()
	// The draft has a Segment and a From name.
	params := externalapi.BroadcastsUpdateParams{ID: entityIDString(fixtures.BroadcastProSegmentID)}
	params.IfMatch = testhelper.ETag(env.BroadcastRevision(ctx, t, testhelper.Key(params.ID)))

	var none externalapi.OptNilString
	none.SetToNull()
	// test writes: the update over /api is the operation under test: the Broadcast answers as asserted, or refuses
	got, err := testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{Content: testhelper.ExternalEmailContent(externalapi.EmailBroadcastContentInput{FromName: none})}, params)
	require.NoError(t, err)
	assert.Empty(t, got.Content.FromName.Or(""), "a null clears the From name")
	assert.Equal(t, externalapi.NewNilEntityId(proSegment), got.SegmentId, "an absent Segment is kept")
}

func TestExternalBroadcastsListPaginates(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)

	broadcastIDs := func(items []externalapi.BroadcastSummary) []externalapi.EntityId {
		return lo.Map(items, func(b externalapi.BroadcastSummary, _ int) externalapi.EntityId { return b.ID })
	}
	firstFour, err := c.BroadcastsList(t.Context(), externalapi.BroadcastsListParams{Limit: externalapi.NewOptInt32(4)})
	require.NoError(t, err)
	four := broadcastIDs(firstFour.Items)

	pages := cursorPages(t, func(cursor externalapi.OptString) (*externalapi.BroadcastList, error) {
		return c.BroadcastsList(t.Context(), externalapi.BroadcastsListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(2)})
	})
	require.NotEmpty(t, lo.Drop(pages, 2), "more than four Broadcasts")
	assert.Equal(t, four, broadcastIDs(lo.Flatten(pages[:2])), "pages of two hold the first four, in the order a page of four does")
	assert.Empty(t, lo.FindDuplicates(broadcastIDs(lo.Flatten(pages))), "no Broadcast is read twice")
}

func TestExternalBroadcastSegmentIsChangedToAnotherSegment(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	ctx := t.Context()

	b, err := c.BroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentId: proSegment},
		externalapi.BroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), ID: draftBroadcast})
	require.NoError(t, err)
	id, ok := b.Response.SegmentId.Get()
	require.True(t, ok)
	assert.Equal(t, proSegment, id)
	assert.Equal(t, externalapi.BroadcastSendStateDraft, b.Response.SendState, "setting a Segment never sends or schedules")

	changed, err := c.BroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentId: entityIDString(fixtures.SegmentAllContactsAcmeID)},
		externalapi.BroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), ID: draftBroadcast})
	require.NoError(t, err)
	assert.Equal(t, externalapi.NewNilEntityId(entityIDString(fixtures.SegmentAllContactsAcmeID)), changed.Response.SegmentId)

	_, err = c.BroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentId: entityIDString(999999)},
		externalapi.BroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), ID: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	_, err = c.BroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentId: proSegment},
		externalapi.BroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(schedBroadcast))))), ID: schedBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusConflict)
}

func TestExternalBroadcastTestSendGoesToOneAddressOnly(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	ctx := t.Context()

	// test writes: the test send over /api is the operation under test: the Broadcast answers as asserted, or refuses
	res, err := testhelper.TestSendEmailBroadcast(ctx, c, &externalapi.TestSendEmailBroadcastInput{Email: "qa@test.dev"},
		externalapi.BroadcastsTestSendParams{ID: draftBroadcast})
	require.NoError(t, err)

	assert.Equal(t, externalapi.EmailAddress("hello@codebasics.dev"), res.From, "the answer names the From it went out from")
	assert.False(t, res.Captured, "the Workspace's Integration delivers it")
	msgs := env.CustomerMail.Messages()
	recipients := lo.Map(msgs, func(m messaging.EmailMessage, _ int) string { return m.To })
	assert.Equal(t, []string{"qa@test.dev"}, recipients)
	assert.Equal(t, broadcast.SendStateDraft, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).SendState, "a test send does not touch the lifecycle")
}

// An email Test send through a Test inbox answers that the preview was captured there, not sent to
// the address named (ADR 0058), as /site's does.
func TestExternalBroadcastTestSendThroughATestInboxIsCaptured(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	ctx := t.Context()
	// test writes: the Test inbox Integration created through /site is what the Test send is asserted to be captured by
	inbox, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName("Test inbox"),
		Config: siteapi.SiteCreateIntegrationConfigInput{
			OneOf: siteapi.NewInboxConfigInputSiteCreateIntegrationConfigInputSum(siteapi.InboxConfigInput{Kind: siteapi.InboxConfigInputKindInbox}),
		},
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	var through externalapi.OptNilEntityId
	through.SetTo(externalapi.EntityId(inbox.ID))
	// test writes: the update over /api is the operation under test: the Broadcast answers as asserted, or refuses
	_, err = testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{
		IntegrationId: through,
	}, externalapi.BroadcastsUpdateParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, fixtures.BroadcastDraftID)))), ID: draftBroadcast})
	require.NoError(t, err)

	// test writes: the test send over /api is the operation under test: the Broadcast answers as asserted, or refuses
	res, err := testhelper.TestSendEmailBroadcast(ctx, c, &externalapi.TestSendEmailBroadcastInput{Email: "qa@test.dev"},
		externalapi.BroadcastsTestSendParams{ID: draftBroadcast})
	require.NoError(t, err)

	assert.True(t, res.Captured, "the Broadcast's Test inbox keeps it")
	assert.NotEmpty(t, res.From, "a captured preview still names the From it went out from")
	assert.Empty(t, env.CustomerMail.Messages(), "nothing is delivered")
}

func TestExternalBroadcastReport(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	ctx := t.Context()

	r, err := c.BroadcastsReport(ctx, externalapi.BroadcastsReportParams{ID: failedBroadcast})
	require.NoError(t, err)
	assert.Equal(t, externalapi.BroadcastSendStateFailed, r.SendState)
	assert.EqualValues(t, 2, r.SkippedCount)
	assert.EqualValues(t, 3, r.FailedCount)

	sent, err := c.BroadcastsReport(ctx, externalapi.BroadcastsReportParams{ID: sentBroadcast})
	require.NoError(t, err)
	sr := sent
	// The figures are the recipients' (fixtures: 11 sent, 5 opened, 2 clicked).
	assert.EqualValues(t, 11, sr.RecipientsTotal)
	assert.EqualValues(t, 11, sr.SentCount)
	assert.EqualValues(t, 5, sr.OpenedCount.Value.Value)
	assert.EqualValues(t, 2, sr.ClickedCount)
	cancelled, err := c.BroadcastsReport(ctx, externalapi.BroadcastsReportParams{ID: testhelper.EID[externalapi.EntityId](fixtures.BroadcastCancelledID)})
	require.NoError(t, err)
	require.False(t, cancelled.MachineOpenedCount.Null, "a cancelled Broadcast that began sending has its machine opens counted")
	assert.Zero(t, cancelled.MachineOpenedCount.Value.Value)
}

func TestExternalBroadcastsRequireScopes(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	readOnly := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead)
	noScope := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	// read scope reads...
	_, err := testhelper.GetEmailBroadcast(ctx, readOnly, externalapi.BroadcastsGetParams{ID: draftBroadcast})
	require.NoError(t, err)
	_, err = readOnly.BroadcastsReport(ctx, externalapi.BroadcastsReportParams{ID: sentBroadcast})
	require.NoError(t, err)

	// ...but cannot write, set the Segment or test-send.
	// test writes: the create over /api is the operation under test: the Broadcast answers as asserted, or refuses
	_, err = testhelper.CreateEmailBroadcast(ctx, readOnly, &externalapi.CreateEmailBroadcastInput{Name: "x", SegmentId: externalapi.NewOptEntityId(entityIDString(fixtures.SegmentAllContactsAcmeID))})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	// test writes: the update over /api is the operation under test: the Broadcast answers as asserted, or refuses
	_, err = testhelper.UpdateEmailBroadcast(ctx, readOnly, &externalapi.UpdateEmailBroadcastInput{}, externalapi.BroadcastsUpdateParams{IfMatch: testhelper.ETag(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))), ID: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	_, err = readOnly.BroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentId: entityIDString(fixtures.SegmentAllContactsAcmeID)},
		externalapi.BroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), ID: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	// test writes: the test send over /api is the operation under test: the Broadcast answers as asserted, or refuses
	_, err = testhelper.TestSendEmailBroadcast(ctx, readOnly, &externalapi.TestSendEmailBroadcastInput{Email: "qa@test.dev"}, externalapi.BroadcastsTestSendParams{ID: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assert.Empty(t, env.CustomerMail.Messages())

	// A token without any broadcast scope reads nothing.
	_, err = noScope.BroadcastsList(ctx, externalapi.BroadcastsListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	_, err = noScope.BroadcastsReport(ctx, externalapi.BroadcastsReportParams{ID: sentBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

func TestExternalBroadcastScheduleNeedsTheSendScope(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	when := time.Now().Add(48 * time.Hour).UTC().Truncate(time.Second)
	body := &externalapi.ScheduleBroadcastInput{ScheduledAt: externalapi.Timestamp(when)}

	// Authoring scopes are not enough to send, in either direction.
	author := env.ExternalScoped(t, authorScopes...)
	_, err := author.BroadcastsSchedule(ctx, body, externalapi.BroadcastsScheduleParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), ID: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	_, err = author.BroadcastsUnschedule(ctx, externalapi.BroadcastsUnscheduleParams{ID: schedBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assert.Equal(t, broadcast.SendStateDraft, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).SendState)
	assert.Equal(t, broadcast.SendStateScheduled, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastScheduledID).SendState)

	// emails:send is a different lock.
	emailer := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	_, err = emailer.BroadcastsSchedule(ctx, body, externalapi.BroadcastsScheduleParams{IfMatch: testhelper.ETag(1), ID: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	// broadcasts:send alone schedules and unschedules.
	sender := env.ExternalScoped(t, apitokens.ScopeBroadcastsSend)
	b, err := sender.BroadcastsSchedule(ctx, body, externalapi.BroadcastsScheduleParams{IfMatch: testhelper.ETag(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))), ID: draftBroadcast})
	require.NoError(t, err)
	assert.Equal(t, externalapi.BroadcastSendStateScheduled, b.Response.SendState)
	sched, ok := b.Response.ScheduledAt.Get()
	require.True(t, ok)
	assert.True(t, when.Equal(time.Time(sched)))

	b, err = sender.BroadcastsUnschedule(ctx, externalapi.BroadcastsUnscheduleParams{ID: draftBroadcast})
	require.NoError(t, err)
	assert.Equal(t, externalapi.BroadcastSendStateDraft, b.Response.SendState)
	assert.Nil(t, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).ScheduledAt)
}

func TestExternalBroadcastScheduleRefusesWhatCannotBeScheduled(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsSend)
	body := &externalapi.ScheduleBroadcastInput{ScheduledAt: externalapi.Timestamp(time.Now().Add(time.Hour))}

	_, err := c.BroadcastsSchedule(ctx, body, externalapi.BroadcastsScheduleParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(sentBroadcast))))), ID: sentBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusConflict, "a sent broadcast is history")
	_, err = c.BroadcastsSchedule(ctx, body, externalapi.BroadcastsScheduleParams{IfMatch: testhelper.ETag(1), ID: entityIDString(999999)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	_, err = c.BroadcastsUnschedule(ctx, externalapi.BroadcastsUnscheduleParams{ID: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusConflict, "nothing to unschedule on a draft")
	_, err = c.BroadcastsUnschedule(ctx, externalapi.BroadcastsUnscheduleParams{ID: entityIDString(999999)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

func TestExternalBroadcastsAreIsolatedToTheTokensWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// The Globex tenant's committed broadcast and segment.
	foreignID := entityIDString(fixtures.BroadcastGlobexID)
	foreignSegID := int64(fixtures.SegmentGlobexID)

	c := env.ExternalScoped(t, authorScopes...) // bound to workspace 1

	list, err := c.BroadcastsList(ctx, externalapi.BroadcastsListParams{})
	require.NoError(t, err)
	for _, item := range list.Items {
		assert.NotEqual(t, foreignID, item.ID, "another tenant's broadcast leaked")
	}

	_, err = testhelper.GetEmailBroadcast(ctx, c, externalapi.BroadcastsGetParams{ID: foreignID})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	// test writes: the update over /api is the operation under test: the Broadcast answers as asserted, or refuses
	_, err = testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{Name: externalapi.NewOptName("hijack")}, externalapi.BroadcastsUpdateParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(foreignID))))), ID: foreignID})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	_, err = c.BroadcastsArchive(ctx, externalapi.BroadcastsArchiveParams{ID: foreignID})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	_, err = c.BroadcastsReport(ctx, externalapi.BroadcastsReportParams{ID: foreignID})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	// test writes: the test send over /api is the operation under test: the Broadcast answers as asserted, or refuses
	_, err = testhelper.TestSendEmailBroadcast(ctx, c, &externalapi.TestSendEmailBroadcastInput{Email: "qa@test.dev"}, externalapi.BroadcastsTestSendParams{ID: foreignID})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	assert.Empty(t, env.CustomerMail.Messages())
	_, err = c.BroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentId: entityIDString(fixtures.SegmentAllContactsAcmeID)}, externalapi.BroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(foreignID))))), ID: foreignID})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	// Another workspace's segment cannot be the Segment of our broadcast.
	_, err = c.BroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentId: entityIDString(foreignSegID)},
		externalapi.BroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), ID: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	assert.Equal(t, fixtures.BroadcastGlobexName, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastGlobexID).Name, "the foreign broadcast is untouched")
}

// An archived Segment leaves new work: a draft cannot be pointed at it, and a refused call
// changes nothing.
func TestExternalBroadcastSegmentRefusesAnArchivedSegment(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	ctx := t.Context()
	before := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)

	_, err := c.BroadcastsSetSegment(ctx,
		&externalapi.SetBroadcastSegmentInput{SegmentId: entityIDString(fixtures.SegmentArchivedID)},
		externalapi.BroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), ID: draftBroadcast})
	problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, problem.Detail.Value, fixtures.SegmentArchivedName, "the refusal names the archived Segment")

	after := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	assert.Equal(t, before.SegmentID, after.SegmentID)
}

// A Broadcast that already points at an archived Segment keeps showing it.
func TestExternalBroadcastKeepsShowingItsArchivedSegment(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead)
	ctx := t.Context()

	b, err := testhelper.GetEmailBroadcast(ctx, c, externalapi.BroadcastsGetParams{ID: entityIDString(fixtures.BroadcastArchivedID)})
	require.NoError(t, err)
	segmentID, ok := b.SegmentId.Get()
	require.True(t, ok)
	assert.Equal(t, entityIDString(fixtures.SegmentArchivedID), segmentID)
}

func TestExternalBroadcastSegmentRefusesAForeignSegment(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	ctx := t.Context()
	before := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).SegmentID

	_, err := c.BroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentId: entityIDString(fixtures.SegmentGlobexID)},
		externalapi.BroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), ID: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, before, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).SegmentID)
}

// Cancel ends a sending Broadcast with the write scope alone (ADR 0150): it only narrows reach. The
// answer is the cancelled Broadcast and how many Recipients it left unsent, and its report shows them
// cancelled, none pending.
func TestExternalBroadcastCancelEndsASendingBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.DispatchID, authorScopes...))
	sending := entityIDString(fixtures.BroadcastDispatchAID)

	b, err := c.BroadcastsCancel(ctx, externalapi.BroadcastsCancelParams{ID: sending})
	require.NoError(t, err)
	report, err := c.BroadcastsReport(ctx, externalapi.BroadcastsReportParams{ID: sending})
	require.NoError(t, err)

	assert.Equal(t, externalapi.BroadcastSendStateCancelled, b.Response.SendState)
	assert.Equal(t, externalapi.NewOptInt32(1), b.Response.Unsent)
	assert.Equal(t, externalapi.BroadcastSendStateCancelled, report.SendState)
	assert.EqualValues(t, 1, report.CancelledCount)
	assert.Zero(t, report.PendingCount)
}

// Only a sending Broadcast is cancelled: a draft, a scheduled, a sent, a failed and a cancelled one
// are a 409, and an unknown one a 404.
func TestExternalBroadcastCancelRefusesWhatIsNotSending(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, authorScopes...)
	sending := entityIDString(fixtures.BroadcastSendingID)
	_, err := c.BroadcastsCancel(ctx, externalapi.BroadcastsCancelParams{ID: sending})
	require.NoError(t, err)

	for _, id := range []externalapi.EntityId{draftBroadcast, schedBroadcast, sentBroadcast, failedBroadcast, sending} {
		_, err := c.BroadcastsCancel(ctx, externalapi.BroadcastsCancelParams{ID: id})
		testhelper.ExternalRefusal(t, err, http.StatusConflict, "broadcast %d", id)
	}
	_, err = c.BroadcastsCancel(ctx, externalapi.BroadcastsCancelParams{ID: entityIDString(999999)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	assert.Equal(t, broadcast.SendStateDraft, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).SendState)
}
