package eligibility_test

import (
	"fmt"
	"testing"

	"entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// addressCase is one Contact of Confirming (fixtures/contacts.yml): whether its address is a Verified
// address for a message that delivers and for a captured one, and why a Broadcast skips it, "" when it
// goes out, with the verified address rule on and off.
type addressCase struct {
	id                         int64
	email                      string
	verified, verifiedCaptured bool
	on, onCaptured, off        skipreason.Reason
}

// addressCases are every pair of what the rule reads: what verified the address, the consent a Data
// source's Contact needs, and a negative before both.
var addressCases = map[string]addressCase{
	"verified": {
		id: fixtures.ConfirmingVerifiedID, email: fixtures.ConfirmingVerifiedEmail, verified: true, verifiedCaptured: true,
	},
	"verified by a captured click": {
		id: fixtures.ConfirmingVerifiedCapturedID, email: fixtures.ConfirmingVerifiedCapturedEmail, verifiedCaptured: true,
		on: skipreason.AddressNotVerified,
	},
	"not verified": {
		id: fixtures.ConfirmingUnverifiedID, email: fixtures.ConfirmingUnverifiedEmail,
		on: skipreason.AddressNotVerified, onCaptured: skipreason.AddressNotVerified,
	},
	"consent required and missing, verified": {
		id: fixtures.ConfirmingServiceVerifiedID, email: fixtures.ConfirmingServiceVerifiedEmail, verified: true, verifiedCaptured: true,
		on: skipreason.NoConfirmation, onCaptured: skipreason.NoConfirmation, off: skipreason.NoConfirmation,
	},
	"consent required and given, not verified": {
		id: fixtures.ConfirmingServiceConfirmedID, email: fixtures.ConfirmingServiceConfirmedEmail,
		on: skipreason.AddressNotVerified, onCaptured: skipreason.AddressNotVerified,
	},
	"consent required and given, verified": {
		id: fixtures.ConfirmingServiceReadyID, email: fixtures.ConfirmingServiceReadyEmail, verified: true, verifiedCaptured: true,
	},
	"consent required and missing, not verified": {
		id: fixtures.ConfirmingServiceNewID, email: fixtures.ConfirmingServiceNewEmail,
		on: skipreason.NoConfirmation, onCaptured: skipreason.NoConfirmation, off: skipreason.NoConfirmation,
	},
	"left everything, not verified": {
		id: fixtures.ConfirmingLeftID, email: fixtures.ConfirmingLeftEmail,
		on: skipreason.UnsubscribedEverything, onCaptured: skipreason.UnsubscribedEverything, off: skipreason.UnsubscribedEverything,
	},
	"left broadcasts, not verified": {
		id: fixtures.ConfirmingLeftBroadcastsID, email: fixtures.ConfirmingLeftBroadcastsEmail,
		on: skipreason.UnsubscribedSource, onCaptured: skipreason.UnsubscribedSource, off: skipreason.UnsubscribedSource,
	},
	"suppressed, not verified": {
		id: fixtures.ConfirmingBouncedID, email: fixtures.ConfirmingBouncedEmail,
		on: skipreason.Suppressed, onCaptured: skipreason.Suppressed, off: skipreason.Suppressed,
	},
}

// assertBroadcast asserts that a Broadcast to the Contact of c, captured or not, is skipped for want,
// or goes out when want is "", in the point Check and in the audience alike.
func assertBroadcast(t *testing.T, env *testhelper.TestEnv, c addressCase, captured bool, want skipreason.Reason) {
	t.Helper()
	mode := eligibility.Marketing(sendingsource.Broadcasts()).Captured(captured)
	d := decide(t, env, fixtures.ConfirmingID, c.email, mode)
	kept := inAudience(t, env, fixtures.ConfirmingID, c.id, mode)
	at := fmt.Sprintf("captured: %t", captured)
	assert.Equal(t, eligibility.Decision{Eligible: want == "", Reason: want}, d, at)
	assert.Equal(t, want == "", kept, "the audience, %s", at)
}

// The verified address rule is the last layer on email (ADR 0428): the negatives win, then the consent
// that is required and missing. Off, no address is held back for being unverified. The fact the SQL of
// a Check and of an Audience read is the one contacts.VerificationOf reads of the Contact.
func TestTheVerifiedAddressRuleIsTheLastLayerOnEmail(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.ConfirmingID)
	for name, c := range addressCases {
		t.Run(name+", rule on", func(t *testing.T) {
			row, err := s.Contact().Get(t.Context(), c.id)
			require.NoError(t, err)
			fact := contacts.VerificationOf(row)
			assert.Equal(t, c.verified, fact.CountsFor(false))
			assert.Equal(t, c.verifiedCaptured, fact.CountsFor(true))
			assertBroadcast(t, env, c, false, c.on)
			assertBroadcast(t, env, c, true, c.onCaptured)
		})
	}

	// test writes: the rule turned off over the same Contacts is the other half of the table
	_, err := events.Unaudited(s).UpdateWorkspace().SetRequireVerifiedAddress(false).Save(t.Context())
	require.NoError(t, err)

	for name, c := range addressCases {
		t.Run(name+", rule off", func(t *testing.T) {
			assertBroadcast(t, env, c, false, c.off)
			assertBroadcast(t, env, c, true, c.off)
		})
	}
}

