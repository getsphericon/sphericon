package hooks_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
)

// What holds for the hook whichever adapter reads the request: a failure of ours is a 5xx that
// records nothing, a body over the cap is refused unread, and a request that yields more facts than
// the limit is refused whole.

// factRecipients are the addresses of an event of n recipients.
func factRecipients(n int) []string {
	return lo.Times(n, func(i int) string { return "r" + strconv.Itoa(i) + "@example.com" })
}

// facts is a SendGrid callback of n deliveries: a Provider that reports many messages in one request.
// A delivery is the lightest fact to record, so the limit is what the test meets, not the time limit.
func facts(n int) string {
	events := lo.Map(factRecipients(n), func(address string, i int) string {
		id := strconv.Itoa(i)
		return `{"sg_event_id":"sg-` + id + `","email":"` + address + `","smtp-id":"<m` + id + `@umbrella.test>","event":"delivered"}`
	})
	return "[" + strings.Join(events, ",") + "]"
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
	env := setupHooks(t)
	big := strings.Repeat("x", inboundfacts.MaxBodyBytes+1)

	published := postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingIngestKey, "hook", "pw", big)
	sns := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, big)

	assert.Equal(t, http.StatusRequestEntityTooLarge, published.Code)
	assert.Equal(t, http.StatusRequestEntityTooLarge, sns.Code)
	queued := env.QueuedEvents(t, deliveryNames...)
	assert.Empty(t, queued)
}

func TestARequestOfMoreFactsThanTheLimitIsRefusedWholeAndOneAtTheLimitIsTaken(t *testing.T) {
	t.Run("at the limit", func(t *testing.T) {
		env := setupHooks(t)

		rec := postSendGrid(t, env, facts(inboundfacts.MaxFacts))

		assert.Equal(t, http.StatusOK, rec.Code)
		// raw sql: the queue's reader in testhelper stops at 1000 jobs, short of the limit.
		var recorded int
		require.NoError(t, env.SQLDB.QueryRowContext(t.Context(),
			`SELECT count(DISTINCT substring(args::text FROM 'r[0-9]+@example[.]com')) FROM river_job`).Scan(&recorded))
		assert.Equal(t, inboundfacts.MaxFacts, recorded)
	})
	t.Run("over the limit", func(t *testing.T) {
		env := setupHooks(t)

		rec := postSendGrid(t, env, facts(inboundfacts.MaxFacts+1))

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
		recorded := env.QueuedEvents(t, deliveryNames...)
		assert.Empty(t, recorded)
	})
}
