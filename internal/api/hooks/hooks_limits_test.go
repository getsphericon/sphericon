package hooks_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// What holds for the hook whichever adapter reads the request: a failure of ours is a 5xx that
// records nothing, a body over the cap is refused unread, and a request that yields more facts than
// the limit is refused whole.

// factRecipients are the addresses of an event of n recipients.
func factRecipients(n int) []string {
	return lo.Times(n, func(i int) string { return "r" + strconv.Itoa(i) + "@example.com" })
}

// facts is an event-publishing Bounce of n recipients.
func facts(n int) string {
	recipients := lo.Map(factRecipients(n), func(address string, _ int) string { return `{"emailAddress":"` + address + `"}` })
	return `{"eventType":"Bounce","eventId":"many","mail":{"source":"hello@codebasics.dev"},"bounce":{"bounceType":"Permanent","bounceSubType":"General","bouncedRecipients":[` + strings.Join(recipients, ",") + `]}}`
}

func TestAStoreFailureAnswers5xxAndRecordsNothing(t *testing.T) {
	env := setupHooks(t)
	env.RefuseEventWrites(t)

	generic := signedPost(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, "msg_1", failureBody("evt_1", fixtures.ContactAliceEmail, true))
	published := postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingIngestKey, "hook", "pw", sesEvent("Bounce", "e1", bounceExtra))

	assert.Equal(t, http.StatusInternalServerError, generic.Code)
	assert.Equal(t, http.StatusInternalServerError, published.Code)
	queued := env.QueuedEvents(t, deliveryNames...)
	assert.Empty(t, queued)
	addressSuppressed := suppressed(t, env, fixtures.ContactAliceEmail)
	assert.False(t, addressSuppressed)
}

func TestABodyOverTheCapIsRefusedUnreadByEveryKindOfAdapter(t *testing.T) {
	env := setupHooks(t)
	big := strings.Repeat("x", inbound.MaxBodyBytes+1)

	generic := signedPost(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, "msg_1", big)
	published := postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingIngestKey, "hook", "pw", big)
	sns := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, big)

	assert.Equal(t, http.StatusRequestEntityTooLarge, generic.Code)
	assert.Equal(t, http.StatusRequestEntityTooLarge, published.Code)
	assert.Equal(t, http.StatusRequestEntityTooLarge, sns.Code)
	queued := env.QueuedEvents(t, deliveryNames...)
	assert.Empty(t, queued)
}

func TestARequestOfMoreFactsThanTheLimitIsRefusedWholeAndOneAtTheLimitIsTaken(t *testing.T) {
	key := fixtures.IntegrationAcmeSesEventPublishingIngestKey
	t.Run("at the limit", func(t *testing.T) {
		env := setupHooks(t)

		rec := postEvent(t, env, key, "hook", "pw", facts(inbound.MaxFacts))

		assert.Equal(t, http.StatusOK, rec.Code)
		recorded := testhelper.Queued[*sendingevents.EmailDelivery](t, env, deliveryNames...)
		recipients := lo.Map(recorded, func(e *sendingevents.EmailDelivery, _ int) string { return e.Email })
		assert.ElementsMatch(t, factRecipients(inbound.MaxFacts), recipients)
	})
	t.Run("over the limit", func(t *testing.T) {
		env := setupHooks(t)

		rec := postEvent(t, env, key, "hook", "pw", facts(inbound.MaxFacts+1))

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
		recorded := env.QueuedEvents(t, deliveryNames...)
		assert.Empty(t, recorded)
	})
}
