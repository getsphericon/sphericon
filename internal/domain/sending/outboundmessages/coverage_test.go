package outboundmessages_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

const staleClaimKey = "transactional:fixture-stale-claim"

// onOutboundMutation installs a hook on the client the module under test shares, whose
// transactions inherit it (a claim is written in one, under its Destination locks), letting a test
// observe or fail a specific write the module makes. A write
// the hook makes itself goes through the mutation's own client (m.Client()), the transaction's when
// there is one.
func onOutboundMutation(env *testhelper.TestEnv, fn func(ctx context.Context, m *ent.OutboundMessageMutation, next ent.Mutator) (ent.Value, error)) {
	hook := func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			om, ok := m.(*ent.OutboundMessageMutation)
			if !ok {
				return next.Mutate(ctx, m)
			}
			return fn(ctx, om, next)
		})
	}
	env.DB.Use(hook)
}

// cancelingSenders resolves the sender but cancels the context on the way, so the
// next database call of the attempt fails.
type cancelingSenders struct {
	cancel func()
	sender messaging.EmailSender
}

func (s cancelingSenders) EmailSender(context.Context, *ent.Scoped, *ent.Integration) (messaging.EmailSender, error) {
	s.cancel()
	return s.sender, nil
}

func TestDetailWordsEveryHold(t *testing.T) {
	assert.Equal(t, "sending is suspended for this workspace", outboundmessages.HoldDetail(holdreason.WorkspaceSuspended))
	assert.Equal(t, "no integration of the channel can send: the one named is disabled, archived or of another channel, or the channel has no default", outboundmessages.HoldDetail(holdreason.NoIntegration))
	assert.Equal(t, "the sending domain of the From is not verified", outboundmessages.HoldDetail(holdreason.UnverifiedDomain))
	assert.Equal(t, "the email provider has stopped sending from this account", outboundmessages.HoldDetail(holdreason.ProviderStopped))
	assert.Equal(t, "sending is currently on hold for this workspace: custom_reason", outboundmessages.HoldDetail("custom_reason"))
}

func TestSendRejectsIncompleteRequests(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)

	cases := map[string]struct {
		mutate func(*outboundmessages.Request)
		want   string
	}{
		"no key":         {func(r *outboundmessages.Request) { r.Key = "" }, "idempotency key required"},
		"no destination": {func(r *outboundmessages.Request) { r.Destination = "   " }, "destination required"},
		"no ref":         {func(r *outboundmessages.Request) { r.Ref = nil }, "ref required"},
		// The owner keys cannot say a recipient implies its Broadcast, nor an Enrollment its
		// Automation (ADR 0250): the operation refuses the message that names one without the other.
		"recipient without its broadcast": {func(r *outboundmessages.Request) {
			r.Ref = outboundmessages.BroadcastRef{RecipientID: 1}
		}, "recipient needs its broadcast"},
		"enrollment without its automation": {func(r *outboundmessages.Request) {
			r.Ref = outboundmessages.AutomationRef{RunID: 1}
		}, "enrollment needs its automation"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			req := transactional("tx:invalid", "a@example.com")
			tc.mutate(&req)
			_, err := m.Send(t.Context(), env.DB.Scoped(fixtures.AcmeID), req)
			assert.ErrorContains(t, err, tc.want)
		})
	}
	assert.Empty(t, env.CustomerMail.Messages())
}

func TestSendInfrastructureErrorsAreReturnedNotDecided(t *testing.T) {
	t.Run("replay lookup fails", func(t *testing.T) {
		env := testhelper.Setup(t)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		_, err := newModule(env).Send(ctx, env.DB.Scoped(fixtures.AcmeID), transactional("tx:cancel", "a@example.com"))
		assert.Error(t, err)
	})

	t.Run("unknown workspace", func(t *testing.T) {
		env := testhelper.Setup(t)
		req := transactional("tx:nows", "a@example.com")
		_, err := newModule(env).Send(t.Context(), env.DB.Scoped(987654), req)
		assert.ErrorContains(t, err, "load workspace 987654")
	})

	t.Run("sender cannot be resolved", func(t *testing.T) {
		env := testhelper.Setup(t)
		m := outboundmessages.New(env.Bus, testhelper.Module[*holds.Holds](env), senders{err: errors.New("vault down")}, nil, testhelper.Module[outboundmessages.Modules](env), outboundmessages.Deps{}, outboundmessages.Config{}, time.Now)
		_, err := m.Send(t.Context(), env.DB.Scoped(fixtures.AcmeID), transactional("tx:nosender", "a@example.com"))
		require.ErrorContains(t, err, "resolve sender")
		assert.ErrorContains(t, err, "vault down")
	})

	t.Run("sending domain lookup fails", func(t *testing.T) {
		env := testhelper.Setup(t)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		m := outboundmessages.New(env.Bus, testhelper.Module[*holds.Holds](env), cancelingSenders{cancel: cancel, sender: env.CustomerMail}, nil, testhelper.Module[outboundmessages.Modules](env), outboundmessages.Deps{}, outboundmessages.Config{}, time.Now)
		_, err := m.Send(ctx, env.DB.Scoped(fixtures.AcmeID), transactional("tx:domaindb", "a@example.com"))
		assert.ErrorContains(t, err, "check sending domain")
	})
}

