package collect_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/emailaddress"
	"github.com/getsphericon/sphericon/internal/kernel/sendingsource"
	"github.com/getsphericon/sphericon/internal/kernel/skipreason"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// identifyAfterErasure erases the Initech Contact through the external API and answers the Identify
// of a returning Visitor with its address: the fresh Contact that comes of it.
func identifyAfterErasure(t *testing.T, env *testhelper.TestEnv, erased int64, email string) *ent.Contact {
	t.Helper()
	ctx := t.Context()
	// test writes: the Erasure is the operation under test: the Contact is what the Identify must not find
	err := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.InitechID, apitokens.ScopeContactsErase)).
		ContactsDelete(ctx, externalapi.ContactsDeleteParams{ID: testhelper.EID[externalapi.EntityId](erased)})
	require.NoError(t, err)

	// test writes: the Identify is the operation under test: it creates the Contact for the returning address
	_, err = env.CollectWithKey(t, fixtures.InitechCollectKey).CollectIdentifyCreate(ctx, &collectapi.CollectIdentifyInput{
		VisitorId: "returning-visitor",
		Email:     collectapi.NewOptNilEmailAddress(collectapi.EmailAddress(email)),
	})
	require.NoError(t, err)

	fresh, err := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.InitechID), contact.Email(emailaddress.Address(email))).Only(ctx)
	require.NoError(t, err, "Identify created a new Contact for the returning address")
	assert.NotEqual(t, erased, fresh.ID, "it is not the erased row")
	return fresh
}

// Erasure keeps no tombstone (ADR 0021): a person who reappears through Identify is a fresh Contact,
// and the Suppression that survived the Erasure still refuses mail to their address, even a
// transactional one.
func TestCollectIdentifyAfterErasureCreatesAFreshContactStillRefusedByTheSurvivingSuppression(t *testing.T) {
	env := testhelper.Setup(t)
	identifyAfterErasure(t, env, fixtures.ContactErasableID, fixtures.ContactErasableEmail)

	transactional, err := eligibility.New().Check(t.Context(), env.DB.Scoped(fixtures.InitechID),
		eligibility.CheckInput{Channel: "email", Destination: fixtures.ContactErasableEmail, Mode: eligibility.Transactional()})
	require.NoError(t, err)
	assert.False(t, transactional.Eligible, "the surviving Suppression refuses even a transactional send")
	assert.Equal(t, skipreason.Suppressed, transactional.Reason)
}

// The Unsubscribe that survived an Erasure refuses the Broadcasts to the address of the fresh Contact
// that Identify creates, with no Suppression beside it.
func TestCollectIdentifyAfterErasureCreatesAFreshContactStillRefusedByTheSurvivingUnsubscribe(t *testing.T) {
	env := testhelper.Setup(t)
	identifyAfterErasure(t, env, fixtures.ContactErasableOptedOutID, fixtures.ContactErasableOptedOutEmail)

	broadcasts, err := eligibility.New().Check(t.Context(), env.DB.Scoped(fixtures.InitechID),
		eligibility.CheckInput{Channel: "email", Destination: fixtures.ContactErasableOptedOutEmail, Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	require.NoError(t, err)
	assert.False(t, broadcasts.Eligible, "the surviving Unsubscribe refuses the new Contact")
	assert.Equal(t, skipreason.UnsubscribedSource, broadcasts.Reason)
}
