package site_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/tag"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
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
func TestSiteTagsDeleteIsRefusedWhileARuleOrAStepNamesTheTag(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	for name, tc := range map[string]struct {
		tagID int64
		users map[siteapi.SiteErrorUsedByKind][]string
	}{
		"in a Segment": {fixtures.TagNewsletterID, map[siteapi.SiteErrorUsedByKind][]string{
			siteapi.SiteErrorUsedByKindSegment: {fixtures.SegmentNewsletterReadersName},
		}},
		// An active Rule names the Tag in its Condition (RuleVipOnly) or in an Action (RuleMultiTrigger).
		"in an Automation and in Rules": {fixtures.TagVipID, map[siteapi.SiteErrorUsedByKind][]string{
			siteapi.SiteErrorUsedByKindAutomation: {fixtures.AutomationTagOnEngagementName},
			siteapi.SiteErrorUsedByKindRule:       {fixtures.RuleVipOnlyName, fixtures.RuleMultiTriggerName},
		}},
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteTagsDeleteParams{WorkspaceID: eid(fixtures.AcmeID), TagID: eid(tc.tagID)}

			err := john.SiteTagsDelete(t.Context(), params)

			refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
			users := usedBy(refused)
			assert.Equal(t, tc.users, users)
			kept, err := env.Unscoped.Tag.Query().Where(tag.ID(tc.tagID)).Exist(t.Context())
			require.NoError(t, err)
			assert.True(t, kept)
		})
	}
}

func TestSiteTagsDeleteRemovesATagNothingNames(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTagsDeleteParams{WorkspaceID: eid(fixtures.AcmeID), TagID: eid(fixtures.TagUnusedID)}

	err := john.SiteTagsDelete(t.Context(), params)

	require.NoError(t, err)
	kept, err := env.Unscoped.Tag.Query().Where(tag.ID(fixtures.TagUnusedID)).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, kept)
}

// integrationArchived reports whether the Integration is stored as discarded.
func integrationArchived(t *testing.T, env *testhelper.TestEnv, id int64) bool {
	t.Helper()
	stored, err := env.Unscoped.Integration.Get(t.Context(), id)
	require.NoError(t, err)
	return stored.DiscardedAt != nil
}

// The fixtures are Meridian's, whose work is live. A send with no From and no Integration of its own goes
// through the default of its Channel, and one that names an Integration through that one alone (ADR 0099).
func TestSiteIntegrationsDeleteIsRefusedWhileLiveWorkSendsThroughIt(t *testing.T) {
	env := testhelper.Setup(t)
	mona := env.SiteActor(t, fixtures.MeridianOwnerMonaEmail)

	for name, tc := range map[string]struct {
		integrationID int64
		users         map[siteapi.SiteErrorUsedByKind][]string
	}{
		// The scheduled Telegram Broadcast is no user of the email default.
		"as the email default": {fixtures.IntegrationMeridianDefaultID, map[siteapi.SiteErrorUsedByKind][]string{
			siteapi.SiteErrorUsedByKindBroadcast:  {fixtures.BroadcastMeridianScheduledName, fixtures.BroadcastMeridianSendingName},
			siteapi.SiteErrorUsedByKindAutomation: {fixtures.AutomationMeridianWelcomeName},
		}},
		"as the Telegram default": {fixtures.IntegrationMeridianTelegramID, map[siteapi.SiteErrorUsedByKind][]string{
			siteapi.SiteErrorUsedByKindBroadcast: {fixtures.BroadcastMeridianTelegramName},
		}},
		"named by a Broadcast": {fixtures.IntegrationMeridianNamedID, map[siteapi.SiteErrorUsedByKind][]string{
			siteapi.SiteErrorUsedByKindBroadcast: {fixtures.BroadcastMeridianNamedName},
		}},
		// An Enrollment that stands unfinished on a version keeps the Integrations of that version in use,
		// whether or not the Automation is active. The fixture isolates it with an inactive Automation: a
		// state Deactivate no longer leaves, since it ends the Enrollments (ADR 0212).
		"under an unfinished Enrollment": {fixtures.IntegrationMeridianEnrolledID, map[siteapi.SiteErrorUsedByKind][]string{
			siteapi.SiteErrorUsedByKindAutomation: {fixtures.AutomationMeridianEnrolledName},
		}},
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteIntegrationsDeleteParams{WorkspaceID: eid(fixtures.MeridianID), IntegrationID: eid(tc.integrationID)}

			err := mona.SiteIntegrationsDelete(t.Context(), params)

			refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
			users := usedBy(refused)
			assert.Equal(t, tc.users, users)
			archived := integrationArchived(t, env, tc.integrationID)
			assert.False(t, archived)
		})
	}
}

