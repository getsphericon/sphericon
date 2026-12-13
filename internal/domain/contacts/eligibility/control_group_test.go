package eligibility_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/sendingsource"
	"github.com/getsphericon/sphericon/internal/kernel/skipreason"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Control group (ADR 0163): a share of a Workspace's Contacts, drawn by a hash of the period's
// salt and the Contact's id, that no marketing message reaches. testhelper.HoldoutSalt draws Alice,
// Tessa and Liam into Acme's group and leaves Carol out.

// checkContact runs the point check for a Contact's own address in Acme.
func checkContact(t *testing.T, env *testhelper.TestEnv, contactID int64, mode eligibility.Mode) eligibility.Decision {
	t.Helper()
	c := env.Unscoped.Contact.GetX(t.Context(), contactID)
	d, err := eligibility.New().Check(t.Context(), env.DB.Scoped(fixtures.AcmeID), eligibility.CheckInput{
		Channel: channels.Email, Destination: lo.FromPtr(c.Email), ContactID: contactID, Mode: mode,
	})
	require.NoError(t, err)
	return d
}

func TestAMarketingMessageToAContactInTheControlGroupIsSkipped(t *testing.T) {
	env := testhelper.Setup(t)
	env.OpenControlGroup(t.Context(), fixtures.AcmeID, testhelper.HoldoutSalt, testhelper.HoldoutShare)

	member := checkContact(t, env, fixtures.ContactAliceID, eligibility.Marketing(sendingsource.Broadcasts()))
	automation := checkContact(t, env, fixtures.ContactAliceID, eligibility.Marketing(sendingsource.Automation(7)))
	outside := checkContact(t, env, fixtures.ContactCarolID, eligibility.Marketing(sendingsource.Broadcasts()))

	assert.Equal(t, eligibility.Decision{Reason: skipreason.ControlGroup}, member)
	assert.Equal(t, eligibility.Decision{Reason: skipreason.ControlGroup}, automation)
	assert.Equal(t, eligibility.Decision{Eligible: true}, outside)
}

// Transactional messages and those the person asked for still reach the group.
func TestTheControlGroupStillGetsWhatIsNotMarketing(t *testing.T) {
	env := testhelper.Setup(t)
	env.OpenControlGroup(t.Context(), fixtures.AcmeID, testhelper.HoldoutSalt, testhelper.HoldoutShare)

	for name, mode := range map[string]eligibility.Mode{
		"transactional":                     eligibility.Transactional(),
		"confirmation the Workspace asked":  eligibility.ConfirmationByWorkspace(),
		"confirmation the person asked for": eligibility.ConfirmationByPerson(),
	} {
		t.Run(name, func(t *testing.T) {
			d := checkContact(t, env, fixtures.ContactAliceID, mode)

			assert.Equal(t, eligibility.Decision{Eligible: true}, d)
		})
	}
}

// A destination checked with no Contact (a Transactional address of no one) meets no Control
// group, and a Workspace whose group is off holds no one back.
func TestTheControlGroupNeedsAContactAndAnOpenPeriod(t *testing.T) {
	env := testhelper.Setup(t)
	alice := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactAliceID)

	off := checkContact(t, env, fixtures.ContactAliceID, eligibility.Marketing(sendingsource.Broadcasts()))
	env.OpenControlGroup(t.Context(), fixtures.AcmeID, testhelper.HoldoutSalt, testhelper.HoldoutShare)
	noContact := decide(t, env, fixtures.AcmeID, *alice.Email, eligibility.Marketing(sendingsource.Broadcasts()))

	assert.True(t, off.Eligible)
	assert.True(t, noContact.Eligible)
}

// An audience leaves the group out on every Channel, as the check of each message does, and the
// audience of a Broadcast, which its count before it is armed reads (ADR 0149), with it.
func TestAnAudienceLeavesTheControlGroupOut(t *testing.T) {
	mode := eligibility.Marketing(sendingsource.Automation(7))
	for name, tc := range map[string]struct {
		dest   eligibility.Destination
		member int64
	}{
		"an address":     {eligibility.EmailDestination(), fixtures.ContactAliceID},
		"a phone":        {eligibility.PhoneDestination(), fixtures.ContactTexterConfirmedID},
		"a chat binding": {eligibility.BindingDestination(channels.Telegram, fixtures.IntegrationAcmeTelegramID), fixtures.ContactLiamID},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			s := env.DB.Scoped(fixtures.AcmeID)

			before := reaches(t, s, tc.dest, mode, tc.member)
			env.OpenControlGroup(t.Context(), fixtures.AcmeID, testhelper.HoldoutSalt, testhelper.HoldoutShare)
			after := reaches(t, s, tc.dest, mode, tc.member)

			assert.True(t, before, "reached while the group is off")
			assert.False(t, after, "left out once it is in the group")
		})
	}
}

func TestTheBroadcastAudienceLeavesTheControlGroupOut(t *testing.T) {
	env := testhelper.Setup(t)
	env.OpenControlGroup(t.Context(), fixtures.AcmeID, testhelper.HoldoutSalt, testhelper.HoldoutShare)
	s := env.DB.Scoped(fixtures.AcmeID)

	audience, err := eligibility.BroadcastAudience(channels.Email, 0)
	require.NoError(t, err)
	ids, err := s.Contact().Query().Where(audience).IDs(t.Context())
	require.NoError(t, err)

	assert.NotContains(t, ids, int64(fixtures.ContactAliceID))
	assert.Contains(t, ids, int64(fixtures.ContactCarolID), "a Contact outside the group stays in")
}

// reaches reports whether the audience at dest in mode keeps the Contact.
func reaches(t *testing.T, s *ent.Scoped, dest eligibility.Destination, mode eligibility.Mode, contactID int64) bool {
	t.Helper()
	ok, err := s.Contact().Query().Where(contact.ID(contactID), eligibility.Audience(dest, mode)).Exist(t.Context())
	require.NoError(t, err)
	return ok
}

// Whether a phone can be texted is the Destination's standing, not the Contact's: a Segment
// condition on it keeps a Contact of the group (Reachable leaves the group to the send).
func TestReachableKeepsTheControlGroup(t *testing.T) {
	env := testhelper.Setup(t)
	env.OpenControlGroup(t.Context(), fixtures.AcmeID, testhelper.HoldoutSalt, testhelper.HoldoutShare)

	textable, err := env.DB.Scoped(fixtures.AcmeID).Contact().Query().
		Where(contact.ID(fixtures.ContactTexterConfirmedID), eligibility.Reachable(eligibility.PhoneDestination(), eligibility.Marketing(sendingsource.Automation(7)))).
		Exist(t.Context())
	require.NoError(t, err)

	assert.True(t, textable)
}
