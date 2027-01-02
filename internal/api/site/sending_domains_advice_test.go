package site_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// adviceEnv is a test environment whose mail.acme.com carried more than 50,000 marketing and one
// Transactional send in 30 days, as the clock at `after` the fixtures' load counts them (the
// sending-domain-volume dataset of fixtures/outbound_messages.yml).
func adviceEnv(t *testing.T, after time.Duration) *testhelper.TestEnv {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now), testhelper.WithFixtureDataset("sending-domain-volume"))
	clock.Set(env.FixturesNow().Truncate(time.Second).Add(after))
	return env
}

// A domain that sent more than 50,000 emails in 30 days, both marketing and Transactional ones, gets
// the advice to separate them (ADR 0280).
func TestSiteSendingDomainRecommendsSeparateMarketingDomain(t *testing.T) {
	for name, tc := range map[string]struct {
		after time.Duration
		want  bool
	}{
		"49,999 sends of both kinds":                               {-2 * time.Hour, false},
		"exactly 50,000 sends":                                     {-time.Hour, false},
		"50,001 sends of both kinds":                               {0, true},
		"the Transactional send aged out, marketing stays over it": {time.Second, false},
	} {
		t.Run(name, func(t *testing.T) {
			env := adviceEnv(t, tc.after)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteSendingDomainsGetParams{WorkspaceID: eid(fixtures.AcmeID), SendingDomainID: eid(fixtures.SendingDomainVerifiedID)}

			domain, err := john.SiteSendingDomainsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, domain.RecommendSeparateMarketingDomain)
		})
	}
}

// A Delivery notice of a counted send adds nothing to the count: it stays at exactly 50,000.
func TestSiteSendingDomainAdviceDoesNotCountADeliveryNotice(t *testing.T) {
	env := adviceEnv(t, -time.Hour)
	body := testhelper.Document(t, map[string]any{
		"RecordType": "Delivery", "MessageStream": "outbound", "MessageID": "mailstream-transactional", "Recipient": fixtures.ContactAliceEmail,
	})
	notice := httptest.NewRequestWithContext(t.Context(), http.MethodPost, paths.HookEndpoint.Link(fixtures.IntegrationAcmePostmarkIngestKey).String(), strings.NewReader(body))
	notice.SetBasicAuth("postmark-user", "postmark-test-token-"+"0123456789")

	accepted := env.Serve(notice)

	require.Equal(t, http.StatusOK, accepted.Code)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	detail, err := testhelper.Module[*sendingdomains.Module](env).GetDetail(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fixtures.SendingDomainVerifiedID)
	require.NoError(t, err)
	assert.False(t, detail.RecommendSeparateMarketingDomain)
}

// The advice is no item that Needs attention.
func TestSiteSendingDomainAdviceIsNotWhatNeedsAttention(t *testing.T) {
	env := adviceEnv(t, 0)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAttentionGetParams{WorkspaceID: eid(fixtures.AcmeID)}

	report, err := john.SiteAttentionGet(t.Context(), params)

	require.NoError(t, err)
	named := lo.Map(report.Items, func(item siteapi.SiteAttentionItem, _ int) string {
		return testhelper.AttentionSubjectOf(&item.Subject.Value).Name
	})
	assert.NotContains(t, named, fixtures.SendingDomainVerifiedDomain)
}

// The advice refuses no send: a Broadcast goes out from the domain that carries it.
func TestSiteSendingDomainAdviceHoldsNoBroadcast(t *testing.T) {
	env := adviceEnv(t, 0)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftOnSesID)}
	form := &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, fixtures.BroadcastDraftOnSesID))}

	_, err := john.SiteBroadcastsSend(t.Context(), form, params)

	require.NoError(t, err)
	env.DeliverQueuedBroadcasts(t)
	recipients := testhelper.MailRecipients(env.CustomerMail.Messages())
	assert.Contains(t, recipients, fixtures.ContactAliceEmail)
	stored, err := env.Unscoped.Broadcast.Get(t.Context(), fixtures.BroadcastDraftOnSesID)
	require.NoError(t, err)
	assert.Equal(t, sendstate.Sent, stored.SendState)
}