// Send and Preflight read one gate and agree, on real rows, on an active Staff hold and a
// lapsed one; the send goes out again once the hold lapses.
func TestSendAndPreflightAgreeOnAStaffHold(t *testing.T) {
	env, clock := testhelper.SetupInStaffHoldWindow(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	m := newModule(env)
	agree := func(key string, want holdreason.Reason) {
		t.Helper()
		hold, err := m.Preflight(ctx, s, outboundmessages.EmailContent{}, nil)
		require.NoError(t, err)
		res, err := m.Send(ctx, s, transactional(key, "a@example.com"))
		require.NoError(t, err)
		assert.Equal(t, want, hold, "Preflight")
		if want == "" {
			assert.Equal(t, outboundmessages.Sent, res.Outcome, "Send")
			return
		}
		assert.Equal(t, outboundmessages.Held, res.Outcome, "Send")
		assert.Equal(t, want, res.Hold, "Send")
		assert.Zero(t, res.MessageID, "a hold records nothing")
	}

	clock.Set(env.FixturesNow())
	agree("tx:lapsed", "")
	clock.Set(env.FixturesNow().Add(-testhelper.StaffHoldWindowAgo))
	agree("tx:active", holdreason.StaffHold)
	lapsed := byKey(t, env, "tx:lapsed")
	sent := env.CustomerMail.Messages()
	assert.Equal(t, []int64{lapsed.ID}, outboundIDs(sent), "only the lapsed-hold send went out")
	clock.Set(env.FixturesNow())
	agree("tx:active", "")
}

// Frozen is suspended and held by Staff, FrozenDoomed is both and deleted too.
func TestDeletionIsReportedBeforeSuspensionAndStaffHolds(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := newModule(env)

	res, err := m.Send(ctx, env.DB.Scoped(fixtures.FrozenID), transactional("tx:susp", "a@example.com"))
	require.NoError(t, err)
	assert.Equal(t, holdreason.WorkspaceSuspended, res.Hold)

	res, err = m.Send(ctx, env.DB.Scoped(fixtures.FrozenDoomedID), transactional("tx:both", "a@example.com"))
	require.NoError(t, err)
	assert.Equal(t, holdreason.WorkspacePendingDeletion, res.Hold)
	assert.Empty(t, env.CustomerMail.Messages())
}

// A core-only instance (no `staff` license) honors deletion and suspension and ignores Staff
// holds.
func TestACoreOnlyInstanceIgnoresStaffHoldsButHonorsDeletionAndSuspension(t *testing.T) {
	env, _ := testhelper.SetupInStaffHoldWindow(t, testhelper.WithoutLicense())
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	m := outboundmessages.New(
		env.Bus,
		testhelper.Module[*holds.Holds](env),
		senders{sender: env.CustomerMail},
		messagetoken.New(env.Cipher, "test-secret", "http://local", time.Now), testhelper.Module[outboundmessages.Modules](env),
		outboundmessages.Deps{},
		outboundmessages.Config{},
		time.Now,
	)

	res, err := m.Send(ctx, s, transactional("tx:core", "a@example.com"))
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, res.Outcome, "the Staff hold is ignored")

	res, err = m.Send(ctx, env.DB.Scoped(fixtures.FrozenID), transactional("tx:core-susp", "a@example.com"))
	require.NoError(t, err)
	assert.Equal(t, holdreason.WorkspaceSuspended, res.Hold)

	res, err = m.Send(ctx, env.DB.Scoped(fixtures.FrozenDoomedID), transactional("tx:core-del", "a@example.com"))
	require.NoError(t, err)
	assert.Equal(t, holdreason.WorkspacePendingDeletion, res.Hold)
}

