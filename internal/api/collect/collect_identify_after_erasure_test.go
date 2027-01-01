package collect_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// The ids of the Contacts ErasedReturn's Erasures removed: the fixtures hold no row of either.
const (
	erasedSuppressedContactID = 1080021
	erasedOptedOutContactID   = 1080022
)

// identifyAfterErasure answers the Identify of a returning Visitor with the address of the Contact
// erasedContactID, which an Erasure removed: the fresh Contact that comes of it.
func identifyAfterErasure(t *testing.T, env *testhelper.TestEnv, erasedContactID int64, email string) *ent.Contact {
	t.Helper()
	ctx := t.Context()

	// test writes: the Identify is the operation under test: it creates the Contact for the returning address
	err := env.CollectWithKey(t, fixtures.ErasedReturnCollectKey).CollectIdentifyCreate(ctx, &collectapi.CollectIdentifyInput{
		VisitorID: "returning-visitor",
		Email:     collectapi.NewOptNilEmailAddress(collectapi.EmailAddress(email)),
	})
	require.NoError(t, err)

	fresh, err := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.ErasedReturnID), contact.Email(emailaddress.Address(email))).Only(ctx)
	require.NoError(t, err, "Identify created a new Contact for the returning address")
	assert.NotEqual(t, erasedContactID, fresh.ID, "it is not the erased row")
	return fresh
}

// Erasure keeps no tombstone (ADR 0021): a person who reappears through Identify is a fresh Contact,
// and the Suppression that survived the Erasure still refuses mail to their address, even a
// transactional one. Fixture: ErasedReturn's Erasure and the Suppression it kept.
func TestCollectIdentifyAfterErasureCreatesAFreshContactStillRefusedByTheSurvivingSuppression(t *testing.T) {
	env := testhelper.Setup(t)
	identifyAfterErasure(t, env, erasedSuppressedContactID, fixtures.SuppressionErasedReturnDestination)

	transactional, err := eligibility.New().Check(t.Context(), scoped.New(env.DB, fixtures.ErasedReturnID),
		eligibility.CheckInput{Channel: "email", Destination: fixtures.SuppressionErasedReturnDestination, Mode: eligibility.Transactional()})
	require.NoError(t, err)
	assert.False(t, transactional.Eligible, "the surviving Suppression refuses even a transactional send")
	assert.Equal(t, skipreason.Suppressed, transactional.Reason)
}

// The Unsubscribe that survived an Erasure refuses the Broadcasts to the address of the fresh Contact
// that Identify creates, with no Suppression beside it. Fixture: ErasedReturn's Erasure and the
// Unsubscribe it kept.
func TestCollectIdentifyAfterErasureCreatesAFreshContactStillRefusedByTheSurvivingUnsubscribe(t *testing.T) {
	env := testhelper.Setup(t)
	identifyAfterErasure(t, env, erasedOptedOutContactID, fixtures.UnsubscribeErasedReturnOptedOutDestination)

	broadcasts, err := eligibility.New().Check(t.Context(), scoped.New(env.DB, fixtures.ErasedReturnID),
		eligibility.CheckInput{Channel: "email", Destination: fixtures.UnsubscribeErasedReturnOptedOutDestination, Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	require.NoError(t, err)
	assert.False(t, broadcasts.Eligible, "the surviving Unsubscribe refuses the new Contact")
	assert.Equal(t, skipreason.UnsubscribedSource, broadcasts.Reason)
}