// besideUnverified are the Contacts of addressCases a Broadcast reaches or the verified address rule
// alone blocks, and those of them it blocks.
func besideUnverified(captured bool) (within, unverified []int64) {
	for _, c := range addressCases {
		reason := c.on
		if captured {
			reason = c.onCaptured
		}
		if reason == "" {
			within = append(within, c.id)
		}
		if reason == skipreason.AddressNotVerified {
			within, unverified = append(within, c.id), append(unverified, c.id)
		}
	}
	return within, unverified
}

// A Broadcast's audience read beside those the rule alone leaves out: within holds who it goes to
// and who only the rule blocks, and unverified is true of the latter; an earlier negative is in neither.
func TestTheBroadcastAudienceBesideUnverified(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.ConfirmingID)
	for _, captured := range []bool{false, true} {
		within, unverified := eligibility.BroadcastAudienceBesideUnverified(0, captured)
		wantWithin, wantUnverified := besideUnverified(captured)

		gotWithin, err := s.Contact().Query().Where(within).IDs(t.Context())
		require.NoError(t, err)
		gotUnverified, err := s.Contact().Query().Where(within, func(q *sql.Selector) { q.Where(unverified(q)) }).IDs(t.Context())
		require.NoError(t, err)

		assert.ElementsMatch(t, wantWithin, gotWithin, "within, captured: %t", captured)
		assert.ElementsMatch(t, wantUnverified, gotUnverified, "unverified, captured: %t", captured)
	}
}

// What is no marketing asks for no Verified address, with the rule on.
func TestMessagesThatAreNoMarketingNeedNoVerifiedAddress(t *testing.T) {
	env := testhelper.Setup(t)
	for name, mode := range map[string]eligibility.Mode{
		"transactional": eligibility.Transactional(), "confirmation the Workspace asked for": eligibility.ConfirmationByWorkspace(),
		"confirmation the person asked for": eligibility.ConfirmationByPerson(), "preference link": eligibility.Preference(),
	} {
		t.Run(name, func(t *testing.T) {
			d := decide(t, env, fixtures.ConfirmingID, fixtures.ConfirmingUnverifiedEmail, mode)
			kept := inAudience(t, env, fixtures.ConfirmingID, fixtures.ConfirmingUnverifiedID, mode)

			assert.Equal(t, eligibility.Decision{Eligible: true}, d)
			assert.True(t, kept)
		})
	}
}

// An address no Contact holds is no Verified address: the rule fails closed.
func TestAnAddressOfNoContactIsNotVerified(t *testing.T) {
	env := testhelper.Setup(t)

	d := decide(t, env, fixtures.ConfirmingID, "nobody@confirming.test", eligibility.Marketing(sendingsource.Broadcasts()))

	assert.Equal(t, eligibility.Decision{Reason: skipreason.AddressNotVerified}, d)
}
