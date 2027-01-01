package hooks_test

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// What holds for the hook whichever adapter reads the request: a failure of ours is a 5xx that
// records nothing, a body over the cap is refused unread, and a request that yields more facts than
// the limit is refused whole.

// factRecipients are the addresses of an event of n recipients.
func factRecipients(n int) []string {
	return lo.Times(n, func(i int) string { return "r" + strconv.Itoa(i) + "@limit.example.com" })
}

// facts is a SendGrid callback of n deliveries: a Provider that reports many messages in one request.
// A delivery is the lightest fact to record, so the limit is what the test meets, not the time limit.
func facts(n int) string {
	events := lo.Map(factRecipients(n), func(address string, i int) map[string]any {
		id := strconv.Itoa(i)
		return map[string]any{"sg_event_id": "sg-" + id, "email": address, "smtp-id": "<m" + id + "@umbrella.test>", "event": "delivered"}
	})
	return wireJSON(events)
}

func TestAStoreFailureAnswers5xxAndRecordsNothing(t *testing.T) {
	env := setupHooks(t)
	env.RefuseEventWrites(t)

	published := postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingIngestKey, "hook", "pw", sesEvent("Bounce", "e1", bounceExtra))

	assert.Equal(t, http.StatusInternalServerError, published.Code)
	queued := env.QueuedEvents(t, deliveryNames...)
	assert.Empty(t, queued)
	addressSuppressed := suppressed(t, env, fixtures.ContactAliceEmail)
	assert.False(t, addressSuppressed)
}

func TestABodyOverTheCapIsRefusedUnreadByEveryKindOfAdapter(t *testing.T) {
	for _, tc := range []struct {
		name string
		post func(t *testing.T, env *testhelper.TestEnv, body string) *httptest.ResponseRecorder
	}{
		{"event publishing", func(t *testing.T, env *testhelper.TestEnv, body string) *httptest.ResponseRecorder {
			t.Helper()
			return postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingIngestKey, "hook", "pw", body)
		}},
		{"sns", func(t *testing.T, env *testhelper.TestEnv, body string) *httptest.ResponseRecorder {
			t.Helper()
			return postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, body)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := setupHooks(t)
			big := strings.Repeat("x", inboundfacts.MaxBodyBytes+1)

			rec := tc.post(t, env, big)

			assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code)
			queued := env.QueuedEvents(t, deliveryNames...)
			assert.Empty(t, queued)
		})
	}
}

func TestARequestOfMoreFactsThanTheLimitIsRefusedWholeAndOneAtTheLimitIsTaken(t *testing.T) {
	t.Run("at the limit", func(t *testing.T) {
		env := setupHooks(t)

		rec := postSendGrid(t, env, facts(inboundfacts.MaxFacts))

		assert.Equal(t, http.StatusOK, rec.Code)
		want := factRecipients(inboundfacts.MaxFacts)
		recorded := lo.FilterMap(env.StoredEvents(t, systemevent.MessageDelivered), func(e *ent.Event, _ int) (string, bool) {
			email := lo.FromPtr(e.Email).String()
			return email, strings.HasSuffix(email, "@limit.example.com")
		})
		slices.Sort(want)
		slices.Sort(recorded)
		assert.Equal(t, want, recorded, "each recipient's delivery is recorded once")
	})
	t.Run("over the limit", func(t *testing.T) {
		env := setupHooks(t)

		rec := postSendGrid(t, env, facts(inboundfacts.MaxFacts+1))

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
		recorded := env.QueuedEvents(t, deliveryNames...)
		assert.Empty(t, recorded)
	})
}
