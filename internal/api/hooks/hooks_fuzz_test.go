package hooks_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

// Whatever body is posted to the hook of an Integration, with none of the credentials its adapter
// verifies, is refused as a client's mistake: never a panic (which the server answers as a 5xx) and
// never a 2xx, which would say an unverified request was taken. One key per adapter the hook reads.
func FuzzAnUnverifiedBodyIsNeverTaken(f *testing.F) {
	keys := []string{
		fixtures.IntegrationAcmeSesIngestKey,                // ses, SNS form
		fixtures.IntegrationAcmeSesEventPublishingIngestKey, // ses, event-publishing form
		fixtures.IntegrationAcmePostmarkIngestKey,           // postmark
		fixtures.IntegrationAcmeMailgunIngestKey,            // mailgun
		fixtures.IntegrationAcmeGenericAIngestKey,           // generic
		fixtures.IntegrationAcmeSmsIngestKey,                // sms
		fixtures.IntegrationAcmeTelegramIngestKey,           // telegram
	}
	seeds := []string{
		"", "{}", "[]", "null", "nope", `{"Type":"Notification","Message":"{}"}`,
		sesEvent("Bounce", "e1", bounceExtra),
		`{"RecordType":"Bounce","ID":1,"Type":"HardBounce","Email":"a@example.com"}`,
		`{"signature":{"token":"t","timestamp":"1","signature":"s"},"event-data":{}}`,
		`[{"id":"evt_1","destination":"a@example.com","kind":"bounce","hard":true}]`,
		`{"url":"https://example.com","reply":{"smsUpdates":{"updates":[{"eventId":"1","text":"STOP"}]}}}`,
		`{"update_id":1,"message":{"message_id":1,"chat":{"id":42,"type":"private"},"from":{"id":42},"text":"/stop"}}`,
	}
	for adapter := range keys {
		for _, seed := range seeds {
			f.Add(uint(adapter), seed)
		}
	}
	f.Fuzz(func(t *testing.T, adapter uint, body string) {
		env := setupHooks(t)
		key := keys[adapter%uint(len(keys))]
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, paths.HookEndpoint.Link(key).String(), strings.NewReader(body))

		rec := env.Serve(req)

		assert.GreaterOrEqual(t, rec.Code, http.StatusBadRequest, key)
		assert.Less(t, rec.Code, http.StatusInternalServerError, key)
	})
}
