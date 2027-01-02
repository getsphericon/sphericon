package series_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The text of a feed was written by a stranger: in the subject, the body and the text part of an issue a
// merge tag or markup of it is text, a script is gone, and its links and pictures stand as the feed has
// them.
func TestTheTextOfAFeedReachesTheMessageAsText(t *testing.T) {
	w := newWorld(t, firstMonday)
	w.blog.Publish(testhelper.BlogPost{
		ID: "hostile", Title: "Sale &lt;script&gt;steal()&lt;/script&gt; {{ contact.email }} {% raw %}", Link: "https://blog.example.com/sale?a=1&b=2",
		Summary: `<script>steal()</script><p onclick="steal()">For {{ contact.first_name }} <a href="javascript:steal()">now</a></p>`,
	})
	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, firstMonday)
	w.finish(t, fixtures.SeriesAlmanacWeeklyID)

	messages := w.CustomerMail.Messages()
	require.NotEmpty(t, messages)
	sent := messages[0]
	assert.Equal(t, fixtures.ContactAlmanacAdaEmail, sent.To)
	assert.Equal(t, "New on the blog: Sale <script>steal()</script> {{ contact.email }} {% raw %}", sent.Subject)
	assert.Contains(t, sent.HTML, "Sale &lt;script&gt;steal()&lt;/script&gt; {{ contact.email }} {% raw %}")
	assert.Contains(t, sent.HTML, "For {{ contact.first_name }}")
	assert.NotContains(t, sent.HTML, "<script")
	assert.NotContains(t, sent.HTML, "onclick")
	assert.NotContains(t, sent.HTML, "javascript:")
	assert.Contains(t, sent.Text, "{{ contact.email }}")
	assert.NotContains(t, sent.HTML+sent.Text, "For Ada")
}

// A Test send of an issue shows the feed's items the issue went out with.
func TestATestSendOfAnIssueCarriesItsItems(t *testing.T) {
	w := newWorld(t, firstMonday)
	w.blog.Post("fresh")
	w.decideAt(t, fixtures.AlmanacID, fixtures.SeriesAlmanacWeeklyID, firstMonday)
	issue := w.latestIssue(t, fixtures.SeriesAlmanacWeeklyID)

	// test writes: the Test send of the issue is the operation under test
	_, err := testhelper.Module[*broadcasts.Module](w.TestEnv).SendEmailTest(t.Context(), w.almanac(), issue.ID, outboundmessages.EmailTestAddress{Email: "author@example.com"})

	require.NoError(t, err)
	messages := w.CustomerMail.Messages()
	require.Equal(t, []string{"author@example.com"}, testhelper.MailRecipients(messages))
	assert.Equal(t, "[Test] New on the blog: Post fresh", messages[0].Subject)
	assert.Contains(t, messages[0].HTML, "<b>Post fresh</b>")
}
