package site_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Erasure is irreversible, so a plain member is refused and nothing is touched.
func TestSiteContactsEraseIsRefusedForMembers(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteContactsDeleteParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactBobID)}

	err := mary.SiteContactsDelete(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	held := env.Unscoped.Contact.Query().Where(contact.ID(fixtures.ContactBobID)).ExistX(t.Context())
	assert.True(t, held)
}

// An owner's delete is full Erasure: the Contact is gone and its delivery rows are
// anonymized, not left behind.
func TestSiteContactsDeleteByOwnerErases(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactsDeleteParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactLiamID)}

	err := john.SiteContactsDelete(t.Context(), params)

	require.NoError(t, err)
	held := env.Unscoped.Contact.Query().Where(contact.ID(fixtures.ContactLiamID)).ExistX(t.Context())
	assert.False(t, held)
	message := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageWelcomeID)
	assert.Empty(t, message.Destination, "the delivery record no longer carries the address")
	assert.Nil(t, message.ContactID)
}

// erasedRequesters are the kind and id of the requester each queued contact.erased names.
func erasedRequesters(messages []testhelper.QueuedMessage) []string {
	return lo.Map(messages, func(m testhelper.QueuedMessage, _ int) string {
		return fmt.Sprintf("%v %v", m.Data["requesterKind"], m.Data["requesterId"])
	})
}

// The contact.erased signal names the User who erased.
func TestSiteContactsEraseRecordsTheUserRequester(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactsDeleteParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactLiamID)}

	err := john.SiteContactsDelete(t.Context(), params)

	require.NoError(t, err)
	requesters := erasedRequesters(env.QueuedMessages(t, systemevent.ContactErased))
	assert.Equal(t, []string{fmt.Sprintf("user %d", fixtures.OwnerJohnID)}, requesters)
}