// The lease a claim is written with is the module's: its end is the claim's time plus the lease, a
// retry meeting it live is told the send is in progress, and MarkFailed leaves it alone.
func TestWithLeaseControlsWhenAClaimCanBeTakenOver(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	const key = "tx:lease-config"
	req := transactional(key, "lease.demo@codebasics.dev")
	var during *ent.OutboundMessage
	var retryErr, failErr error
	sender := &reentrantSender{EmailSender: env.CustomerMail}
	sender.onSend = func() {
		during = env.Unscoped.OutboundMessage.Query().Where(outboundmessage.WorkspaceID(fixtures.AcmeID), outboundmessage.IdempotencyKey(key)).OnlyX(ctx)
		_, retryErr = newModule(env).Send(ctx, s, req)
		failErr = newModule(env).MarkFailed(ctx, s, key, errors.New("gave up"))
	}
	m := outboundmessages.New(env.Bus, testhelper.Module[*holds.Holds](env), senders{sender: sender}, messagetoken.New(env.Cipher, "s", "http://local", time.Now), testhelper.Module[outboundmessages.Modules](env), outboundmessages.Deps{}, outboundmessages.Config{Lease: time.Hour}, time.Now)

	res, err := m.Send(ctx, s, req)

	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, res.Outcome)
	require.NotNil(t, during.LeaseEndsAt)
	assert.WithinDuration(t, during.ClaimedAt.Add(time.Hour), *during.LeaseEndsAt, time.Second)
	require.ErrorIs(t, retryErr, outboundmessages.ErrInProgress)
	require.NoError(t, failErr)
}

func TestReplayReportsSkippedAndFailedOutcomes(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := newModule(env)

	skipped := transactional("tx:skip", suppressd)
	first, err := m.Send(ctx, env.DB.Scoped(fixtures.AcmeID), skipped)
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Skipped, first.Outcome)
	assert.Equal(t, skipreason.Suppressed, first.SkippedReason)
	again, err := m.Send(ctx, env.DB.Scoped(fixtures.AcmeID), skipped)
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Skipped, again.Outcome)
	assert.Equal(t, skipreason.Suppressed, again.SkippedReason)
	assert.True(t, again.Replayed)
	assert.Equal(t, first.MessageID, again.MessageID)

	broken := transactional("tx:broken", "a@example.com")
	broken.Content = outboundmessages.EmailContent{Subject: "{% if %}broken", Body: htmlBody}
	first, err = m.Send(ctx, env.DB.Scoped(fixtures.AcmeID), broken)
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Failed, first.Outcome)
	again, err = m.Send(ctx, env.DB.Scoped(fixtures.AcmeID), broken)
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Failed, again.Outcome)
	assert.Equal(t, first.Failure, again.Failure)
	assert.True(t, again.Replayed)
}

func TestComposeBindsContactFieldsWithRequestVariablesWinning(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)
	first, last := "Ada", "Lovelace"
	email := emailaddress.Address("ada@example.com")

	req := transactional("tx:bind", email.String())
	req = withSubject(req, "{{ nick }}|{{ first_name }}|{{ last_name }}|{{ email }}|{{ plan }}")
	req.Contact = &ent.Contact{
		Email: &email, FirstName: &first, LastName: &last,
		// A custom field must never shadow a core field; the Request wins over both.
		CustomFields: map[string]any{"nick": "countess", "first_name": "SHADOW", "plan": "free"},
	}
	req.Variables = map[string]any{"plan": "pro"}
	res, err := m.Send(t.Context(), env.DB.Scoped(fixtures.AcmeID), req)
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, res.Outcome)
	msgs := env.CustomerMail.Messages()
	require.Equal(t, []int64{res.MessageID}, outboundIDs(msgs))
	assert.Equal(t, "countess|Ada|Lovelace|ada@example.com|pro", msgs[0].Subject)

	// A Contact with no core fields binds them as empty, not as a missing variable.
	bare := transactional("tx:bind-bare", "bare@example.com")
	bare = withSubject(bare, "[{{ first_name }}][{{ email }}]")
	bare.Contact = &ent.Contact{}
	bareRes, err := m.Send(t.Context(), env.DB.Scoped(fixtures.AcmeID), bare)
	require.NoError(t, err)
	msgs = env.CustomerMail.Messages()
	require.Equal(t, []int64{res.MessageID, bareRes.MessageID}, outboundIDs(msgs))
	assert.Equal(t, "[][]", msgs[1].Subject)
}

func TestTrackedMarketingSendRewritesLinksAndAddsPixel(t *testing.T) {
	env := testhelper.Setup(t)
	req := marketing(t, env, "bc:tracked", fixtures.ContactAliceID)
	req.Track = true
	req = withBody(req, `<p><a href="https://example.com/x">go</a></p>`)

	res, err := newModule(env).Send(t.Context(), env.DB.Scoped(fixtures.AcmeID), req)
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, res.Outcome)

	msgs := env.CustomerMail.Messages()
	require.Equal(t, []int64{res.MessageID}, outboundIDs(msgs))
	assert.Contains(t, msgs[0].HTML, "/e/c/", "links go through the click tracker")
	assert.Contains(t, msgs[0].HTML, "/e/o/", "open pixel is embedded")
	assert.Contains(t, msgs[0].HTML, "unsubscribe")
	assert.NotEmpty(t, msgs[0].ListUnsubscribeURL)
}

