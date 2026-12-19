package fixtures_test

import (
	"fmt"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// Several rows copy the id of a relation that never changes by its meaning (a version's Automation
// or Rule, a grant's client, the Contact of a run or a recipient), so queries filter and group by it
// without a join. The database keeps no copy in step with the row it repeats (no CHECK constraints
// or triggers, ent/schema/AGENTS.md): the copies written once are Immutable in ent, the others move
// with their group, and the fixtures must agree with both, or tests would start from a state
// production never writes.
func TestFixtureCopiesAgreeWithTheRowsTheyRepeat(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	t.Run("an Enrollment's Automation is its version's", func(t *testing.T) {
		runs, err := env.Unscoped.AutomationRun.Query().WithVersion().All(ctx)
		require.NoError(t, err)
		assertCopiesAgree(t, "automation run", runs, func(r *ent.AutomationRun) (int64, int64, int64) {
			return r.ID, r.AutomationID, r.Edges.Version.AutomationID
		})
	})

	t.Run("a Firing's Rule is its version's", func(t *testing.T) {
		firings, err := env.Unscoped.RuleFiring.Query().WithVersion().All(ctx)
		require.NoError(t, err)
		assertCopiesAgree(t, "rule firing", firings, func(f *ent.RuleFiring) (int64, int64, int64) {
			return f.ID, f.RuleID, f.Edges.Version.RuleID
		})
	})

	t.Run("a message's Automation is its version's", func(t *testing.T) {
		messages, err := env.Unscoped.OutboundMessage.Query().
			Where(outboundmessage.Or(outboundmessage.AutomationIDNotNil(), outboundmessage.AutomationVersionIDNotNil())).
			WithAutomationVersion().
			All(ctx)
		require.NoError(t, err)
		assertCopiesAgree(t, "outbound message", messages, func(m *ent.OutboundMessage) (int64, int64, int64) {
			return m.ID, lo.FromPtr(m.AutomationID), versionAutomation(m.Edges.AutomationVersion)
		})
	})

	// The send stamps the version's number on the message, beside its id, so a read gives it without
	// loading the version: a message that names a version carries its number, and the number is the
	// version's.
	t.Run("a message's Automation version number is its version's", func(t *testing.T) {
		messages, err := env.Unscoped.OutboundMessage.Query().
			Where(outboundmessage.Or(
				outboundmessage.AutomationVersionIDNotNil(),
				outboundmessage.AutomationVersionNumberNotNil(),
			)).
			WithAutomationVersion().
			All(ctx)
		require.NoError(t, err)
		assertCopiesAgree(t, "outbound message", messages, func(m *ent.OutboundMessage) (int64, int64, int64) {
			return m.ID, int64(lo.FromPtr(m.AutomationVersionNumber)), versionNumber(m.Edges.AutomationVersion)
		})
	})

	t.Run("a message's Contact is its Enrollment's", func(t *testing.T) {
		messages, err := env.Unscoped.OutboundMessage.Query().
			Where(outboundmessage.AutomationRunIDNotNil()).
			WithAutomationRun().
			All(ctx)
		require.NoError(t, err)
		assertCopiesAgree(t, "outbound message", messages, func(m *ent.OutboundMessage) (int64, int64, int64) {
			return m.ID, lo.FromPtr(m.ContactID), m.Edges.AutomationRun.ContactID
		})
	})

	t.Run("a message's Contact is its recipient's", func(t *testing.T) {
		messages, err := env.Unscoped.OutboundMessage.Query().
			Where(outboundmessage.BroadcastRecipientIDNotNil()).
			WithBroadcastRecipient().
			All(ctx)
		require.NoError(t, err)
		assertCopiesAgree(t, "outbound message", messages, func(m *ent.OutboundMessage) (int64, int64, int64) {
			return m.ID, lo.FromPtr(m.ContactID), m.Edges.BroadcastRecipient.ContactID
		})
	})

	t.Run("a message's Channel is its Broadcast's", func(t *testing.T) {
		messages, err := env.Unscoped.OutboundMessage.Query().
			Where(outboundmessage.BroadcastIDNotNil()).
			WithBroadcast().
			All(ctx)
		require.NoError(t, err)
		require.NotEmpty(t, messages, "the fixtures hold a message of a Broadcast")
		disagree := lo.FilterMap(messages, func(m *ent.OutboundMessage, _ int) (string, bool) {
			b := m.Edges.Broadcast
			return fmt.Sprintf("outbound message %d is on %s, its Broadcast %d on %s", m.ID, m.Channel, b.ID, b.Channel), m.Channel != b.Channel
		})
		assert.Empty(t, disagree)
	})

	// The send stamps a message's Sending source from its kind: every Broadcast shares one, an
	// Automation is its own, and a transactional or confirmation message carries none.
	t.Run("a message's Sending source is its kind's", func(t *testing.T) {
		want := map[messagekind.Kind]sendingsource.Kind{
			messagekind.Broadcast:     sendingsource.KindBroadcasts,
			messagekind.Automation:    sendingsource.KindAutomation,
			messagekind.Transactional: "",
			messagekind.Confirmation:  "",
			messagekind.Preference:    "",
		}
		messages, err := env.Unscoped.OutboundMessage.Query().All(ctx)
		require.NoError(t, err)
		require.NotEmpty(t, messages, "the fixtures hold an outbound message")
		disagree := lo.FlatMap(messages, func(m *ent.OutboundMessage, _ int) []string { return sourceDisagreements(m, want) })
		assert.Empty(t, disagree)
	})

	t.Run("an Order's credited Automation is its credited version's", func(t *testing.T) {
		orders, err := env.Unscoped.Order.Query().
			Where(order.Or(order.AutomationIDNotNil(), order.CreditedVersionIDNotNil())).
			WithCreditedVersion().
			All(ctx)
		require.NoError(t, err)
		assertCopiesAgree(t, "order", orders, func(o *ent.Order) (int64, int64, int64) {
			return o.ID, lo.FromPtr(o.AutomationID), versionAutomation(o.Edges.CreditedVersion)
		})
	})

	// An Event about an Automation and no message (an enrollment, an unsubscribe) has no version.
	t.Run("an Event's Automation is its version's", func(t *testing.T) {
		events, err := env.Unscoped.Event.Query().
			Where(event.AutomationVersionIDNotNil()).
			WithAutomationVersion().
			All(ctx)
		require.NoError(t, err)
		assertCopiesAgree(t, "event", events, func(e *ent.Event) (int64, int64, int64) {
			return e.ID, lo.FromPtr(e.AutomationID), e.Edges.AutomationVersion.AutomationID
		})
	})
	t.Run("a platform Visitor's Event source is its Event input's", func(t *testing.T) {
		rows, err := env.Unscoped.Event.Query().
			Where(event.EventSourceInputIDNotNil(), event.EventSourceIDNotNil()).WithEventSourceInput().All(ctx)
		require.NoError(t, err)
		assertCopiesAgree(t, "event", rows, func(e *ent.Event) (int64, int64, int64) {
			return e.ID, lo.FromPtr(e.EventSourceID), e.Edges.EventSourceInput.EventSourceID
		})
	})

	t.Run("a tracking attempt's Event source is its input's", func(t *testing.T) {
		rows, err := env.Unscoped.TrackingAttempt.Query().Where(trackingattempt.EventSourceInputIDNotNil()).WithEventSourceInput().All(ctx)
		require.NoError(t, err)
		assertCopiesAgree(t, "tracking attempt", rows, func(a *ent.TrackingAttempt) (int64, int64, int64) {
			return a.ID, lo.FromPtr(a.EventSourceID), a.Edges.EventSourceInput.EventSourceID
		})
	})
}

// assertCopiesAgree fails on each row whose copy differs from the value of the row it repeats, and
// on no rows at all, which would check nothing.
func assertCopiesAgree[T any](t *testing.T, kind string, rows []T, sides func(T) (id, copied, repeated int64)) {
	t.Helper()
	require.NotEmpty(t, rows, "the fixtures hold a %s with the copy", kind)
	var disagree []string
	for _, row := range rows {
		if id, copied, repeated := sides(row); copied != repeated {
			disagree = append(disagree, fmt.Sprintf("%s %d copies %d, the row it repeats says %d", kind, id, copied, repeated))
		}
	}
	assert.Empty(t, disagree)
}

// sourceDisagreements is how the message m's Sending source disagrees with want, its kind's: another
// source, a kind want does not name, or a source that cannot be read as the app reads it (an
// `automation` source names the message's own Automation, a `topic` source its Topic). None when they agree.
func sourceDisagreements(m *ent.OutboundMessage, want map[messagekind.Kind]sendingsource.Kind) []string {
	var disagree []string
	got := lo.FromPtr(m.SendingSource)
	if source, known := want[m.Kind]; !known || got != source {
		disagree = append(disagree, fmt.Sprintf("outbound message %d of kind %s has Sending source %q, its kind's is %q", m.ID, m.Kind, got, source))
	}
	if got != "" {
		if _, err := sendingsource.Of(got, outboundmessages.SourceAutomationID(m), outboundmessages.SourceTopicID(m)); err != nil {
			disagree = append(disagree, fmt.Sprintf("outbound message %d has Sending source %q without its Automation", m.ID, got))
		}
	}
	return disagree
}

// versionAutomation is the Automation of a version, or 0 for a row that names none.
func versionAutomation(v *ent.AutomationVersion) int64 {
	if v == nil {
		return 0
	}
	return v.AutomationID
}

// versionNumber is the number of a version, or 0 for a row that names none.
func versionNumber(v *ent.AutomationVersion) int64 {
	if v == nil {
		return 0
	}
	return int64(v.Version)
}
