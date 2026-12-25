package ee_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/eetest"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func setRetention(t *testing.T, c *siteapi.Client, workspaceID siteapi.EntityID, days siteapi.NilRetentionDays) error {
	t.Helper()
	// test writes: the retention update is the operation under test: every caller asserts what it sets, records or refuses
	_, err := c.SiteAuditSetRetention(t.Context(), &siteapi.SiteAuditRetentionInput{RetentionDays: days},
		siteapi.SiteAuditSetRetentionParams{WorkspaceID: workspaceID})
	return err
}

func retentionOf(t *testing.T, c *siteapi.Client, workspaceID siteapi.EntityID) (*siteapi.SiteAuditRetention, error) {
	t.Helper()
	return c.SiteAuditGetRetention(t.Context(), siteapi.SiteAuditGetRetentionParams{WorkspaceID: workspaceID})
}

func TestAuditRetentionIsSetReadAndRecorded(t *testing.T) {
	env := eetest.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	first, err := retentionOf(t, owner, testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	require.NoError(t, err)
	assert.True(t, first.RetentionDays.Null, "no window by default")

	err = setRetention(t, owner, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), siteapi.NewNilRetentionDays(90))
	require.NoError(t, err)
	got, err := retentionOf(t, owner, testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	require.NoError(t, err)
	assert.Equal(t, siteapi.RetentionDays(90), got.RetentionDays.Value)

	got2 := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	setActions := auditActions(got2)
	require.Equal(t, []string{events.ActionWorkspaceUpdate}, setActions)
	e := got2[0]
	diff, err := json.Marshal(e.Diff)
	require.NoError(t, err)
	assert.JSONEq(t, `{"retention_days":{"from":null,"to":90}}`, string(diff))

	// Setting the same value again records nothing; clearing records the change back.
	err = setRetention(t, owner, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), siteapi.NewNilRetentionDays(90))
	require.NoError(t, err)
	repeated := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	assert.Equal(t, got2, repeated)
	err = setRetention(t, owner, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), siteapi.NilRetentionDays{Null: true})
	require.NoError(t, err)
	afterClear := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	clearActions := auditActions(afterClear)
	require.Equal(t, []string{events.ActionWorkspaceUpdate, events.ActionWorkspaceUpdate}, clearActions)
	clearDiff, err := json.Marshal(afterClear[1].Diff)
	require.NoError(t, err)
	assert.JSONEq(t, `{"retention_days":{"from":90,"to":null}}`, string(clearDiff))
	cleared, err := retentionOf(t, owner, testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	require.NoError(t, err)
	assert.True(t, cleared.RetentionDays.Null)
}

func TestAuditRetentionIsOwnerAdminOnlyLicensed(t *testing.T) {
	env := eetest.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	err := setRetention(t, mary, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), siteapi.NewNilRetentionDays(30))
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	_, err = retentionOf(t, mary, testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	oscar := env.SiteActor(t, fixtures.OutsiderOscarEmail)
	err = setRetention(t, oscar, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), siteapi.NewNilRetentionDays(30))
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = retentionOf(t, oscar, testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	unlicensed := eetest.Setup(t, eetest.WithoutLicense()).SiteActor(t, fixtures.OwnerJohnEmail)
	err = setRetention(t, unlicensed, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), siteapi.NewNilRetentionDays(30))
	testhelper.SiteRefusal(t, err, http.StatusPaymentRequired)
	_, err = retentionOf(t, unlicensed, testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	testhelper.SiteRefusal(t, err, http.StatusPaymentRequired)
}

func TestSiteAuditRetentionSetTakesTheRetentionAsRead(t *testing.T) {
	env := eetest.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteAuditGetRetentionParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
	read, err := c.SiteAuditGetRetention(ctx, params)
	require.NoError(t, err)
	body := testhelper.Resend[siteapi.SiteAuditRetentionInput](t, read)
	body.RetentionDays = siteapi.NewNilRetentionDays(400)

	// test writes: the set is the operation under test.
	updated, err := c.SiteAuditSetRetention(ctx, &body, siteapi.SiteAuditSetRetentionParams(params))
	require.NoError(t, err)

	want := *read
	want.RetentionDays, want.Revision = siteapi.NewNilRetentionDays(400), updated.Revision
	assert.Equal(t, want, *updated)
}
