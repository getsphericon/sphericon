package eligibility_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// The Control group (ADR 0163): a share of a Workspace's Contacts, drawn by a hash of the period's
// salt and the Contact's id, that no marketing message reaches. Controlled's open period draws its
// Member into the group and leaves its Outsider out (fixtures/control_group_periods.yml).

// checkContact runs the point check for a Contact's own address in a Workspace.
func checkContact(t *testing.T, env *testhelper.TestEnv, ws, contactID int64, mode eligibility.Mode) eligibility.Decision {
	t.Helper()
	c := env.Unscoped.Contact.GetX(t.Context(), contactID)
	d, err := eligibility.New().Check(t.Context(), scoped.New(env.DB, ws), eligibility.CheckInput{
		Channel: channels.Email, Destination: lo.FromPtr(c.Email).String(), ContactID: contactID, Mode: mode,
	})
	require.NoError(t, err)
	return d
}

func TestAMarketingMessageToAContactInTheControlGroupIsSkipped(t *testing.T) {
	env := testhelper.Setup(t)

	member := checkContact(t, env, fixtures.ControlledID, fixtures.ContactControlledMemberID, eligibility.Marketing(sendingsource.Broadcasts()))
	automation := checkContact(t, env, fixtures.ControlledID, fixtures.ContactControlledMemberID, eligibility.Marketing(sendingsource.Automation(7)))
	outside := checkContact(t, env, fixtures.ControlledID, fixtures.ContactControlledOutsiderID, eligibility.Marketing(sendingsource.Broadcasts()))

	assert.Equal(t, eligibility.Decision{Reason: skipreason.ControlGroup}, member)
	assert.Equal(t, eligibility.Decision{Reason: skipreason.ControlGroup}, automation)
	assert.Equal(t, eligibility.Decision{Eligible: true}, outside)
}

// Transactional messages and those the person asked for still reach the group.
func TestTheControlGroupStillGetsWhatIsNotMarketing(t *testing.T) {
	env := testhelper.Setup(t)

	for name, mode := range map[string]eligibility.Mode{
		"transactional":                     eligibility.Transactional(),
		"confirmation the Workspace asked":  eligibility.ConfirmationByWorkspace(),
		"confirmation the person asked for": eligibility.ConfirmationByPerson(),
	} {
		t.Run(name, func(t *testing.T) {
			d := checkContact(t, env, fixtures.ControlledID, fixtures.ContactControlledMemberID, mode)

			assert.Equal(t, eligibility.Decision{Eligible: true}, d)
		})
	}
}

// A destination checked with no Contact (a Transactional address of no one) meets no Control
// group, and a Workspace whose group is off holds no one back.
func TestTheControlGroupNeedsAContactAndAnOpenPeriod(t *testing.T) {
	env := testhelper.Setup(t)

	off := checkContact(t, env, fixtures.AcmeID, fixtures.ContactAliceID, eligibility.Marketing(sendingsource.Broadcasts()))
	noContact := decide(t, env, fixtures.ControlledID, fixtures.ContactControlledMemberEmail, eligibility.Marketing(sendingsource.Broadcasts()))

	assert.True(t, off.Eligible, "Acme's group is off")
	assert.True(t, noContact.Eligible, "the group's Member, checked by address alone")
}

// An audience leaves the group out on every Channel, as the check of each message does, and the
// audience of a Broadcast, which its count before it is armed reads (ADR 0149), with it.
func TestAnAudienceLeavesTheControlGroupOut(t *testing.T) {
	mode := eligibility.Marketing(sendingsource.Automation(7))
	for name, dest := range map[string]eligibility.Destination{
		"an address":     eligibility.EmailDestination(),
		"a phone":        eligibility.PhoneDestination(),
		"a chat binding": eligibility.BindingDestination(channels.Telegram, fixtures.IntegrationControlledTelegramID),
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			s := scoped.New(env.DB, fixtures.ControlledID)

			outsider := reaches(t, s, dest, mode, fixtures.ContactControlledOutsiderID)
			member := reaches(t, s, dest, mode, fixtures.ContactControlledMemberID)

			assert.True(t, outsider, "reached outside the group")
			assert.False(t, member, "left out in the group")
		})
	}
}

func TestTheBroadcastAudienceLeavesTheControlGroupOut(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.ControlledID)

	audience, err := eligibility.BroadcastAudience(channels.Email, 0, 0, false)
	require.NoError(t, err)
	ids, err := s.Contact().Query().Where(audience).IDs(t.Context())
	require.NoError(t, err)

	assert.NotContains(t, ids, int64(fixtures.ContactControlledMemberID))
	assert.Contains(t, ids, int64(fixtures.ContactControlledOutsiderID), "a Contact outside the group stays in")
}

// reaches reports whether the audience at dest in mode keeps the Contact.
func reaches(t *testing.T, s *scoped.Scoped, dest eligibility.Destination, mode eligibility.Mode, contactID int64) bool {
	t.Helper()
	ok, err := s.Contact().Query().Where(contact.ID(contactID), eligibility.Audience(dest, mode)).Exist(t.Context())
	require.NoError(t, err)
	return ok
}

// Whether a phone can be texted is the Destination's standing, not the Contact's: a Segment
// condition on it keeps a Contact of the group (Reachable leaves the group to the send).
func TestReachableKeepsTheControlGroup(t *testing.T) {
	env := testhelper.Setup(t)

	textable, err := scoped.New(env.DB, fixtures.ControlledID).Contact().Query().
		Where(contact.ID(fixtures.ContactControlledMemberID), eligibility.Reachable(eligibility.PhoneDestination(), eligibility.Marketing(sendingsource.Automation(7)))).
		Exist(t.Context())
	require.NoError(t, err)

	assert.True(t, textable)
}