// History holds nothing: Historic's Broadcasts are sent and its Automation is inactive. Nor does a draft's
// email establish a dependency, or the live version of an inactive or archived Automation no Enrollment
// stands on any more. Each Automation of Meridian here sends its email steps through an Integration of its
// own, which nothing else uses.
func TestSiteIntegrationsDeleteArchivesOneNoLiveWorkSendsThrough(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		email                      string
		workspaceID, integrationID int64
	}{
		"the default of a Workspace with history alone": {fixtures.HistoricOwnerEmail, fixtures.HistoricID, fixtures.IntegrationHistoricDefaultID},
		"named by a sent Broadcast":                     {fixtures.HistoricOwnerEmail, fixtures.HistoricID, fixtures.IntegrationHistoricNamedID},
		"of a draft":                                    {fixtures.MeridianOwnerMonaEmail, fixtures.MeridianID, fixtures.IntegrationMeridianDraftOnlyID},
		"of HTTP and Tag steps":                         {fixtures.MeridianOwnerMonaEmail, fixtures.MeridianID, fixtures.IntegrationMeridianNoEmailID},
		"of an inactive Automation an Enrollment left":  {fixtures.MeridianOwnerMonaEmail, fixtures.MeridianID, fixtures.IntegrationMeridianInactiveID},
		"of an archived Automation":                     {fixtures.MeridianOwnerMonaEmail, fixtures.MeridianID, fixtures.IntegrationMeridianArchivedID},
	} {
		t.Run(name, func(t *testing.T) {
			owner := env.SiteActor(t, tc.email)
			params := siteapi.SiteIntegrationsDeleteParams{WorkspaceID: eid(tc.workspaceID), IntegrationID: eid(tc.integrationID)}

			err := owner.SiteIntegrationsDelete(t.Context(), params)

			require.NoError(t, err)
			archived := integrationArchived(t, env, tc.integrationID)
			assert.True(t, archived)
		})
	}
}

// sendingDomainDeleted reports whether the Sending domain is stored as discarded.
func sendingDomainDeleted(t *testing.T, env *testhelper.TestEnv, id int64) bool {
	t.Helper()
	stored, err := env.Unscoped.SendingDomain.Get(t.Context(), id)
	require.NoError(t, err)
	return stored.DiscardedAt != nil
}

// A Sending domain is used through the domain of a From address, not an id. A send with no From of its own
// goes out with the From of the Integration it goes through, the default's or another's (ADR 0099).
func TestSiteSendingDomainsDeleteIsRefusedWhileLiveWorkSendsFromIt(t *testing.T) {
	env := testhelper.Setup(t)
	mona := env.SiteActor(t, fixtures.MeridianOwnerMonaEmail)

	for name, tc := range map[string]struct {
		domainID int64
		users    map[siteapi.SiteErrorUsedByKind][]string
	}{
		"by the From of a Broadcast": {fixtures.SendingDomainMeridianNewsID, map[siteapi.SiteErrorUsedByKind][]string{
			siteapi.SiteErrorUsedByKindBroadcast: {fixtures.BroadcastMeridianFromNewsName},
		}},
		"by the From of the default Integration": {fixtures.SendingDomainMeridianID, map[siteapi.SiteErrorUsedByKind][]string{
			siteapi.SiteErrorUsedByKindBroadcast:  {fixtures.BroadcastMeridianScheduledName, fixtures.BroadcastMeridianSendingName},
			siteapi.SiteErrorUsedByKindAutomation: {fixtures.AutomationMeridianWelcomeName},
		}},
		"by the From of another Integration": {fixtures.SendingDomainMeridianRelayID, map[siteapi.SiteErrorUsedByKind][]string{
			siteapi.SiteErrorUsedByKindBroadcast:  {fixtures.BroadcastMeridianViaRelayName},
			siteapi.SiteErrorUsedByKindAutomation: {fixtures.AutomationMeridianViaRelayName},
		}},
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteSendingDomainsDeleteParams{WorkspaceID: eid(fixtures.MeridianID), SendingDomainID: eid(tc.domainID)}

			err := mona.SiteSendingDomainsDelete(t.Context(), params)

			refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
			users := usedBy(refused)
			assert.Equal(t, tc.users, users)
			deleted := sendingDomainDeleted(t, env, tc.domainID)
			assert.False(t, deleted)
		})
	}
}

