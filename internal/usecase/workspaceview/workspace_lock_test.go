package workspaceview_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/onsiteforms"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/postaladdress"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// Clearing the postal address and scheduling an email Broadcast both take the Workspace's lock
// (ADR 0099, ADR 0156), so the second waits for the first and reads what it committed: an email is
// never armed under an address cleared meanwhile.
func TestAClearingOfThePostalAddressQueuedFirstRefusesTheSchedule(t *testing.T) {
	r := newPostalAddressRace(t)

	errs := r.env.QueueBehindWorkspaceLock(t, r.scope, r.clear, r.schedule)

	require.NoError(t, errs["clear"])
	require.ErrorIs(t, errs["schedule"], outboundmessages.ErrPostalAddressRequired)
	status := r.env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastPostmasterID).SendState
	assert.Equal(t, sendstate.Draft, status)
}

func TestAScheduleQueuedFirstRefusesTheClearingOfThePostalAddress(t *testing.T) {
	r := newPostalAddressRace(t)

	errs := r.env.QueueBehindWorkspaceLock(t, r.scope, r.schedule, r.clear)

	require.NoError(t, errs["schedule"])
	var used *liveuse.Error
	require.ErrorAs(t, errs["clear"], &used)
	assert.Equal(t, []liveuse.User{{Kind: liveuse.Broadcast, ID: fixtures.BroadcastPostmasterID, Name: fixtures.BroadcastPostmasterName}}, used.Users)
	address := r.env.DB.Workspace.GetX(t.Context(), fixtures.PostmasterID).PostalCountry
	assert.NotEmpty(t, address)
}

// postalAddressRace is Postmaster's email draft sending through its SMTP Integration from its
// verified Sending domain (a send from another is refused, ADR 0233), with a writer that clears the
// Workspace's postal address as its Owner does and one that schedules the draft, on a database of
// its own. Postmaster has nothing else armed.
type postalAddressRace struct {
	env             *testhelper.TestEnv
	scope           *ent.Scoped
	clear, schedule testhelper.Writer
}

func newPostalAddressRace(t *testing.T) postalAddressRace {
	t.Helper()
	ctx := t.Context()
	env := testhelper.Setup(t, testhelper.Committed())
	member, err := testhelper.Module[*memberships.Module](env).Scope(ctx, env.User(t, fixtures.PostmasterOwnerID), fixtures.PostmasterID)
	require.NoError(t, err)
	s, m := member.Scope, member.Membership
	sends := testhelper.Module[*broadcasts.Module](env)
	view := testhelper.Module[*workspaceview.UseCase](env)
	return postalAddressRace{
		env:   env,
		scope: s,
		clear: testhelper.Writer{Name: "clear", Run: func() error {
			ws := env.DB.Workspace.GetX(ctx, fixtures.PostmasterID)
			// test writes: the postal address clear is the write under test: the callers assert it waits for the Workspace's lock
			_, err := view.Update(ctx, s, memberships.Caller{Membership: m}, workspaceview.UpdateInput{Revision: new(ws.Revision), Name: ws.Name, PostalAddress: patch.Clear[postaladdress.Address]()})
			return err
		}},
		schedule: testhelper.Writer{Name: "schedule", Run: func() error {
			// test writes: the Broadcast schedule is the write under test: it must wait for the Workspace lock
			_, err := sends.Schedule(ctx, s, fixtures.BroadcastPostmasterID, broadcasts.ScheduleInput{Revision: testhelper.BroadcastRevisionIn(ctx, t, s, fixtures.BroadcastPostmasterID), Schedule: broadcasts.Moment{At: time.Now().Add(time.Hour)}})
			return err
		}},
	}
}

// The Publish of a form that asks for an email and the switch of the verified address rule take the
// Workspace's lock (ADR 0099), so with no confirmation email set up whichever comes second reads what
// the first one wrote and is refused: the rule is never on over such a live form (ADR 0428).
func TestAFormPublishAndTheVerifiedAddressRuleNeverPassTogether(t *testing.T) {
	for _, tc := range []struct {
		first, second string
		refusal       error
		live, on      bool
	}{
		{first: "publish", second: "rule", refusal: onsiteforms.ErrLiveFormAsksForEmail, live: true},
		{first: "rule", second: "publish", refusal: onsiteforms.ErrConfirmationEmailRequired, on: true},
	} {
		t.Run(tc.first+" first", func(t *testing.T) {
			ctx := t.Context()
			env := testhelper.Setup(t, testhelper.Committed())
			member, err := testhelper.Module[*memberships.Module](env).Scope(ctx, env.User(t, fixtures.OwnerJohnID), fixtures.AcmeID)
			require.NoError(t, err)
			s := member.Scope
			forms := testhelper.Module[*onsiteforms.Module](env)
			views := testhelper.Module[*workspaceview.UseCase](env)
			writers := map[string]testhelper.Writer{
				"publish": {Name: "publish", Run: func() error {
					// test writes: the Publish is one of the two writes that race
					_, err := forms.Publish(ctx, s, fixtures.OnsiteFormAcmeGraceID, 1)
					return err
				}},
				"rule": {Name: "rule", Run: func() error {
					// test writes: the switch is the other write of the race
					_, err := views.SetVerifiedAddressRule(ctx, s, memberships.Caller{Membership: member.Membership},
						workspaceview.SetVerifiedAddressRuleInput{RequireVerifiedAddress: true})
					return err
				}},
			}

			errs := env.QueueBehindWorkspaceLock(t, s, writers[tc.first], writers[tc.second])

			require.NoError(t, errs[tc.first])
			require.ErrorIs(t, errs[tc.second], tc.refusal)
			form, err := s.OnsiteForm().Get(ctx, fixtures.OnsiteFormAcmeGraceID)
			require.NoError(t, err)
			ws := env.DB.Workspace.GetX(ctx, fixtures.AcmeID)
			assert.Equal(t, tc.live, form.ActivityState == definitionstate.ActivityStateActive)
			assert.Equal(t, tc.on, ws.RequireVerifiedAddress)
		})
	}
}