// Each kind of Ref stamps its own record on the message, and the kind with it, and nothing of
// another kind's.
func TestClaimRecordsTheRefOfItsKindOnTheMessage(t *testing.T) {
	cases := []struct {
		ref   outboundmessages.Ref
		check func(t *testing.T, row *ent.OutboundMessage)
	}{
		{
			// A recipient that has no message yet (ADR 0015 gives each one message).
			outboundmessages.BroadcastRef{BroadcastID: fixtures.BroadcastArchivedID, RecipientID: fixtures.BroadcastRecipientParkedAliceID},
			func(t *testing.T, row *ent.OutboundMessage) {
				t.Helper()
				assert.Equal(t, int64(fixtures.BroadcastArchivedID), *row.BroadcastID)
				assert.Equal(t, int64(fixtures.BroadcastRecipientParkedAliceID), *row.BroadcastRecipientID)
				assert.Nil(t, row.AutomationID)
				assert.Nil(t, row.TemplateID)
			},
		},
		{
			outboundmessages.AutomationRef{AutomationID: fixtures.AutomationWelcomeSeriesID, RunID: fixtures.AutomationRunWelcomeCompletedID, Step: automationstep.Sent{VersionStep: automationstep.VersionStep{VersionID: fixtures.AutomationWelcomeSeriesVersionID, StepID: automationstep.MustParseID("9c2251c9-031a-5e1e-b3a5-d4d37085ffe8")}, Version: 1}},
			func(t *testing.T, row *ent.OutboundMessage) {
				t.Helper()
				assert.Equal(t, int64(fixtures.AutomationWelcomeSeriesID), *row.AutomationID)
				assert.Equal(t, int64(fixtures.AutomationRunWelcomeCompletedID), *row.AutomationRunID)
				assert.Equal(t, int64(fixtures.AutomationWelcomeSeriesVersionID), *row.AutomationVersionID)
				assert.Equal(t, automationstep.MustParseID("9c2251c9-031a-5e1e-b3a5-d4d37085ffe8"), *row.AutomationStepID)
				assert.Nil(t, row.BroadcastID)
				assert.Nil(t, row.TemplateID)
			},
		},
		{
			outboundmessages.TransactionalRef{TemplateID: fixtures.TemplateWelcomeID},
			func(t *testing.T, row *ent.OutboundMessage) {
				t.Helper()
				assert.Equal(t, int64(fixtures.TemplateWelcomeID), *row.TemplateID)
				assert.Nil(t, row.BroadcastID)
				assert.Nil(t, row.AutomationID)
			},
		},
	}
	for _, tc := range cases {
		name := string(tc.ref.Kind())
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ctx := t.Context()
			req := transactional("refs:"+name, "refs@example.com")
			req.ContactID = fixtures.ContactAliceID
			req.Ref = tc.ref
			res, err := newModule(env).Send(ctx, env.DB.Scoped(fixtures.AcmeID), req)
			require.NoError(t, err)

			row := env.Unscoped.OutboundMessage.GetX(ctx, res.MessageID)
			assert.Equal(t, tc.ref.Kind(), row.Kind)
			assert.Equal(t, int64(fixtures.ContactAliceID), *row.ContactID)
			tc.check(t, row)
		})
	}
}