func TestSiteSendingDomainsDeleteRemovesOneNoLiveWorkSendsFrom(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		email                 string
		workspaceID, domainID int64
	}{
		"of a failed Broadcast": {fixtures.MeridianOwnerMonaEmail, fixtures.MeridianID, fixtures.SendingDomainMeridianMailID},
		"of history alone":      {fixtures.HistoricOwnerEmail, fixtures.HistoricID, fixtures.SendingDomainHistoricID},
	} {
		t.Run(name, func(t *testing.T) {
			owner := env.SiteActor(t, tc.email)
			params := siteapi.SiteSendingDomainsDeleteParams{WorkspaceID: eid(tc.workspaceID), SendingDomainID: eid(tc.domainID)}

			err := owner.SiteSendingDomainsDelete(t.Context(), params)

			require.NoError(t, err)
			deleted := sendingDomainDeleted(t, env, tc.domainID)
			assert.True(t, deleted)
		})
	}
}

// A refusal is JSON, whatever the client asked, and offers no retry.
func TestASiteRefusalIsJSONWithNoRetry(t *testing.T) {
	env := testhelper.Setup(t)
	var header http.Header
	capture := siteapi.WithResponseEditor(func(_ context.Context, res *http.Response) error {
		header = res.Header
		return nil
	})
	john := env.SiteActorVia(t, fixtures.OwnerJohnEmail, capture)
	params := siteapi.SiteTagsDeleteParams{WorkspaceID: eid(fixtures.AcmeID), TagID: eid(fixtures.TagVipID)}

	err := john.SiteTagsDelete(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, header.Get("Content-Type"), "application/json")
	assert.Empty(t, header.Get("Retry-After"))
}

// A live form that asks for an email sends the confirmation email while the verified address rule is on, so the
// Sending domain of that email is in use (ADR 0428): the refusal names that form, not the live ones without the
// field nor the draft that has it.
func TestSiteSendingDomainDeleteRefusedThroughTheConfirmationEmailOfALiveForm(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	params := siteapi.SiteSendingDomainsDeleteParams{WorkspaceID: eid(fixtures.SqConfirmerID), SendingDomainID: eid(fixtures.SendingDomainSqConfirmerID)}

	err := owner.SiteSendingDomainsDelete(t.Context(), params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	users := usedBy(refused)
	assert.Equal(t, map[siteapi.SiteErrorUsedByKind][]string{siteapi.SiteErrorUsedByKindOnsiteForm: {fixtures.OnsiteFormSqConfirmerSignupName}}, users)
	kept := env.Unscoped.SendingDomain.GetX(t.Context(), fixtures.SendingDomainSqConfirmerID)
	assert.Nil(t, kept.DiscardedAt)
}

func TestSiteSendingDomainOfTheConfirmationEmailIsDeletedWhileNoLiveFormSendsIt(t *testing.T) {
	for name, tc := range map[string]struct{ workspace, domain int64 }{
		"the rule is off":                {fixtures.FormsReadyID, fixtures.SendingDomainFormsReadyID},
		"only a draft asks for an email": {fixtures.FormsDomainLostID, fixtures.SendingDomainFormsDomainLostID},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, fixtures.SqOwnerEmail)
			params := siteapi.SiteSendingDomainsDeleteParams{WorkspaceID: eid(tc.workspace), SendingDomainID: eid(tc.domain)}

			err := owner.SiteSendingDomainsDelete(t.Context(), params)

			require.NoError(t, err)
			domain := env.Unscoped.SendingDomain.GetX(t.Context(), tc.domain)
			assert.NotNil(t, domain.DiscardedAt)
		})
	}
}
