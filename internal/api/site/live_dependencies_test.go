package site_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/integrationdeletion"
)

func usedBy(refused siteapi.SiteError) map[siteapi.SiteErrorUsedByKind][]string {
	out := map[siteapi.SiteErrorUsedByKind][]string{}
	for _, u := range refused.UsedBy {
		out[u.Kind] = append(out[u.Kind], u.Name)
	}
	return out
}

// A Tag that an Automation step or a Segment rule (at any depth) names cannot be deleted: the
// 409 names both kinds of user, and the Tag stays (ADR 0049).
func TestSiteTagDeleteRefusedWhileARuleOrAStepNamesIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	err := c.SiteTagsDelete(ctx, siteapi.SiteTagsDeleteParams{WorkspaceID: ws, TagID: idStr(fixtures.TagNewsletterID)})
	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, map[siteapi.SiteErrorUsedByKind][]string{siteapi.SiteErrorUsedByKindSegment: {fixtures.SegmentNewsletterReadersName}}, usedBy(refused))

	err = c.SiteTagsDelete(ctx, siteapi.SiteTagsDeleteParams{WorkspaceID: ws, TagID: idStr(fixtures.TagVipID)})
	refused = testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, map[siteapi.SiteErrorUsedByKind][]string{
		siteapi.SiteErrorUsedByKindAutomation: {fixtures.AutomationTagOnEngagementName},
		// An active Rule names the Tag in its Condition (RuleVipOnly) or in an Action (RuleMultiTrigger).
		siteapi.SiteErrorUsedByKindRule: {fixtures.RuleVipOnlyName, fixtures.RuleMultiTriggerName},
	}, usedBy(refused))

	_, err = env.DB.Scoped(fixtures.AcmeID).Tag().Get(ctx, fixtures.TagVipID)
	require.NoError(t, err)
}

// A Tag nothing names is deleted.
func TestSiteTagDeleteUnusedTag(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	err := c.SiteTagsDelete(ctx, siteapi.SiteTagsDeleteParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), TagID: idStr(fixtures.TagUnusedID)})
	require.NoError(t, err)

	err = c.SiteTagsDelete(ctx, siteapi.SiteTagsDeleteParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), TagID: idStr(fixtures.TagUnusedID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// The default Integration is used by a scheduled or sending Broadcast that names none, and by an
// active Automation that sends email.
func TestSiteDefaultIntegrationArchiveRefusedWhileLiveWorkUsesIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MeridianOwnerMonaEmail)

	err := deleteIntegrationOf(t, c, testhelper.EID[siteapi.EntityID](fixtures.MeridianID), fixtures.IntegrationMeridianDefaultID)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, map[siteapi.SiteErrorUsedByKind][]string{
		siteapi.SiteErrorUsedByKindBroadcast:  {fixtures.BroadcastMeridianScheduledName, fixtures.BroadcastMeridianSendingName},
		siteapi.SiteErrorUsedByKindAutomation: {fixtures.AutomationMeridianWelcomeName},
	}, usedBy(refused))
}

// Once only sent Broadcasts and an inactive Automation remain, the default Integration is archived.
// Fixture: Historic, whose Broadcasts are history and whose Automation is inactive.
func TestSiteDefaultIntegrationIsArchivedOnceOnlyHistoryUsesIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.HistoricOwnerEmail)

	err := deleteIntegrationOf(t, c, testhelper.EID[siteapi.EntityID](fixtures.HistoricID), fixtures.IntegrationHistoricDefaultID)

	require.NoError(t, err)
}

// An Integration that is not the default is used only by a Broadcast that names it.
func TestSiteIntegrationArchiveNamedByALiveBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MeridianOwnerMonaEmail)

	err := deleteIntegrationOf(t, c, testhelper.EID[siteapi.EntityID](fixtures.MeridianID), fixtures.IntegrationMeridianNamedID)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, map[siteapi.SiteErrorUsedByKind][]string{siteapi.SiteErrorUsedByKindBroadcast: {fixtures.BroadcastMeridianNamedName}}, usedBy(refused))
}

// A Broadcast that names the Integration is no user of it once it is sent. Fixture: Historic's Named
// Integration, named by a sent Broadcast.
func TestSiteNamedIntegrationIsArchivedOnceItsBroadcastIsSent(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.HistoricOwnerEmail)

	err := deleteIntegrationOf(t, c, testhelper.EID[siteapi.EntityID](fixtures.HistoricID), fixtures.IntegrationHistoricNamedID)

	require.NoError(t, err)
}

// A Sending domain is used through the domain of a From address, not an id: a scheduled Broadcast
// from news.meridian.test blocks that domain, and a failed one from mail.meridian.test does not block
// this.
func TestSiteSendingDomainDeleteRefusedThroughAFromAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MeridianOwnerMonaEmail)

	refused := testhelper.SiteRefusal(t, deleteSendingDomainOf(t, c, testhelper.EID[siteapi.EntityID](fixtures.MeridianID), fixtures.SendingDomainMeridianNewsID), http.StatusConflict)
	assert.Equal(t, map[siteapi.SiteErrorUsedByKind][]string{siteapi.SiteErrorUsedByKindBroadcast: {fixtures.BroadcastMeridianFromNewsName}}, usedBy(refused))

	deleteErr := deleteSendingDomainOf(t, c, testhelper.EID[siteapi.EntityID](fixtures.MeridianID), fixtures.SendingDomainMeridianMailID)
	require.NoError(t, deleteErr)
}