func TestClaimErrors(t *testing.T) {
	ctx := t.Context()

	t.Run("insert fails for a reason other than the key", func(t *testing.T) {
		env := testhelper.Setup(t)
		onOutboundMutation(env, func(ctx context.Context, m *ent.OutboundMessageMutation, next ent.Mutator) (ent.Value, error) {
			if m.Op().Is(ent.OpCreate) {
				return nil, errors.New("disk full")
			}
			return next.Mutate(ctx, m)
		})
		_, err := newModule(env).Send(ctx, env.DB.Scoped(fixtures.AcmeID), transactional("tx:insert", "a@example.com"))
		require.ErrorContains(t, err, "disk full")
		assert.Empty(t, env.CustomerMail.Messages())
	})

	t.Run("lost the insert race to a finished send", func(t *testing.T) {
		env := testhelper.Setup(t)
		raced := false
		onOutboundMutation(env, func(ctx context.Context, m *ent.OutboundMessageMutation, next ent.Mutator) (ent.Value, error) {
			if m.Op().Is(ent.OpCreate) && !raced {
				raced = true
				// Another attempt records the same key as sent between our replay check and insert.
				// test writes: a concurrent write simulated inside a hook is the race under test
				testhelper.UnscopedOf(m.Client()).OutboundMessage.Create().SetWorkspaceID(fixtures.AcmeID).SetKind(outboundmessage.KindTransactional).SetChannel(channels.Email).
					SetIdempotencyKey("tx:race").SetDestination("a@example.com").SetClaimedAt(time.Now()).
					SetDeliveryState(outboundmessage.DeliveryStateSent).ExecX(ctx)
				// The real insert now meets the key and inserts nothing.
			}
			return next.Mutate(ctx, m)
		})
		res, err := newModule(env).Send(ctx, env.DB.Scoped(fixtures.AcmeID), transactional("tx:race", "a@example.com"))
		require.NoError(t, err)
		assert.Equal(t, outboundmessages.Sent, res.Outcome)
		assert.True(t, res.Replayed)
		assert.Empty(t, env.CustomerMail.Messages(), "the winner already sent it")
	})

	t.Run("lost the insert race to a live claim", func(t *testing.T) {
		env := testhelper.Setup(t)
		raced := false
		onOutboundMutation(env, func(ctx context.Context, m *ent.OutboundMessageMutation, next ent.Mutator) (ent.Value, error) {
			if m.Op().Is(ent.OpCreate) && !raced {
				raced = true
				// test writes: a concurrent write simulated inside a hook is the race under test
				testhelper.UnscopedOf(m.Client()).OutboundMessage.Create().SetWorkspaceID(fixtures.AcmeID).SetKind(outboundmessage.KindTransactional).SetChannel(channels.Email).
					SetIdempotencyKey("tx:race").SetDestination("a@example.com").SetDeliveryState(outboundmessage.DeliveryStatePending).SetClaimedAt(time.Now()).SetLeaseEndsAt(time.Now().Add(time.Hour)).ExecX(ctx)
				// The real insert now meets the key and inserts nothing.
			}
			return next.Mutate(ctx, m)
		})
		_, err := newModule(env).Send(ctx, env.DB.Scoped(fixtures.AcmeID), transactional("tx:race", "a@example.com"))
		require.ErrorIs(t, err, outboundmessages.ErrInProgress)
		assert.Empty(t, env.CustomerMail.Messages())
	})

	t.Run("lost the insert race to an abandoned claim and adopts it", func(t *testing.T) {
		env := testhelper.Setup(t)
		raced := false
		onOutboundMutation(env, func(ctx context.Context, m *ent.OutboundMessageMutation, next ent.Mutator) (ent.Value, error) {
			if m.Op().Is(ent.OpCreate) && !raced {
				raced = true
				// test writes: a concurrent write simulated inside a hook is the race under test
				testhelper.UnscopedOf(m.Client()).OutboundMessage.Create().SetWorkspaceID(fixtures.AcmeID).SetKind(outboundmessage.KindTransactional).SetChannel(channels.Email).
					SetIdempotencyKey("tx:race").SetDestination("a@example.com").SetDeliveryState(outboundmessage.DeliveryStatePending).
					SetClaimedAt(time.Now().Add(-time.Hour)).SetLeaseEndsAt(time.Now().Add(-time.Hour)).ExecX(ctx)
				// The real insert now meets the key and inserts nothing.
			}
			return next.Mutate(ctx, m)
		})
		res, err := newModule(env).Send(ctx, env.DB.Scoped(fixtures.AcmeID), transactional("tx:race", "a@example.com"))
		require.NoError(t, err)
		assert.Equal(t, outboundmessages.Sent, res.Outcome)
		sent := env.CustomerMail.Messages()
		assert.Equal(t, []int64{res.MessageID}, outboundIDs(sent))
	})

	t.Run("the key is taken but holds no row", func(t *testing.T) {
		env := testhelper.Setup(t)
		onOutboundMutation(env, func(ctx context.Context, m *ent.OutboundMessageMutation, next ent.Mutator) (ent.Value, error) {
			if m.Op().Is(ent.OpCreate) {
				// The insert met the key and inserted nothing, and the row is gone by the re-read.
				return nil, sql.ErrNoRows
			}
			return next.Mutate(ctx, m)
		})
		_, err := newModule(env).Send(ctx, env.DB.Scoped(fixtures.AcmeID), transactional("tx:ghost", "a@example.com"))
		require.ErrorContains(t, err, "held no row")
		assert.Empty(t, env.CustomerMail.Messages())
	})

	t.Run("re-reading the winner fails", func(t *testing.T) {
		env := testhelper.Setup(t)
		failFind := false
		onOutboundMutation(env, func(ctx context.Context, m *ent.OutboundMessageMutation, next ent.Mutator) (ent.Value, error) {
			if m.Op().Is(ent.OpCreate) {
				failFind = true
				return nil, sql.ErrNoRows
			}
			return next.Mutate(ctx, m)
		})
		lag := ent.InterceptFunc(func(next ent.Querier) ent.Querier {
			return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
				if _, ok := q.(*ent.OutboundMessageQuery); ok && failFind {
					return nil, errors.New("replica lag")
				}
				return next.Query(ctx, q)
			})
		})
		env.DB.Intercept(lag) // the claim's re-read runs in its transaction, which inherits it
		_, err := newModule(env).Send(ctx, env.DB.Scoped(fixtures.AcmeID), transactional("tx:findfail", "a@example.com"))
		assert.ErrorContains(t, err, "replica lag")
	})

	t.Run("adopting a stale claim fails", func(t *testing.T) {
		env := testhelper.Setup(t)
		onOutboundMutation(env, func(ctx context.Context, m *ent.OutboundMessageMutation, next ent.Mutator) (ent.Value, error) {
			if m.Op().Is(ent.OpUpdate) {
				return nil, errors.New("write refused")
			}
			return next.Mutate(ctx, m)
		})
		_, err := newModule(env).Send(ctx, env.DB.Scoped(fixtures.AcmeID), transactional(staleClaimKey, "lease.demo@codebasics.dev"))
		require.ErrorContains(t, err, "write refused")
		assert.Empty(t, env.CustomerMail.Messages())
	})

	t.Run("a competing retry adopts the stale claim first", func(t *testing.T) {
		env := testhelper.Setup(t)
		raced := false
		onOutboundMutation(env, func(ctx context.Context, m *ent.OutboundMessageMutation, next ent.Mutator) (ent.Value, error) {
			if m.Op().Is(ent.OpUpdate) && !raced {
				raced = true
				// The other retry refreshes the claim token just before our conditional update.
				// test writes: a concurrent retry simulated inside a hook is the race under test
				env.Unscoped.OutboundMessage.Update().Where(outboundmessage.IdempotencyKey(staleClaimKey)).
					AddAttempt(1).SetLeaseEndsAt(time.Now().Add(time.Hour)).ExecX(ctx)
			}
			return next.Mutate(ctx, m)
		})
		_, err := newModule(env).Send(ctx, env.DB.Scoped(fixtures.AcmeID), transactional(staleClaimKey, "lease.demo@codebasics.dev"))
		require.ErrorIs(t, err, outboundmessages.ErrInProgress)
		assert.Empty(t, env.CustomerMail.Messages())
	})
}

