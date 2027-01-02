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

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// adviceEnv is a test environment that gives the advice past floor sends, its clock at `after` the
// fixtures' load. At the load the Workspace Mailstreams has four counted sends in 30 days.
func adviceEnv(t *testing.T, floor int, after time.Duration) *testhelper.TestEnv {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now), testhelper.WithConfig(func(c *config.Config) { c.MailstreamAdviceFloor = floor }))
	clock.Set(env.FixturesNow().Truncate(time.Second).Add(after))
	return env
}

// A domain that sent more emails in 30 days than the floor, both marketing and Transactional ones, gets
// the advice to separate them (ADR 0280).
func TestSiteSendingDomainRecommendsSeparateMarketingDomain(t *testing.T) {
	for name, tc := range map[string]struct {
		floor int
		after time.Duration
		want  bool
	}{
		"as many sends of both kinds as the floor": {3, -time.Minute, false},
		"one more": {3, 0, true},
		"over the floor, but the Transactional send has aged out": {2, time.Second, false},
	} {
		t.Run(name, func(t *testing.T) {
			env := adviceEnv(t, tc.floor, tc.after)
			owner := env.SiteActor(t, fixtures.MailstreamsOwnerEmail)
			params := siteapi.SiteSendingDomainsGetParams{WorkspaceID: eid(fixtures.MailstreamsID), SendingDomainID: eid(fixtures.SendingDomainMailstreamsID)}

			domain, err := owner.SiteSendingDomainsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, domain.RecommendSeparateMarketingDomain)
		})
	}
}

// A Delivery notice of a counted send adds nothing to the count: it stays at the floor.
func TestSiteSendingDomainAdviceDoesNotCountADeliveryNotice(t *testing.T) {
	env := adviceEnv(t, 4, 0)
	body := testhelper.Document(t, map[string]any{
		"RecordType": "Delivery", "MessageStream": "outbound", "MessageID": "mailstreams-transactional", "Recipient": fixtures.ContactMailstreamsCarolEmail,
	})
	notice := httptest.NewRequestWithContext(t.Context(), http.MethodPost, paths.HookEndpoint.Link(fixtures.IntegrationMailstreamsIngestKey).String(), strings.NewReader(body))
	notice.SetBasicAuth("postmark-user", "postmark-test-token-"+"0123456789")

	accepted := env.Serve(notice)

	require.Equal(t, http.StatusOK, accepted.Code)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	detail, err := testhelper.Module[*sendingdomains.Module](env).GetDetail(t.Context(), scoped.New(env.DB, fixtures.MailstreamsID), fixtures.SendingDomainMailstreamsID)
	require.NoError(t, err)
	assert.False(t, detail.RecommendSeparateMarketingDomain)
}

// The advice is no item that Needs attention.
func TestSiteSendingDomainAdviceIsNotWhatNeedsAttention(t *testing.T) {
	env := adviceEnv(t, 3, 0)
	owner := env.SiteActor(t, fixtures.MailstreamsOwnerEmail)
	params := siteapi.SiteAttentionGetParams{WorkspaceID: eid(fixtures.MailstreamsID)}

	report, err := owner.SiteAttentionGet(t.Context(), params)

	require.NoError(t, err)
	named := lo.Map(report.Items, func(item siteapi.SiteAttentionItem, _ int) string {
		return testhelper.AttentionSubjectOf(&item.Subject.Value).Name
	})
	assert.NotContains(t, named, fixtures.SendingDomainMailstreamsDomain)
}

// The advice refuses no send: a Broadcast goes out from the domain that carries it.
func TestSiteSendingDomainAdviceHoldsNoBroadcast(t *testing.T) {
	env := adviceEnv(t, 3, 0)
	owner := env.SiteActor(t, fixtures.MailstreamsOwnerEmail)
	params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.MailstreamsID), BroadcastID: eid(fixtures.BroadcastMailstreamsDraftID)}
	form := &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, fixtures.BroadcastMailstreamsDraftID))}

	_, err := owner.SiteBroadcastsSend(t.Context(), form, params)

	require.NoError(t, err)
	env.DeliverQueuedBroadcasts(t)
	recipients := testhelper.MailRecipients(env.CustomerMail.Messages())
	assert.Contains(t, recipients, fixtures.ContactMailstreamsCarolEmail)
	stored, err := env.Unscoped.Broadcast.Get(t.Context(), fixtures.BroadcastMailstreamsDraftID)
	require.NoError(t, err)
	assert.Equal(t, sendstate.Sent, stored.SendState)
}
