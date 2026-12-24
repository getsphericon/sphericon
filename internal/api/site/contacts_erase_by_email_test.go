package site_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func eraseByEmail(t *testing.T, c *siteapi.Client, workspaceID siteapi.EntityID, email string) error {
	t.Helper()
	// test writes: the erasure by email is the operation under test: every caller asserts what it erases, its refusal or its audit entry
	return c.SitePrivacyErasuresCreate(t.Context(), &siteapi.SitePrivacyErasureInput{Address: email}, siteapi.SitePrivacyErasuresCreateParams{WorkspaceID: workspaceID})
}

// Erase by address removes the Contact; a padded, mixed-case address finds it; a second
// lookup shows only the opt-outs Erasure keeps.
func TestSiteContactsEraseByEmailErasesTheContact(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	err := eraseByEmail(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), " Export.Subject@Example.com ")
	require.NoError(t, err)

	still, err := env.Unscoped.Contact.Query().Where(contact.Email(fixtures.ContactExportSubjectEmail)).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, still)

	got := lookup(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), fixtures.ContactExportSubjectEmail)
	assert.Equal(t, siteapi.SiteContactHoldings{
		AddressKind:  siteapi.SiteHoldingsAddressKindEmailAddress,
		Unsubscribes: 1, Suppressions: 1,
		StandingOptOuts: []siteapi.SiteHeldOptOut{{
			Channel:        siteapi.ChannelStateChannelEmail,
			SendingSource:  siteapi.SendingSource{Kind: siteapi.SendingSourceKindBroadcasts},
			AutomationName: siteapi.NilString{Null: true},
			TopicName:      siteapi.NilString{Null: true},
			Via:            siteapi.NilOptOutVia{Null: true},
			OptedOutAt:     siteapi.Timestamp(time.Date(2026, time.February, 4, 0, 0, 0, 0, time.UTC)),
		}},
		ActiveSuppressions: []siteapi.SiteHeldSuppression{{
			Channel:      siteapi.SuppressionChannelEmail,
			Reason:       siteapi.SuppressionReasonManual,
			SuppressedAt: siteapi.Timestamp(time.Date(2026, time.February, 5, 0, 0, 0, 0, time.UTC)),
		}},
		TrackingRefusals: []siteapi.SiteHeldTrackingRefusal{},
	}, *got)
}

// An address nothing holds succeeds, and so does one of another Workspace, which keeps its Contact.
func TestSiteContactsEraseByEmailOfAnAddressNothingHoldsSucceeds(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	nobody := eraseByEmail(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "nobody@nowhere.test")
	foreign := eraseByEmail(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), fixtures.ContactGlobexEmail)

	require.NoError(t, nobody)
	require.NoError(t, foreign)
	assert.True(t, env.Unscoped.Contact.Query().Where(contact.ID(fixtures.ContactGlobexID)).ExistX(t.Context()))
}

// An invalid address is rejected before anything is erased.
func TestSiteContactsEraseByEmailRejectsAnInvalidAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	err := eraseByEmail(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "not an address")
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// A plain member is refused and nothing is touched.
func TestSiteContactsEraseByEmailIsRefusedForMembers(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)

	refused := eraseByEmail(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), fixtures.ContactExportSubjectEmail)
	testhelper.SiteRefusal(t, refused, http.StatusForbidden)

	still, err := env.Unscoped.Contact.Query().Where(contact.Email(fixtures.ContactExportSubjectEmail)).Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, still)
}

// The contact.erased signal names the User who erased.
func TestSiteContactsEraseByEmailRecordsTheUserRequester(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	err := eraseByEmail(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), fixtures.ContactExportSubjectEmail)
	require.NoError(t, err)

	msgs := env.QueuedMessages(t, systemevent.ContactErased)
	requesters := erasedRequesters(msgs)
	assert.Equal(t, []string{fmt.Sprintf("user %d", fixtures.OwnerJohnID)}, requesters)
}

// Erase by address leaves an Audit entry for the removed Contact that carries no address
// and no name (ADR 0021: the erasure must not re-store the PII); it keeps the actor.
func TestSiteContactsEraseByEmailAuditEntryHoldsNoAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	err := eraseByEmail(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), fixtures.ContactExportSubjectEmail)
	require.NoError(t, err)

	got := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "contact.delete")

	targets := auditTargetIDs(got)
	require.Equal(t, []string{testhelper.ID(fixtures.ContactExportSubjectID)}, targets)
	assert.Equal(t, siteapi.AuditActorKindUser, got[0].Actor.Kind)
	assert.NotContains(t, fmt.Sprintf("%+v", got[0]), fixtures.ContactExportSubjectEmail)
	assert.Empty(t, got[0].Target.Name.Value, "no name of the erased Contact")
}