// Send-eligibility is checked before the claim (ADR 0178): a check that cannot be made fails
// closed, with nothing sent and no row under the key.
func TestEligibilityFailureFailsClosedBeforeAnyClaim(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// The eligibility rule runs through the Workspace's Suppression query.
	env.Unscoped.Suppression.Intercept(ent.InterceptFunc(func(_ ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(_ context.Context, _ ent.Query) (ent.Value, error) {
			return nil, errors.New("rule store unavailable")
		})
	}))

	_, err := newModule(env).Send(ctx, env.DB.Scoped(fixtures.AcmeID), transactional("tx:elig", "a@example.com"))
	require.ErrorContains(t, err, "rule store unavailable")
	assert.Empty(t, env.CustomerMail.Messages(), "fail closed: nothing is sent when eligibility cannot be checked")
	rows := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.WorkspaceID(fixtures.AcmeID), outboundmessage.IdempotencyKey("tx:elig")).IDsX(ctx)
	assert.Empty(t, rows, "nothing was claimed")
}

func TestFinishErrors(t *testing.T) {
	ctx := t.Context()

	t.Run("recording a skip fails", func(t *testing.T) {
		env := testhelper.Setup(t)
		onOutboundMutation(env, func(ctx context.Context, m *ent.OutboundMessageMutation, next ent.Mutator) (ent.Value, error) {
			if st, ok := m.DeliveryState(); ok && st == outboundmessage.DeliveryStateSkipped {
				return nil, errors.New("write refused")
			}
			return next.Mutate(ctx, m)
		})
		_, err := newModule(env).Send(ctx, env.DB.Scoped(fixtures.AcmeID), transactional("tx:finish", suppressd))
		assert.ErrorContains(t, err, "write refused")
	})

	t.Run("an adopted claim was taken over while we decided", func(t *testing.T) {
		env := testhelper.Setup(t)
		// The fixture stale claim is adopted, then Skipped: another attempt takes it over just
		// before the Skipped is written.
		const key = "transactional:fixture-stale-claim"
		onOutboundMutation(env, func(ctx context.Context, m *ent.OutboundMessageMutation, next ent.Mutator) (ent.Value, error) {
			if st, ok := m.DeliveryState(); ok && st == outboundmessage.DeliveryStateSkipped {
				// test writes: another attempt taking the claim over, simulated inside a hook, is the race under test
				env.Unscoped.OutboundMessage.Update().Where(outboundmessage.IdempotencyKey(key)).
					AddAttempt(1).ExecX(ctx)
			}
			return next.Mutate(ctx, m)
		})
		_, err := newModule(env).Send(ctx, env.DB.Scoped(fixtures.AcmeID), transactional(key, suppressd))
		assert.ErrorIs(t, err, outboundmessages.ErrInProgress)
	})
}

