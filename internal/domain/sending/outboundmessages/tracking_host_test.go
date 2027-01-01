package outboundmessages_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/sendingdomain"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
)

const linkHTML = `<p><a href="https://example.com/offer">Offer</a></p>`

// readers are a Contact with a verified address of each Workspace that sends here (ADR 0428).
var readers = map[int64]string{
	fixtures.UmbrellaID:   fixtures.ContactUmbrellaReaderEmail,
	fixtures.BrightpathID: fixtures.BrightpathContactSofiaEmail,
}

// sendFrom sends one tracked marketing message of the Workspace from its Sending domain to its reader and
// returns it as built.
func sendFrom(t *testing.T, env *testhelper.TestEnv, m *outboundmessages.Module, ws int64, key, domain string) messaging.EmailMessage {
	t.Helper()
	// test writes: Send is the operation under test: every caller asserts the tracking host of the message it sends
	res, err := m.Send(t.Context(), scoped.New(env.DB, ws), outboundmessages.Request{
		Ref:         broadcastIn(t, ws),
		Key:         key,
		Destination: readers[ws],
		Content:     outboundmessages.EmailContent{Subject: "News", Body: linkHTML, FromEmail: addr("news@" + domain)},
		Track:       true,
	})
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, res.Outcome)
	msgs := env.CustomerMail.Messages()
	return msgs[len(msgs)-1]
}

func tracked(env *testhelper.TestEnv, domains *trackingdomains.Module) *outboundmessages.Module {
	return outboundmessages.New(
		outboundmessages.NewRouting(senders{sender: env.CustomerMail}, nil, nil, testhelper.Module[*integrations.Module](env), testhelper.Module[*sendingdomains.Module](env), testhelper.Module[*integrations.Standing](env)),
		outboundmessages.NewLinks(messagetoken.New(env.Cipher, "test-secret", "http://local", time.Now), domains, testhelper.Module[*integrations.StartLinks](env)),
		outboundmessages.NewClaims(env.Bus, testhelper.Module[*frequencycap.Module](env), testhelper.Module[*providerlimit.Module](env), outboundmessages.Config{}, time.Now),
		testhelper.Module[*outboundmessages.Recipients](env),
		outboundmessages.NewTestDelivery(nil, nil, testhelper.Module[*users.Module](env), time.Now),
		testhelper.Module[*outboundmessages.WorkspacePolicy](env),
	)
}

// trackingDomains is the Instance's Tracking domains, which the test
// profile offers.
func trackingDomains(env *testhelper.TestEnv) *trackingdomains.Module {
	return testhelper.Module[*trackingdomains.Module](env)
}

// noTrackingDomains is the Tracking domains of an Instance that offers none.
func noTrackingDomains(env *testhelper.TestEnv) *trackingdomains.Module {
	return trackingdomains.New(env.Unscoped, env.Bus, trackingdomains.Config{Now: time.Now})
}

// Every link of a Workspace whose current Tracking domain serves is on it, whatever the
// From domain (ADR 0071).
func TestServingTrackingDomainCarriesEveryLink(t *testing.T) {
	env := testhelper.Setup(t)
	msg := sendFrom(t, env, tracked(env, trackingDomains(env)), fixtures.UmbrellaID, "th:serving", fixtures.SendingDomainUmbrellaDomain)

	host := "https://" + fixtures.TrackingDomainServingHost
	assert.Contains(t, msg.HTML, paths.ClickEndpoint.Link("").On(origin.Origin(host)), "click link")
	assert.Contains(t, msg.HTML, paths.OpenEndpoint.Link("").On(origin.Origin(host)), "open pixel")
	assert.Contains(t, msg.HTML, paths.UnsubscribeEndpoint.Link("").On(origin.Origin(host)), "unsubscribe footer")
	assert.NotContains(t, msg.HTML, "http://local")
	assert.Contains(t, msg.ListUnsubscribeURL, paths.UnsubscribeEndpoint.Link("").On(origin.Origin(host)))
}

func TestNonServingOrDisabledTrackingUsesInstanceHost(t *testing.T) {
	env := testhelper.Setup(t)
	cases := []struct {
		name    string
		ws      int64
		domains *trackingdomains.Module
	}{
		{"dns verified", fixtures.BrightpathID, trackingDomains(env)},
		{"feature off", fixtures.UmbrellaID, noTrackingDomains(env)},
	}
	for _, c := range cases {
		domain, err := env.Unscoped.SendingDomain.Query().Where(sendingdomain.WorkspaceID(c.ws), sendingdomains.Verified()).First(t.Context())
		require.NoError(t, err, c.name)
		msg := sendFrom(t, env, tracked(env, c.domains), c.ws, "th:"+c.name, domain.Domain)
		assert.Contains(t, msg.HTML, "http://local/e/c/", c.name)
		assert.Contains(t, msg.HTML, "http://local/e/o/", c.name)
		assert.Contains(t, msg.HTML, "http://local/e/u/", c.name)
		assert.Contains(t, msg.ListUnsubscribeURL, "http://local/e/u/", c.name)
	}
}

// A tracking host that cannot be read says nothing about the message: the send is retried, not recorded
// as Failed for good.
func TestTrackingHostLookupErrorIsRetriedNotFailed(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := tracked(env, trackingDomains(env))
	scope := scoped.New(env.DB, fixtures.UmbrellaID)
	lookup := errors.New("connection reset")

	// The host lookup is the last Tracking domain query of a tracked send: count them on a first
	// send, then fail that last one.
	var count, failAt int
	env.Unscoped.TrackingDomain.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			count++
			if count == failAt {
				return nil, lookup
			}
			return next.Query(ctx, q)
		})
	}))
	send := func(key string) (outboundmessages.Result, error) {
		return m.Send(ctx, scope, outboundmessages.Request{
			Ref:         broadcastIn(t, fixtures.UmbrellaID),
			Key:         key,
			Destination: fixtures.ContactUmbrellaReaderEmail,
			Content:     outboundmessages.EmailContent{Subject: "News", Body: linkHTML, FromEmail: "news@" + fixtures.SendingDomainUmbrellaDomain},
			Track:       true,
		})
	}
	first, err := send("th:count")
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, first.Outcome)
	failAt, count = count, 0

	res, err := send("th:lookup")
	require.ErrorIs(t, err, lookup)
	require.ErrorContains(t, err, "tracking host", "it is the host lookup that failed")
	assert.NotEqual(t, outboundmessages.Failed, res.Outcome)
	row := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.IdempotencyKeyContains("th:lookup")).OnlyX(ctx)
	assert.Equal(t, deliverystate.Pending, row.DeliveryState, "the claim stays open for the retry")

	failAt = 0
	retried, err := send("th:lookup")
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, retried.Outcome)
	sent := env.CustomerMail.Messages()
	assert.Equal(t, []int64{first.MessageID, retried.MessageID}, outboundIDs(sent))
}
