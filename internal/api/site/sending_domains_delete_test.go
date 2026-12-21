package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func listSendingDomains(t *testing.T, c *siteapi.Client) []int64 {
	t.Helper()
	list, err := c.SiteSendingDomainsList(t.Context(), siteapi.SiteSendingDomainsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
		PageSize:    siteapi.NewOptInt32(100),
	})
	require.NoError(t, err)
	return lo.Map(list.Items, func(d siteapi.SendingDomainResource, _ int) int64 { return testhelper.Key(d.ID) })
}

func deleteSendingDomain(t *testing.T, c *siteapi.Client, id int64) error {
	t.Helper()
	return deleteSendingDomainOf(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), id)
}

// deleteSendingDomainOf deletes the Sending domain id of the Workspace as c.
func deleteSendingDomainOf(t *testing.T, c *siteapi.Client, ws siteapi.EntityID, id int64) error {
	t.Helper()
	// test writes: the Sending domain delete is the operation under test: every caller asserts its refusal while a From address uses it or the delete when only history does
	return c.SiteSendingDomainsDelete(t.Context(), siteapi.SiteSendingDomainsDeleteParams{WorkspaceID: ws, SendingDomainID: idStr(id)})
}

// A deleted Sending domain leaves the list for good and can still be read by id, marked deleted.
// Deleting it again changes nothing.
func TestSiteSendingDomainsDelete(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	id := int64(fixtures.SendingDomainUnverifiedID)

	listed := listSendingDomains(t, c)
	assert.NotContains(t, listed, int64(fixtures.SendingDomainArchivedID), "a deleted fixture row is hidden")

	deleteErr := deleteSendingDomain(t, c, id)
	require.NoError(t, deleteErr)

	afterDelete := listSendingDomains(t, c)
	assert.NotContains(t, afterDelete, id)
	opened, err := c.SiteSendingDomainsGet(ctx, siteapi.SiteSendingDomainsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), SendingDomainID: idStr(id)})
	require.NoError(t, err)
	assert.False(t, opened.DiscardedAt.IsNull())

	againErr := deleteSendingDomain(t, c, id)
	assert.NoError(t, againErr, "deleting it again changes nothing")
}

// A domain the Workspace deleted can be added again: a deleted row does not hold its name.
func TestSiteSendingDomainsDeletedNameIsReusable(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	deleteErr := deleteSendingDomain(t, c, fixtures.SendingDomainUnverifiedID)
	require.NoError(t, deleteErr)

	_, err := c.SiteSendingDomainsCreate(ctx, &siteapi.CreateSendingDomainInput{Domain: fixtures.SendingDomainUnverifiedDomain},
		siteapi.SiteSendingDomainsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err, "a deleted name is free again")
}

// A deleted Sending domain is never verified again (ADR 0100): Verify answers 404 and runs no check.
func TestSiteSendingDomainsDeletedOneIsNotVerified(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	id := idStr(fixtures.SendingDomainArchivedID)

	_, err := c.SiteSendingDomainsVerify(ctx, siteapi.SiteSendingDomainsVerifyParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), SendingDomainID: id})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	row, err := c.SiteSendingDomainsGet(ctx, siteapi.SiteSendingDomainsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), SendingDomainID: id})
	require.NoError(t, err)
	assert.True(t, row.LastCheckedAt.Null, "no check ran")
}

// Deleting a domain that live work sends from is refused with 409 naming that work, and the
// domain stays kept.
func TestSiteSendingDomainsDeleteRefusedWhileLiveWorkSendsFromIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	refused := testhelper.SiteRefusal(t, deleteSendingDomain(t, c, fixtures.SendingDomainLaunchID), http.StatusConflict)
	assert.Equal(t, map[siteapi.SiteErrorUsedByKind][]string{siteapi.SiteErrorUsedByKindBroadcast: {fixtures.BroadcastScheduledFromLaunchDomainName}}, usedBy(refused))
	listed := listSendingDomains(t, c)
	assert.Contains(t, listed, int64(fixtures.SendingDomainLaunchID))
}