// A stale claim token cannot write any final status: whichever attempt took the claim over
// owns the row, and the late one is told so (ErrInProgress) and leaves it untouched.
func TestAStaleClaimTokenCannotWriteFailed(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	req := transactional("tx:stale-failed", "a@example.com")
	req = withSubject(req, "{% if %}broken")
	onOutboundMutation(env, func(ctx context.Context, m *ent.OutboundMessageMutation, next ent.Mutator) (ent.Value, error) {
		if st, ok := m.DeliveryState(); ok && st == outboundmessage.DeliveryStateFailed {
			// Another attempt takes the claim over just before this one writes.
			// test writes: another attempt taking the claim over, simulated inside a hook, is the race under test
			env.Unscoped.OutboundMessage.Update().Where(outboundmessage.IdempotencyKey(req.Key)).
				AddAttempt(1).ExecX(ctx)
		}
		return next.Mutate(ctx, m)
	})

	_, err := newModule(env).Send(ctx, env.DB.Scoped(fixtures.AcmeID), req)

	require.ErrorIs(t, err, outboundmessages.ErrInProgress)
	claim := byKey(t, env, req.Key)
	assert.Equal(t, outboundmessage.DeliveryStatePending, claim.DeliveryState)
}

// takeoverSender is a provider whose call outlives the lease: another attempt takes the claim
// over while it runs.
type takeoverSender struct {
	messaging.EmailSender

	takeOver func(context.Context)
}

func (s takeoverSender) DefaultFrom() (address emailaddress.Address, name string) {
	return s.EmailSender.(messaging.DefaultFromer).DefaultFrom()
}

var _ messaging.DefaultFromer = (*takeoverSender)(nil)

func (s takeoverSender) Send(ctx context.Context, msg messaging.EmailMessage) (messaging.Receipt, error) {
	s.takeOver(ctx)
	return s.EmailSender.Send(ctx, msg)
}

func TestAStaleClaimTokenCannotWriteSent(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	req := transactional("tx:stale-sent", "a@example.com")
	slow := takeoverSender{EmailSender: env.CustomerMail, takeOver: func(ctx context.Context) {
		// test writes: another attempt taking the claim over while the provider's call runs is the race under test
		env.Unscoped.OutboundMessage.Update().Where(outboundmessage.IdempotencyKey(req.Key)).
			AddAttempt(1).ExecX(ctx)
	}}
	m := outboundmessages.New(env.Bus, testhelper.Module[*holds.Holds](env), senders{sender: slow}, messagetoken.New(env.Cipher, "test-secret", "http://local", time.Now), testhelper.Module[outboundmessages.Modules](env), outboundmessages.Deps{}, outboundmessages.Config{}, time.Now)

	_, err := m.Send(ctx, env.DB.Scoped(fixtures.AcmeID), req)

	require.ErrorIs(t, err, outboundmessages.ErrInProgress)
	claim := byKey(t, env, req.Key)
	assert.Equal(t, outboundmessage.DeliveryStatePending, claim.DeliveryState)
}

func TestPreflightErrors(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	_, err := newModule(env).Preflight(ctx, env.DB.Scoped(987654), outboundmessages.EmailContent{}, nil)
	require.ErrorContains(t, err, "load workspace")

	canceled, cancel := context.WithCancel(ctx)
	cancel()
	_, err = newModule(env).Preflight(canceled, env.DB.Scoped(fixtures.AcmeID), outboundmessages.EmailContent{}, nil)
	assert.ErrorContains(t, err, "load workspace")
}

