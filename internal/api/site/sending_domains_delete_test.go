package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// deleteSendingDomainOf deletes the Sending domain id of the Workspace as c.
func deleteSendingDomainOf(t *testing.T, c *siteapi.Client, ws siteapi.EntityID, id int64) error {
	t.Helper()
	// test writes: the Sending domain delete is the operation under test: every caller asserts its refusal while a From address uses it or the delete when only history does
	return c.SiteSendingDomainsDelete(t.Context(), siteapi.SiteSendingDomainsDeleteParams{WorkspaceID: ws, SendingDomainID: idStr(id)})
}

func TestSiteSendingDomainsDelete(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSendingDomainsDeleteParams{WorkspaceID: eid(fixtures.AcmeID), SendingDomainID: eid(fixtures.SendingDomainUnverifiedID)}

	err := john.SiteSendingDomainsDelete(t.Context(), params)

	require.NoError(t, err)
	stored, err := env.Unscoped.SendingDomain.Get(t.Context(), fixtures.SendingDomainUnverifiedID)
	require.NoError(t, err)
	assert.NotNil(t, stored.DiscardedAt)
}

// Deleting a deleted Sending domain again changes nothing.
func TestSiteSendingDomainsDeleteOfADeletedOneKeepsItsDate(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSendingDomainsDeleteParams{WorkspaceID: eid(fixtures.AcmeID), SendingDomainID: eid(fixtures.SendingDomainArchivedID)}

	err := john.SiteSendingDomainsDelete(t.Context(), params)

	require.NoError(t, err)
	stored, err := env.Unscoped.SendingDomain.Get(t.Context(), fixtures.SendingDomainArchivedID)
	require.NoError(t, err)
	require.NotNil(t, stored.DiscardedAt)
	assert.WithinDuration(t, env.FixturesNow().AddDate(0, 0, -3), *stored.DiscardedAt, time.Minute)
}

// A deleted Sending domain can still be read by id, marked deleted.
func TestSiteSendingDomainsReadADeletedOne(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSendingDomainsGetParams{WorkspaceID: eid(fixtures.AcmeID), SendingDomainID: eid(fixtures.SendingDomainArchivedID)}

	domain, err := john.SiteSendingDomainsGet(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, domain.DiscardedAt.Null)
}

// A domain the Workspace deleted can be added again: a deleted row does not hold its name.
func TestSiteSendingDomainsDeletedNameIsReusable(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSendingDomainsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewSendingDomainForm(gofakeit.New(1))
	form.Domain = fixtures.SendingDomainArchivedDomain

	domain, err := john.SiteSendingDomainsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, fixtures.SendingDomainArchivedDomain, domain.Domain)
	assert.NotEqual(t, eid(fixtures.SendingDomainArchivedID), domain.ID)
	stored, err := env.Unscoped.SendingDomain.Get(t.Context(), testhelper.Key(domain.ID))
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.AcmeID), stored.WorkspaceID)
	assert.Nil(t, stored.DiscardedAt)
}

// A deleted Sending domain is never verified again (ADR 0100): Verify answers 404 and runs no check.
func TestSiteSendingDomainsDeletedOneIsNotVerified(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSendingDomainsVerifyParams{WorkspaceID: eid(fixtures.AcmeID), SendingDomainID: eid(fixtures.SendingDomainArchivedID)}

	_, err := john.SiteSendingDomainsVerify(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	stored, err := env.Unscoped.SendingDomain.Get(t.Context(), fixtures.SendingDomainArchivedID)
	require.NoError(t, err)
	assert.Nil(t, stored.LastCheckedAt)
}

// Deleting a domain that live work sends from is refused with 409 naming that work, and the
// domain stays kept.
func TestSiteSendingDomainsDeleteRefusedWhileLiveWorkSendsFromIt(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSendingDomainsDeleteParams{WorkspaceID: eid(fixtures.AcmeID), SendingDomainID: eid(fixtures.SendingDomainLaunchID)}

	err := john.SiteSendingDomainsDelete(t.Context(), params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, map[siteapi.SiteErrorUsedByKind][]string{siteapi.SiteErrorUsedByKindBroadcast: {fixtures.BroadcastScheduledFromLaunchDomainName}}, usedBy(refused))
	stored, err := env.Unscoped.SendingDomain.Get(t.Context(), fixtures.SendingDomainLaunchID)
	require.NoError(t, err)
	assert.Nil(t, stored.DiscardedAt)
}
