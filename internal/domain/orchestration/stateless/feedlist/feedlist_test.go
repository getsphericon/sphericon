package feedlist_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/feedlist"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/feeditem"
	"github.com/getsphericon/sphericon/libs/liquid"
)

// hostile is a title that would be a merge tag and a script if a message ever read it as either.
const hostile = `{{ contact.email }} <script>alert(1)</script>`

var items = []feeditem.Item{
	{ID: "2", Title: hostile, URL: "https://blog.example.com/two?a=1&b=2", Summary: "Second", SummaryHTML: "<em>Second</em>", ImageURL: "https://blog.example.com/two.png"},
	{ID: "1", Title: "First", URL: "https://blog.example.com/one"},
}

// A title of the feed is a text of the message on every Channel: its merge tag is printed, and where the
// message is markup its tags are escaped.
func TestAHostileTitleIsTextInTheList(t *testing.T) {
	cases := []struct {
		channel channels.Channel
		render  func(string, map[string]any) (string, error)
		want    string
	}{
		{channels.Email, liquid.RenderHTML, `<img src="https://blog.example.com/two.png" alt="" style="max-width:100%;height:auto"><br>` +
			`<a href="https://blog.example.com/two?a=1&amp;b=2"><b>{{ contact.email }} &lt;script&gt;alert(1)&lt;/script&gt;</b></a><br><em>Second</em><br><br>` +
			`<a href="https://blog.example.com/one"><b>First</b></a>`},
		{channels.Telegram, liquid.RenderHTML, `<a href="https://blog.example.com/two?a=1&amp;b=2"><b>{{ contact.email }} &lt;script&gt;alert(1)&lt;/script&gt;</b></a>` +
			"\n\n" + `<a href="https://blog.example.com/one"><b>First</b></a>`},
		{channels.SMS, liquid.Render, hostile + "\nhttps://blog.example.com/two?a=1&b=2\n\nFirst\nhttps://blog.example.com/one"},
		{channels.WhatsApp, liquid.Render, hostile + " https://blog.example.com/two?a=1&b=2; First https://blog.example.com/one"},
	}
	for _, c := range cases {
		t.Run(string(c.channel), func(t *testing.T) {
			vars := feedlist.Bindings(c.channel, feedlist.Render(c.channel, items))
			vars["contact"] = map[string]any{"email": "ann@example.com"}

			got, err := c.render("{{ feed.list }}", vars)

			require.NoError(t, err)
			assert.Equal(t, c.want, got)
		})
	}
}

// An author may write the items themselves, each value escaped as a Contact's is.
func TestAnItemIsWrittenByItsOwnMergeTags(t *testing.T) {
	vars := feedlist.Bindings(channels.Telegram, feedlist.Render(channels.Telegram, items))

	got, err := liquid.RenderHTML("{{ feed.count }}: {{ feed.items.first.title }}{% for item in feed.items %} [{{ item.url }}]{% endfor %}", vars)

	require.NoError(t, err)
	assert.Equal(t, `2: {{ contact.email }} &lt;script&gt;alert(1)&lt;/script&gt; [https://blog.example.com/two?a=1&amp;b=2] [https://blog.example.com/one]`, got)
}

// An item its feed gives no date says none.
func TestAnItemWithNoDateHasNone(t *testing.T) {
	dated := feeditem.Item{ID: "3", Title: "Dated", PublishedAt: new(time.Date(2027, time.January, 4, 9, 0, 0, 0, time.UTC))}
	vars := feedlist.Bindings(channels.SMS, feedlist.Render(channels.SMS, []feeditem.Item{items[0], dated}))

	got, err := liquid.Render("{% for item in feed.items %}[{{ item.published_at }}]{% endfor %}", vars)

	require.NoError(t, err)
	assert.Equal(t, "[][2027-01-04T09:00:00Z]", got)
}
