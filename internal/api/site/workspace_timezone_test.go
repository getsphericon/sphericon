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
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

func setTimezone(t *testing.T, c *siteapi.Client, workspaceID siteapi.EntityID, name string) *siteapi.SiteWorkspaceResource {
	t.Helper()
	// test writes: the time zone update is the operation under test: every caller asserts the zone it sets
	res, err := testhelper.SetTimezone(t, c, workspaceID, name)
	require.NoError(t, err)
	return &res.Workspace
}

// trySetTimezone is setTimezone for a test that expects the refusal: its caller may not even read the
// Workspace, so the update names only the zone.
func trySetTimezone(t *testing.T, c *siteapi.Client, workspaceID siteapi.EntityID, name string) (*siteapi.SiteWorkspaceUpdateResult, error) {
	t.Helper()
	body := siteapi.SiteUpdateWorkspaceInput{Name: "Acme", Timezone: siteapi.NewOptTimeZoneName(siteapi.TimeZoneName(name))}
	// test writes: the refusal of the time zone update is the operation under test
	return c.SiteWorkspacesUpdate(t.Context(), &body, siteapi.SiteWorkspacesUpdateParams{WorkspaceID: workspaceID})
}

func TestAWorkspaceReportsInUTCUntilAnOwnerSetsAZone(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	list, err := owner.SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	ids := listedWorkspaceIDs(list)
	require.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}, ids)
	assert.Equal(t, siteapi.TimeZoneName("UTC"), list[0].Timezone)
}

func TestAnOwnerSetsTheTimezoneAndItIsRecordedInTheAuditLog(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	updated := setTimezone(t, owner, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "Europe/Berlin")
	assert.Equal(t, siteapi.TimeZoneName("Europe/Berlin"), updated.Timezone)

	list, err := owner.SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	assert.Equal(t, siteapi.TimeZoneName("Europe/Berlin"), list[0].Timezone)

	published := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	publishedActions := lo.Map(published, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	require.Equal(t, []auditaction.Action{auditaction.WorkspaceUpdate}, publishedActions)
	entry := published[0]
	assert.Equal(t, testhelper.ID(fixtures.AcmeID), entry.TargetID)
	diff, err := json.Marshal(entry.Diff)
	require.NoError(t, err)
	assert.JSONEq(t, `{"timezone":{"from":null,"to":"Europe/Berlin"}}`, string(diff))

	recorded := env.AuditEntries(t, fixtures.AcmeID, auditaction.WorkspaceUpdate)
	recordedTargets := auditTargetIDs(recorded)
	require.Equal(t, []string{testhelper.ID(fixtures.AcmeID)}, recordedTargets)
	assert.Equal(t, fixtures.OwnerJohnName, recorded[0].Actor.Name)
}

func TestSettingTheSameTimezoneAgainRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	setTimezone(t, owner, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "Asia/Tokyo")
	setTimezone(t, owner, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "Asia/Tokyo")

	published := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	publishedActions := lo.Map(published, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	assert.Equal(t, []auditaction.Action{auditaction.WorkspaceUpdate}, publishedActions)
}

func TestAMemberCannotSetTheTimezone(t *testing.T) {
	env := testhelper.Setup(t)

	_, member := trySetTimezone(t, env.SiteActor(t, fixtures.MemberMaryEmail), testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "Asia/Tokyo")
	_, outsider := trySetTimezone(t, env.SiteActor(t, fixtures.OutsiderOscarEmail), testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "Asia/Tokyo")

	testhelper.SiteRefusal(t, member, http.StatusForbidden)
	testhelper.SiteRefusal(t, outsider, http.StatusNotFound)
	queued := env.QueuedEvents(t, events.NameAuditEntry)
	assert.Empty(t, queued)
}

func TestAnAdminSetsTheTimezone(t *testing.T) {
	env := testhelper.Setup(t)

	updated := setTimezone(t, env.SiteActor(t, fixtures.AdminAliceEmail), testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "Asia/Tokyo")

	assert.Equal(t, siteapi.TimeZoneName("Asia/Tokyo"), updated.Timezone)
}

func TestAnUnknownTimezoneIsRefusedAndTheZoneStays(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := trySetTimezone(t, owner, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "Mars/Olympus")
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(refused.Fields)["timezone"], "unknown time zone")

	list, err := owner.SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	assert.Equal(t, siteapi.TimeZoneName("UTC"), list[0].Timezone)
	queued := env.QueuedEvents(t, events.NameAuditEntry)
	assert.Empty(t, queued)
}
