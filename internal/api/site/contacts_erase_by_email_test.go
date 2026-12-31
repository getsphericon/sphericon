package site_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func eraseByEmail(t *testing.T, c *siteapi.Client, workspaceID siteapi.EntityID, email string) error {
	t.Helper()
	// test writes: the erasure by email is the operation under test: every caller asserts what it erases, its refusal or its audit entry
	return c.SitePrivacyErasuresCreate(t.Context(), &siteapi.SitePrivacyErasureInput{Address: email}, siteapi.SitePrivacyErasuresCreateParams{WorkspaceID: workspaceID})
}

// Erase by address removes the Contact; a padded, mixed-case address finds it.
func TestSiteContactsEraseByEmailErasesTheContact(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SitePrivacyErasuresCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SitePrivacyErasureInput{Address: " Export.Subject@Example.com "}

	err := john.SitePrivacyErasuresCreate(t.Context(), form, params)

	require.NoError(t, err)
	held := env.Unscoped.Contact.Query().Where(contact.ID(fixtures.ContactExportSubjectID)).ExistX(t.Context())
	assert.False(t, held)
}

func TestSiteContactsEraseByEmailOfAnAddressNothingHoldsSucceeds(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SitePrivacyErasuresCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SitePrivacyErasureInput{Address: "nobody@nowhere.test"}

	err := john.SitePrivacyErasuresCreate(t.Context(), form, params)

	require.NoError(t, err)
}

// An address of another Workspace succeeds as one nothing holds, and that Workspace keeps its Contact.
func TestSiteContactsEraseByEmailKeepsAnotherWorkspacesContact(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SitePrivacyErasuresCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SitePrivacyErasureInput{Address: fixtures.ContactGlobexEmail}

	err := john.SitePrivacyErasuresCreate(t.Context(), form, params)

	require.NoError(t, err)
	held := env.Unscoped.Contact.Query().Where(contact.ID(fixtures.ContactGlobexID)).ExistX(t.Context())
	assert.True(t, held)
}

// A plain member is refused and nothing is touched.
func TestSiteContactsEraseByEmailIsRefusedForMembers(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SitePrivacyErasuresCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SitePrivacyErasureInput{Address: fixtures.ContactExportSubjectEmail}

	err := mary.SitePrivacyErasuresCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	held := env.Unscoped.Contact.Query().Where(contact.ID(fixtures.ContactExportSubjectID)).ExistX(t.Context())
	assert.True(t, held)
}

// The contact.erased signal names the User who erased.
func TestSiteContactsEraseByEmailRecordsTheUserRequester(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SitePrivacyErasuresCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SitePrivacyErasureInput{Address: fixtures.ContactExportSubjectEmail}

	err := john.SitePrivacyErasuresCreate(t.Context(), form, params)

	require.NoError(t, err)
	requesters := erasedRequesters(env.QueuedMessages(t, systemevent.ContactErased))
	assert.Equal(t, []string{fmt.Sprintf("user %d", fixtures.OwnerJohnID)}, requesters)
}

// Erase by address leaves an Audit entry for the removed Contact that carries no address
// and no name (ADR 0021: the erasure must not re-store the PII); it keeps the actor.
func TestSiteContactsEraseByEmailAuditEntryHoldsNoAddress(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SitePrivacyErasuresCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SitePrivacyErasureInput{Address: fixtures.ContactExportSubjectEmail}

	err := john.SitePrivacyErasuresCreate(t.Context(), form, params)

	require.NoError(t, err)
	entries := env.AuditEntries(t, fixtures.AcmeID, "contact.delete")
	require.Equal(t, []string{testhelper.ID(fixtures.ContactExportSubjectID)}, auditTargetIDs(entries))
	assert.Equal(t, events.ActorUser, entries[0].Actor.Kind)
	assert.NotContains(t, fmt.Sprintf("%+v", entries[0]), fixtures.ContactExportSubjectEmail)
	assert.Empty(t, entries[0].TargetName, "no name of the erased Contact")
}
