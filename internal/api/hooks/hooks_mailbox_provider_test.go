package hooks_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// newDomainRecipient is at a domain no fixture names, whose mail Google hosts in the test's DNS.
const newDomainRecipient = "pat@brand-new.test"

// acmeEventsTo is the ids of Acme's Events to address that where selects.
func acmeEventsTo(t *testing.T, env *testhelper.TestEnv, address string, where predicate.Event) []int64 {
	t.Helper()
	ids, err := scoped.New(env.DB, fixtures.AcmeID).Event().Query().Where(event.Email(emailaddress.Address(address)), where).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// The Ingest hook records a delivery without asking DNS who hosts its domain (ADR 0185): the
// delivery is at no Mailbox provider until the hourly lookup job has run, and at Google's after.
func TestADeliveryToANewDomainIsAtNoProviderUntilTheLookupJobRuns(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return hookClock }),
		testhelper.WithMailResolver(testhelper.NewMailExchangers(map[string]string{"brand-new.test": "aspmx.l.google.com"})))
	body := sesEvent("Delivery", "evt_1", map[string]any{"delivery": map[string]any{"recipients": []string{newDomainRecipient}}})

	rec := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, body)
	require.Equal(t, http.StatusOK, rec.Code)
	delivered := acmeEventsTo(t, env, newDomainRecipient, event.Action(systemevent.MessageDelivered))
	before := acmeEventsTo(t, env, newDomainRecipient, mailboxproviders.NotLookedUp())
	env.EnqueueJob(t, jobs.LookUpRecipientDomainsArgs{})
	env.PerformEnqueuedJobs(t, jobs.LookUpRecipientDomainsArgs{})
	after := acmeEventsTo(t, env, newDomainRecipient, mailboxproviders.AtProvider(mailboxproviders.Gmail))

	require.NotEmpty(t, delivered)
	assert.Equal(t, delivered, before)
	assert.Equal(t, delivered, after)
}