// A Broadcast with no From and an active Automation send from the default Integration's configured
// From (hello@meridian.test), so that domain is refused until nothing live sends from it.
func TestSiteSendingDomainDeleteRefusedThroughTheConfiguredFrom(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MeridianOwnerMonaEmail)

	err := deleteSendingDomainOf(t, c, testhelper.EID[siteapi.EntityID](fixtures.MeridianID), fixtures.SendingDomainMeridianID)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, map[siteapi.SiteErrorUsedByKind][]string{
		siteapi.SiteErrorUsedByKindBroadcast:  {fixtures.BroadcastMeridianScheduledName, fixtures.BroadcastMeridianSendingName},
		siteapi.SiteErrorUsedByKindAutomation: {fixtures.AutomationMeridianWelcomeName},
	}, usedBy(refused))
}

// Once the Broadcasts that send from the configured From are sent and its Automation is inactive,
// the domain is deleted. Fixture: Historic.
func TestSiteSendingDomainIsDeletedOnceOnlyHistoryUsesTheConfiguredFrom(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.HistoricOwnerEmail)

	err := deleteSendingDomainOf(t, c, testhelper.EID[siteapi.EntityID](fixtures.HistoricID), fixtures.SendingDomainHistoricID)

	require.NoError(t, err)
}

// A live form that asks for an email sends the confirmation email while the verified address rule is on, so the
// Sending domain of that email is in use (ADR 0428): the refusal names that form, not the live ones without the
// field nor the draft that has it.
func TestSiteSendingDomainDeleteRefusedThroughTheConfirmationEmailOfALiveForm(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SqOwnerEmail)

	err := deleteSendingDomainOf(t, c, testhelper.EID[siteapi.EntityID](fixtures.SqConfirmerID), fixtures.SendingDomainSqConfirmerID)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, map[siteapi.SiteErrorUsedByKind][]string{siteapi.SiteErrorUsedByKindOnsiteForm: {fixtures.OnsiteFormSqConfirmerSignupName}}, usedBy(refused))
}

func TestSiteSendingDomainOfTheConfirmationEmailIsDeletedWhileNoLiveFormSendsIt(t *testing.T) {
	for name, tc := range map[string]struct{ workspace, domain int64 }{
		"the rule is off":                {fixtures.FormsReadyID, fixtures.SendingDomainFormsReadyID},
		"only a draft asks for an email": {fixtures.FormsDomainLostID, fixtures.SendingDomainFormsDomainLostID},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.SiteActor(t, fixtures.SqOwnerEmail)

			workspace := testhelper.EID[siteapi.EntityID](tc.workspace)

			err := deleteSendingDomainOf(t, c, workspace, tc.domain)

			require.NoError(t, err)
			domain, err := c.SiteSendingDomainsGet(t.Context(), siteapi.SiteSendingDomainsGetParams{WorkspaceID: workspace, SendingDomainID: idStr(tc.domain)})
			require.NoError(t, err)
			assert.False(t, domain.DiscardedAt.IsNull())
		})
	}
}

// A draft's email does not establish a dependency, nor does the live version of an inactive or
// archived Automation no Enrollment stands on any more. Each Automation sends its email steps
// through an Integration of its own, which nothing else uses.
func TestDraftOnlyAndStoppedSendingDoNotPreventIntegrationRemoval(t *testing.T) {
	for _, tc := range []struct {
		name        string
		integration int64
	}{
		{name: "draft only", integration: fixtures.IntegrationMeridianDraftOnlyID},
		{name: "HTTP and Tags send no email", integration: fixtures.IntegrationMeridianNoEmailID},
		{name: "inactive", integration: fixtures.IntegrationMeridianInactiveID},
		{name: "archived", integration: fixtures.IntegrationMeridianArchivedID},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			s := env.DB.Scoped(fixtures.MeridianID)
			ctx := t.Context()

			require.NoError(t, testhelper.Module[*integrationdeletion.UseCase](env).Delete(ctx, s, tc.integration))

			deleted, err := testhelper.Module[*integrations.Module](env).Get(ctx, s, tc.integration)
			require.NoError(t, err)
			assert.NotNil(t, deleted.DiscardedAt)
		})
	}
}

