package needsattentionreport_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
	"github.com/getsphericon/sphericon/internal/vocabulary/mailboxprovider"
)

const rejectionDay = 51 // Vandelay: 24 Sender rejections of 30 sent at Gmail, 2 of 10 at Yahoo

// A Mailbox provider that rejects a Sending domain's mail is a degraded item about the domain
// (ADR 0267), with the rejections, the provider, the most frequent code and its latest answer. Where
// the limits fall, and what counts as a rejection, is the reputation module's and the hook tests'.
// Fixtures: Gmail rejected 24 of the 30 mails Vandelay sent there, Yahoo 2 of 10, a Test send's
// rejection at Gmail is no one's.
func TestAProviderRejectingASendingDomainIsADegradedItemAboutIt(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(daysAgo(rejectionDay)))

	items := itemsOf(t, env, fixtures.VandelayID)

	item, ok := itemAbout(items, needsattentionreport.KindMailboxProviderRejectsSendingDomain, fixtures.SendingDomainVandelayID)
	require.True(t, ok)
	assert.Equal(t, needsattentionreport.SeverityDegraded, item.Severity)
	assert.Equal(t, &needsattentionreport.Subject{Type: needsattentionreport.ObjectSendingDomain, ID: fixtures.SendingDomainVandelayID, Name: fixtures.SendingDomainVandelayDomain}, item.Subject)
	assert.Equal(t, 24, item.Count)
	require.NotNil(t, item.MailboxProvider)
	assert.Equal(t, mailboxprovider.Gmail, *item.MailboxProvider)
	require.NotNil(t, item.StatusCode)
	assert.Equal(t, "5.7.26", *item.StatusCode)
	require.NotNil(t, item.ProviderAnswer)
	assert.Equal(t, "550 5.7.1 policy 44063", *item.ProviderAnswer)
	assert.Nil(t, item.Since, "the window does not say when the rejections began")
	atProviders := lo.CountBy(items, func(i needsattentionreport.Item) bool {
		return i.Kind == needsattentionreport.KindMailboxProviderRejectsSendingDomain
	})
	assert.Equal(t, 1, atProviders, "Yahoo's 2 rejections are under the limit")
}

func TestAWorkspaceWithoutRejectionsHasNoSuchItem(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(daysAgo(rejectionDay)))

	items := itemsOf(t, env, fixtures.AcmeID)

	assert.NotContains(t, kinds(items), needsattentionreport.KindMailboxProviderRejectsSendingDomain)
}
