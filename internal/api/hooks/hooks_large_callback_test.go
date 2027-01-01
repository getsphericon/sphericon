package hooks_test

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// bounces is a SendGrid callback of a hard bounce of each recipient.
func bounces(recipients []string) string {
	facts := lo.Map(recipients, func(address string, i int) map[string]any {
		id := strconv.Itoa(i)
		return map[string]any{"sg_event_id": "sg-" + id, "email": address, "smtp-id": "<m" + id + "@umbrella.test>", "event": "bounce", "type": "bounce"}
	})
	return wireJSON(facts)
}

// bouncedAndSuppressed are the addresses of the recorded bounces and of the Suppressions, sorted,
// each as often as it was recorded.
func bouncedAndSuppressed(t *testing.T, env *testhelper.TestEnv, recipients []string) (bounced, suppressed []string) {
	t.Helper()
	rows, err := env.Unscoped.Event.Query().
		Where(event.WorkspaceID(fixtures.UmbrellaID), event.ActionEQ(systemevent.EmailBounced), event.EmailNotNil()).All(t.Context())
	require.NoError(t, err)
	bounced = lo.FilterMap(rows, func(row *ent.Event, _ int) (string, bool) {
		address := lo.FromPtr(row.Email).String()
		return address, strings.HasSuffix(address, "@limit.example.com")
	})
	suppressed, err = env.Unscoped.Suppression.Query().
		Where(suppression.WorkspaceID(fixtures.UmbrellaID), suppression.DestinationIn(recipients...)).
		Select(suppression.FieldDestination).Strings(t.Context())
	require.NoError(t, err)
	slices.Sort(bounced)
	slices.Sort(suppressed)
	return bounced, suppressed
}

// bouncesOfThreeParts is more bounces than two transactions record (ADR 0389).
const bouncesOfThreeParts = 1001

// failBounceOf fails the recording of the bounce of address, until the returned call.
func failBounceOf(env *testhelper.TestEnv, address string) (pass func()) {
	var failing atomic.Bool
	failing.Store(true)
	testhelper.Module[*events.Bus](env).UseSubscribers(events.Subscriber{
		Wants: func(_ events.Envelope, ev events.DomainEvent) bool {
			delivery, ok := ev.(*sendingevents.MessageDelivery)
			return ok && delivery.Email == address && failing.Load()
		},
		Handle: func(context.Context, *scoped.Scoped, events.Envelope, events.DomainEvent) error {
			return errors.New("the bounce cannot be recorded")
		},
	})
	return func() { failing.Store(false) }
}

// A large callback is recorded in parts (ADR 0389): what a failed try kept is not recorded again
// when the Provider sends the callback again, and a 200 means every bounce is kept.
//
// request sequence: the Provider sending the callback again is the rule.
func TestTheBouncesOfALargeCallbackAreRecordedOnceEachAcrossRepeats(t *testing.T) {
	env := setupHooks(t)
	recipients := factRecipients(bouncesOfThreeParts)
	pass := failBounceOf(env, recipients[len(recipients)-1])
	body := bounces(recipients)

	failed := postSendGrid(t, env, body)

	require.Equal(t, http.StatusInternalServerError, failed.Code)
	kept := slices.Sorted(slices.Values(recipients[:1000]))
	bounced, suppressed := bouncedAndSuppressed(t, env, recipients)
	require.Equal(t, kept, bounced, "the parts before the failed one stay")
	require.Equal(t, kept, suppressed)

	pass()
	all := slices.Sorted(slices.Values(recipients))
	for _, try := range []string{"the retry", "a repeat of a recorded callback"} {
		answered := postSendGrid(t, env, body)

		require.Equal(t, http.StatusOK, answered.Code, try)
		bounced, suppressed = bouncedAndSuppressed(t, env, recipients)
		assert.Equal(t, all, bounced, try)
		assert.Equal(t, all, suppressed, try)
	}
}

func TestAPartThatFailsDoesNotHoldBackThePartsAfterIt(t *testing.T) {
	env := setupHooks(t)
	recipients := factRecipients(bouncesOfThreeParts)
	failBounceOf(env, recipients[0])

	failed := postSendGrid(t, env, bounces(recipients))

	require.Equal(t, http.StatusInternalServerError, failed.Code)
	kept := slices.Sorted(slices.Values(recipients[500:]))
	bounced, suppressed := bouncedAndSuppressed(t, env, recipients)
	assert.Equal(t, kept, bounced)
	assert.Equal(t, kept, suppressed)
}