// A Broadcast that names no Integration sends through its own Channel's default, never another
// Channel's (ADR 0099): a scheduled Telegram one blocks deleting the Telegram default and is no
// user of the email default.
func TestSiteTelegramBroadcastUsesTheTelegramDefaultOnly(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MeridianOwnerMonaEmail)

	refused := testhelper.SiteRefusal(t, deleteIntegrationOf(t, c, testhelper.EID[siteapi.EntityID](fixtures.MeridianID), fixtures.IntegrationMeridianTelegramID), http.StatusConflict)
	assert.Equal(t, map[siteapi.SiteErrorUsedByKind][]string{siteapi.SiteErrorUsedByKindBroadcast: {fixtures.BroadcastMeridianTelegramName}}, usedBy(refused))

	refused = testhelper.SiteRefusal(t, deleteIntegrationOf(t, c, testhelper.EID[siteapi.EntityID](fixtures.MeridianID), fixtures.IntegrationMeridianDefaultID), http.StatusConflict,
		"the email default is still used by the email Broadcasts")
	assert.NotContains(t, usedBy(refused)[siteapi.SiteErrorUsedByKindBroadcast], fixtures.BroadcastMeridianTelegramName)
}

// A send with no From of its own goes out with the From of the Integration it goes through, so a
// Broadcast and an Automation step through a non-default Integration use that Integration's From
// domain, not the default's (ADR 0099).
func TestSiteSendingDomainIsUsedThroughTheFromOfTheIntegrationASendGoesThrough(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MeridianOwnerMonaEmail)

	refused := testhelper.SiteRefusal(t, deleteSendingDomainOf(t, c, testhelper.EID[siteapi.EntityID](fixtures.MeridianID), fixtures.SendingDomainMeridianRelayID), http.StatusConflict)
	assert.Equal(t, map[siteapi.SiteErrorUsedByKind][]string{
		siteapi.SiteErrorUsedByKindBroadcast:  {fixtures.BroadcastMeridianViaRelayName},
		siteapi.SiteErrorUsedByKindAutomation: {fixtures.AutomationMeridianViaRelayName},
	}, usedBy(refused))

	refused = testhelper.SiteRefusal(t, deleteSendingDomainOf(t, c, testhelper.EID[siteapi.EntityID](fixtures.MeridianID), fixtures.SendingDomainMeridianID), http.StatusConflict,
		"the default's domain is still used by the Broadcasts through the default")
	users := usedBy(refused)
	assert.NotContains(t, users[siteapi.SiteErrorUsedByKindBroadcast], fixtures.BroadcastMeridianViaRelayName)
	assert.NotContains(t, users[siteapi.SiteErrorUsedByKindAutomation], fixtures.AutomationMeridianViaRelayName)
}

// An Enrollment that stands unfinished on a version keeps the Integrations of that version in use,
// whether or not the Automation is active, until it finishes (ADR 0099). The fixture isolates it
// with an inactive Automation: a state Deactivate no longer leaves, since it ends the Enrollments
// (ADR 0212).
func TestSiteIntegrationIsUsedByTheVersionAnUnfinishedEnrollmentStandsOn(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MeridianOwnerMonaEmail)
	ctx := t.Context()

	refused := testhelper.SiteRefusal(t, deleteIntegrationOf(t, c, testhelper.EID[siteapi.EntityID](fixtures.MeridianID), fixtures.IntegrationMeridianEnrolledID), http.StatusConflict)
	assert.Equal(t, map[siteapi.SiteErrorUsedByKind][]string{siteapi.SiteErrorUsedByKindAutomation: {fixtures.AutomationMeridianEnrolledName}}, usedBy(refused))

	env.Feed(t, func(tx *ent.Client) error {
		// test writes: the Enrollment's exit is what the test checks, the Integration is refused while it stands and deleted once it is out
		_, err := testhelper.Module[*automations.Module](env).Exit(ctx, tx.Scoped(fixtures.MeridianID), fixtures.AutomationMeridianEnrolledID, fixtures.ContactMeridianEnrolledID)
		return err
	})
	deleteErr := deleteIntegrationOf(t, c, testhelper.EID[siteapi.EntityID](fixtures.MeridianID), fixtures.IntegrationMeridianEnrolledID)
	require.NoError(t, deleteErr)
}

// The site independently keeps its response to invalid input and the refusal to remove a Tag in use.
func TestSiteWireRefusalsUseFormValidation(t *testing.T) {
	env := testhelper.Setup(t)
	capture := siteapi.WithResponseEditor(func(_ context.Context, res *http.Response) error {
		assert.Contains(t, res.Header.Get("Content-Type"), "application/json")
		assert.Empty(t, res.Header.Get("Retry-After"))
		return nil
	})
	c := env.SiteActorVia(t, fixtures.OwnerJohnEmail, capture)
	_, err := createTopic(t, c, "  ")
	bad := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(bad.Fields), "name")

	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	err = c.SiteTagsDelete(t.Context(), siteapi.SiteTagsDeleteParams{WorkspaceID: ws, TagID: idStr(fixtures.TagVipID)})
	busy := testhelper.SiteRefusal(t, err, http.StatusConflict)

	assert.Contains(t, usedBy(busy)[siteapi.SiteErrorUsedByKindAutomation], fixtures.AutomationTagOnEngagementName)
}
