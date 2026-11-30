package site_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func setTimezone(t *testing.T, c *siteapi.Client, workspaceID siteapi.WorkspaceId, name string) *siteapi.SiteWorkspaceResource {
	t.Helper()
	res, err := trySetTimezone(t, c, workspaceID, name)
	require.NoError(t, err)
	return res
}

// trySetTimezone is setTimezone for a test that expects the refusal.
func trySetTimezone(t *testing.T, c *siteapi.Client, workspaceID siteapi.WorkspaceId, name string) (*siteapi.SiteWorkspaceResource, error) {
	t.Helper()
	return c.SiteWorkspacesSetTimezone(t.Context(),
		&siteapi.SiteWorkspaceTimezoneInput{Revision: testhelper.SiteWorkspaceRevision(t.Context(), c, workspaceID), Timezone: siteapi.TimeZoneName(name)},
		siteapi.SiteWorkspacesSetTimezoneParams{WorkspaceId: workspaceID})
}

func TestAWorkspaceReportsInUTCUntilAnOwnerSetsAZone(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	list, err := owner.SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	ids := listedWorkspaceIDs(list)
	require.Equal(t, []siteapi.WorkspaceId{fixtures.AcmePublicID}, ids)
	assert.Equal(t, siteapi.TimeZoneName("UTC"), list[0].Timezone)
}

func TestAnOwnerSetsTheTimezoneAndItIsRecordedInTheAuditLog(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	updated := setTimezone(t, owner, fixtures.AcmePublicID, "Europe/Berlin")
	assert.Equal(t, siteapi.TimeZoneName("Europe/Berlin"), updated.Timezone)

	list, err := owner.SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	assert.Equal(t, siteapi.TimeZoneName("Europe/Berlin"), list[0].Timezone)

	published := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	publishedActions := lo.Map(published, func(e *events.AuditEntry, _ int) string { return e.Action })
	require.Equal(t, []string{events.ActionWorkspaceUpdate}, publishedActions)
	entry := published[0]
	assert.Equal(t, testhelper.ID(fixtures.AcmeID), entry.TargetID)
	diff, err := json.Marshal(entry.Diff)
	require.NoError(t, err)
	assert.JSONEq(t, `{"timezone":{"from":null,"to":"Europe/Berlin"}}`, string(diff))

	recorded := entriesNamed(t, env, fixtures.OwnerJohnEmail, fixtures.AcmePublicID, events.ActionWorkspaceUpdate)
	recordedTargets := auditTargetIDs(recorded)
	require.Equal(t, []string{testhelper.ID(fixtures.AcmeID)}, recordedTargets)
	assert.Equal(t, fixtures.OwnerJohnName, recorded[0].Actor.Name.Value)
}

func TestSettingTheSameTimezoneAgainRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	setTimezone(t, owner, fixtures.AcmePublicID, "Asia/Tokyo")
	setTimezone(t, owner, fixtures.AcmePublicID, "Asia/Tokyo")

	published := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	publishedActions := lo.Map(published, func(e *events.AuditEntry, _ int) string { return e.Action })
	assert.Equal(t, []string{events.ActionWorkspaceUpdate}, publishedActions)
}

func TestAMemberCannotSetTheTimezone(t *testing.T) {
	env := testhelper.Setup(t)

	_, member := trySetTimezone(t, env.SiteActor(t, fixtures.MemberMaryEmail), fixtures.AcmePublicID, "Asia/Tokyo")
	_, outsider := trySetTimezone(t, env.SiteActor(t, fixtures.OutsiderOscarEmail), fixtures.AcmePublicID, "Asia/Tokyo")

	testhelper.SiteRefusal(t, member, http.StatusForbidden)
	testhelper.SiteRefusal(t, outsider, http.StatusNotFound)
	queued := env.QueuedEvents(t, events.NameAuditEntry)
	assert.Empty(t, queued)
}

func TestAnAdminSetsTheTimezone(t *testing.T) {
	env := testhelper.Setup(t)

	updated := setTimezone(t, env.SiteActor(t, fixtures.AdminAliceEmail), fixtures.AcmePublicID, "Asia/Tokyo")

	assert.Equal(t, siteapi.TimeZoneName("Asia/Tokyo"), updated.Timezone)
}

func TestAnUnknownTimezoneIsRefusedAndTheZoneStays(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := trySetTimezone(t, owner, fixtures.AcmePublicID, "Mars/Olympus")
	refused := testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, refused.Errors.Value["timezone"][0], "unknown time zone")

	list, err := owner.SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	assert.Equal(t, siteapi.TimeZoneName("UTC"), list[0].Timezone)
	queued := env.QueuedEvents(t, events.NameAuditEntry)
	assert.Empty(t, queued)
}