func TestSendTestOutcomes(t *testing.T) {
	ctx := t.Context()
	req := outboundmessages.TestRequest{To: "Preview@Example.com",
		Content: outboundmessages.EmailContent{Subject: "s", Body: htmlBody}}

	t.Run("unknown workspace", func(t *testing.T) {
		env := testhelper.Setup(t)
		_, err := newModule(env).SendTest(ctx, env.DB.Scoped(987654), req)
		assert.ErrorContains(t, err, "load workspace 987654")
	})

	t.Run("content that does not render is Failed", func(t *testing.T) {
		env := testhelper.Setup(t)
		bad := req
		bad.Content.Subject = "{% if %}broken"
		res, err := newModule(env).SendTest(ctx, env.DB.Scoped(fixtures.AcmeID), bad)
		require.NoError(t, err)
		assert.Equal(t, outboundmessages.Failed, res.Outcome)
		assert.NotEmpty(t, res.Failure)
		assert.Empty(t, env.CustomerMail.Messages())
	})

	t.Run("destination is normalized", func(t *testing.T) {
		env := testhelper.Setup(t)
		res, err := newModule(env).SendTest(ctx, env.DB.Scoped(fixtures.AcmeID), req)
		require.NoError(t, err)
		assert.Equal(t, outboundmessages.Sent, res.Outcome)
		sent := env.CustomerMail.Messages()
		require.Equal(t, []string{"preview@example.com"}, testhelper.MailRecipients(sent))
	})

	t.Run("domain loses verification at sign time", func(t *testing.T) {
		env := testhelper.Setup(t)
		env.CustomerMail.SetErr(messaging.ErrUnverifiedSendingDomain)
		res, err := newModule(env).SendTest(ctx, env.DB.Scoped(fixtures.AcmeID), req)
		require.NoError(t, err)
		assert.Equal(t, outboundmessages.Held, res.Outcome)
		assert.Equal(t, holdreason.UnverifiedDomain, res.Hold)
	})

	t.Run("provider error is returned", func(t *testing.T) {
		env := testhelper.Setup(t)
		env.CustomerMail.SetErr(errors.New("smtp unavailable"))
		_, err := newModule(env).SendTest(ctx, env.DB.Scoped(fixtures.AcmeID), req)
		require.ErrorContains(t, err, "test send to preview@example.com")
		assert.ErrorContains(t, err, "smtp unavailable")
	})
}

func TestSendEmailBroadcastTestRefusesEveryOutcomeButSent(t *testing.T) {
	ctx := t.Context()
	from, fromName := addr("hello@codebasics.dev"), "CodeBasics"
	broadcast := func(subject, body string) *ent.Broadcast {
		return &ent.Broadcast{WorkspaceID: fixtures.AcmeID, Channel: channels.Email, Subject: &subject, Body: &body, FromEmail: &from, FromName: &fromName}
	}

	t.Run("sent", func(t *testing.T) {
		env := testhelper.Setup(t)
		_, err := newModule(env).SendEmailBroadcastTest(ctx, env.DB.Scoped(fixtures.AcmeID), broadcast("Launch {{ first_name }}", htmlBody), outboundmessages.EmailTestAddress{Email: "me@example.com"})
		require.NoError(t, err)

		msgs := env.CustomerMail.Messages()
		require.Equal(t, []string{"me@example.com"}, testhelper.MailRecipients(msgs))
		assert.Equal(t, "[Test] Launch Alex", msgs[0].Subject, "marked as a test, merged with sample data")
		assert.Equal(t, "me@example.com", msgs[0].To)
		assert.Contains(t, msgs[0].HTML, "Hi Alex")
		assert.Equal(t, "hello@codebasics.dev", msgs[0].From.String())
	})

	t.Run("held", func(t *testing.T) {
		env := testhelper.Setup(t)
		_, err := newModule(env).SendEmailBroadcastTest(ctx, env.DB.Scoped(fixtures.FrozenID), broadcast("s", htmlBody), outboundmessages.EmailTestAddress{Email: "me@example.com"})
		require.ErrorIs(t, err, outboundmessages.ErrHeld)
		assert.Equal(t, "the message was not sent: sending is suspended for this workspace", validation.Message(err))
	})

	t.Run("send error", func(t *testing.T) {
		env := testhelper.Setup(t)
		env.CustomerMail.SetErr(errors.New("smtp unavailable"))
		_, err := newModule(env).SendEmailBroadcastTest(ctx, env.DB.Scoped(fixtures.AcmeID), broadcast("s", htmlBody), outboundmessages.EmailTestAddress{Email: "me@example.com"})
		require.ErrorContains(t, err, "smtp unavailable")
		assert.NotErrorIs(t, err, outboundmessages.ErrHeld, "a failed send is a fault, not a refusal")
	})

	t.Run("content does not render", func(t *testing.T) {
		env := testhelper.Setup(t)
		_, err := newModule(env).SendEmailBroadcastTest(ctx, env.DB.Scoped(fixtures.AcmeID), broadcast("{% if %}broken", htmlBody), outboundmessages.EmailTestAddress{Email: "me@example.com"})
		require.ErrorIs(t, err, emailrender.ErrInvalidContent)
		assert.Empty(t, env.CustomerMail.Messages())
	})
}
