package feedreader_test

import (
	"context"
	"errors"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/feedreader"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/feeditem"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"
)

// serve is a site on loopback that answers every request with h, and the reader permitted to reach it.
func serve(t *testing.T, h http.HandlerFunc) (*httptest.Server, *feedreader.Reader) {
	t.Helper()
	site := httptest.NewServer(h)
	t.Cleanup(site.Close)
	address, err := url.Parse(site.URL)
	require.NoError(t, err)
	allow, err := webhook.ParseAllowlist(address.Host)
	require.NoError(t, err)
	return site, feedreader.New(webhook.NewClientAllowing(2*time.Second, allow))
}

// read is the items of the document body a site serves.
func read(t *testing.T, body string) ([]feeditem.Item, error) {
	t.Helper()
	site, reader := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		_, err := w.Write([]byte(body))
		assert.NoError(t, err)
	})
	return reader.Read(t.Context(), site.URL)
}

func ids(items []feeditem.Item) []string {
	return lo.Map(items, func(i feeditem.Item, _ int) string { return i.ID })
}

// Each format gives the same items: told apart by their id, else by their link, newest first.
func TestEveryFormatOfFeedIsRead(t *testing.T) {
	published := time.Date(2027, time.January, 4, 9, 0, 0, 0, time.UTC)
	cases := []struct{ name, body string }{
		{"RSS", `<rss version="2.0"><channel><title>Blog</title>
			<item><title>Older</title><link>https://blog.example.com/old</link><pubDate>Sun, 03 Jan 2027 09:00:00 GMT</pubDate></item>
			<item><guid>tag:new</guid><title>Newer &amp; better</title><link>https://blog.example.com/new</link><description>&lt;p&gt;A &lt;b&gt;new&lt;/b&gt; one&lt;/p&gt;</description>
				<enclosure url="https://blog.example.com/new.png" type="image/png" length="1"/><pubDate>Mon, 04 Jan 2027 09:00:00 GMT</pubDate></item></channel></rss>`},
		{"Atom", `<feed xmlns="http://www.w3.org/2005/Atom"><title>Blog</title>
			<entry><id>https://blog.example.com/old</id><title>Older</title><link href="https://blog.example.com/old"/><published>2027-01-03T09:00:00Z</published></entry>
			<entry><id>tag:new</id><title>Newer &amp; better</title><link href="https://blog.example.com/new"/><summary type="html">&lt;p&gt;A &lt;b&gt;new&lt;/b&gt; one&lt;/p&gt;</summary>
				<link rel="enclosure" type="image/png" href="https://blog.example.com/new.png"/><published>2027-01-04T09:00:00Z</published></entry></feed>`},
		{"JSON Feed", `{"version":"https://jsonfeed.org/version/1.1","title":"Blog","items":[
			{"id":"https://blog.example.com/old","url":"https://blog.example.com/old","title":"Older","date_published":"2027-01-03T09:00:00Z"},
			{"id":"tag:new","url":"https://blog.example.com/new","title":"Newer & better","content_html":"<p>A <b>new</b> one</p>","image":"https://blog.example.com/new.png","date_published":"2027-01-04T09:00:00Z"}]}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			items, err := read(t, c.body)

			require.NoError(t, err)
			require.Equal(t, []string{"tag:new", "https://blog.example.com/old"}, ids(items))
			assert.Equal(t, feeditem.Item{
				ID: "tag:new", Title: "Newer & better", URL: "https://blog.example.com/new", Summary: "A new one", SummaryHTML: "A <b>new</b> one",
				ImageURL: "https://blog.example.com/new.png", PublishedAt: &published,
			}, items[0])
		})
	}
}

// A feed whose items are not all dated keeps its own order, which says what is newest.
func TestUndatedItemsKeepTheOrderOfTheFeed(t *testing.T) {
	items, err := read(t, `<rss version="2.0"><channel><item><guid>b</guid></item>
		<item><guid>a</guid><pubDate>Mon, 04 Jan 2027 09:00:00 GMT</pubDate></item></channel></rss>`)

	require.NoError(t, err)
	assert.Equal(t, []string{"b", "a"}, ids(items))
}

// An item that cannot be told from another is no item, and one written twice is one.
func TestAnItemIsKnownByItsIDOrItsLink(t *testing.T) {
	items, err := read(t, `<rss version="2.0"><channel><item><title>Nameless</title></item>
		<item><guid>a</guid><title>First</title></item><item><guid>a</guid><title>Again</title></item>
		<item><link>https://blog.example.com/b</link></item></channel></rss>`)

	require.NoError(t, err)
	assert.Equal(t, []string{"a", "https://blog.example.com/b"}, ids(items))
}

// What a stranger writes in a feed is text: a script is gone with its code, an attribute that runs code
// is dropped, and only a web address is an address.
func TestAHostileItemIsReducedToTextAndSafeMarkup(t *testing.T) {
	items, err := read(t, `{"version":"https://jsonfeed.org/version/1.1","title":"Blog","items":[{"id":"x",
		"url":"javascript:alert(1)","image":"data:image/png;base64,AAAA",
		"title":"<script>steal()</script>Hi {{ contact.email }}",
		"content_html":"<script>steal()</script><style>p{}</style><p onclick='steal()'>Read <a href='javascript:steal()'>this</a> <a href='https://a.example.com/' onmouseover='steal()'>that</a></p><iframe src='https://b.example.com'></iframe><img src='https://c.example.com/i.png' onerror='steal()'>{% assign x = 1 %}"}]}`)

	require.NoError(t, err)
	require.Equal(t, []string{"x"}, ids(items))
	assert.Equal(t, feeditem.Item{
		ID: "x", Title: "<script>steal()</script>Hi {{ contact.email }}", Summary: "Read this that {% assign x = 1 %}",
		SummaryHTML: `Read  this  <a href="https://a.example.com/">that</a>   <img src="https://c.example.com/i.png"/>{% assign x = 1 %}`,
	}, items[0])
}

// The title, the summary and `content_text` of a JSON Feed are plain text: what looks like a tag in one is
// what its author wrote.
func TestThePlainTextOfAJSONFeedKeepsItsAngleBrackets(t *testing.T) {
	cases := []struct{ name, field string }{
		{"its summary", "summary"},
		{"its text", "content_text"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			items, err := read(t, testhelper.Document(t, map[string]any{
				"version": "https://jsonfeed.org/version/1.1", "title": "Blog",
				"items": []map[string]any{{"id": "x", "title": "Use <b> & <i>", c.field: "Wrap it in <b> & </b>"}},
			}))

			require.NoError(t, err)
			require.Equal(t, []string{"x"}, ids(items))
			assert.Equal(t, feeditem.Item{
				ID: "x", Title: "Use <b> & <i>", Summary: "Wrap it in <b> & </b>", SummaryHTML: "Wrap it in &lt;b&gt; &amp; &lt;/b&gt;",
			}, items[0])
		})
	}
}

// A tag the feed leaves open ends with its item, one it closes twice closes nothing of the message, and a
// picture with no address that may be shown is none.
func TestTheMarkupOfAnItemIsWellFormed(t *testing.T) {
	cases := []struct{ name, written, want string }{
		{"a tag left open", "<b>New <i>today", "<b>New <i>today</i></b>"},
		{"a tag closed twice", "New</b></a> today", "New today"},
		{"a picture with no web address", `<img src="data:image/png;base64,AAAA" alt="chart">New`, "New"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			items, err := read(t, testhelper.Document(t, map[string]any{
				"version": "https://jsonfeed.org/version/1.1", "title": "Blog",
				"items": []map[string]any{{"id": "x", "content_html": c.written}},
			}))

			require.NoError(t, err)
			require.Equal(t, []string{"x"}, ids(items))
			assert.Equal(t, c.want, items[0].SummaryHTML)
		})
	}
}

// A long summary is cut, and is its text alone: markup cut in the middle would leave its tags open.
func TestALongSummaryIsCutToItsText(t *testing.T) {
	body := testhelper.Document(t, map[string]any{
		"version": "https://jsonfeed.org/version/1.1", "title": "Blog",
		"items": []map[string]any{{"id": "x", "content_html": "<b>a & b</b> " + strings.Repeat("word ", 400)}},
	})
	// The first 999 characters, and the ellipsis is the thousandth.
	kept := "a & b " + strings.Repeat("word ", 198) + "wor"

	items, err := read(t, body)

	require.NoError(t, err)
	require.Equal(t, []string{"x"}, ids(items))
	assert.Equal(t, kept+"…", items[0].Summary)
	assert.Equal(t, html.EscapeString(kept)+"…", items[0].SummaryHTML)
}

// An address of the feed's own site may be written without its host.
func TestARelativeAddressIsReadAgainstTheFeeds(t *testing.T) {
	site, reader := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		_, err := w.Write([]byte(`<rss version="2.0"><channel><item><guid>a</guid><link>/posts/a</link></item></channel></rss>`))
		assert.NoError(t, err)
	})

	address, err := url.Parse(site.URL)
	require.NoError(t, err)

	items, err := reader.Read(t.Context(), address.JoinPath("feeds", "rss.xml").String())

	require.NoError(t, err)
	require.Equal(t, []string{"a"}, ids(items))
	assert.Equal(t, address.JoinPath("posts", "a").String(), items[0].URL)
}

// The reader goes through the client that calls Webhooks: an address of the Instance's own network is
// never read, and a redirect, which could lead to one, is not followed.
func TestAnInternalAddressIsNotRead(t *testing.T) {
	var reached bool
	site, _ := serve(t, func(http.ResponseWriter, *http.Request) { reached = true })
	reader := feedreader.New(webhook.NewClient(2 * time.Second))
	for _, address := range []string{site.URL, strings.Replace(site.URL, "127.0.0.1", "localhost", 1), "http://169.254.169.254/latest/meta-data"} {
		_, err := reader.Read(t.Context(), address)

		require.ErrorAs(t, err, new(*feedreader.Error), address)
		failed, ok := errors.AsType[*webhook.DeliveryError](err)
		require.True(t, ok, address)
		assert.Equal(t, webhookerror.BlockedAddress, failed.Kind, address)
	}
	assert.False(t, reached)
}

func TestARedirectIsNotFollowed(t *testing.T) {
	var followed bool
	site, reader := serve(t, func(w http.ResponseWriter, r *http.Request) {
		followed = followed || r.URL.Path == "/elsewhere"
		http.Redirect(w, r, "/elsewhere", http.StatusFound)
	})

	_, err := reader.Read(t.Context(), site.URL)

	require.ErrorAs(t, err, new(*feedreader.Error))
	assert.False(t, followed)
}

// What answers with no feed, too much of one, an error or not in time is unreadable, each an Error.
func TestAnUnreadableFeedIsAnError(t *testing.T) {
	cases := []struct {
		name   string
		answer http.HandlerFunc
		want   error
	}{
		{"a page", func(w http.ResponseWriter, _ *http.Request) {
			_, err := w.Write([]byte("<!DOCTYPE html><html><body>Hello</body></html>"))
			assert.NoError(t, err)
		}, feedreader.ErrNotAFeed},
		{"too long", func(w http.ResponseWriter, _ *http.Request) {
			// The reader hangs up once it has read its limit, so the write may fail.
			if _, err := w.Write(make([]byte, feedreader.MaxBytes+1)); err != nil {
				return
			}
		}, webhook.ErrTooLarge},
		{"more items than a series can remember", func(w http.ResponseWriter, _ *http.Request) {
			_, err := w.Write([]byte(`<rss version="2.0"><channel>` + strings.Repeat("<item/>", feedreader.MaxItems+1) + `</channel></rss>`))
			assert.NoError(t, err)
		}, feedreader.ErrTooManyItems},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			site, reader := serve(t, c.answer)

			_, err := reader.Read(t.Context(), site.URL)

			require.ErrorAs(t, err, new(*feedreader.Error))
			require.ErrorIs(t, err, c.want)
		})
	}
	t.Run("an error", func(t *testing.T) {
		site, reader := serve(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) })

		_, err := reader.Read(t.Context(), site.URL)

		require.ErrorAs(t, err, new(*feedreader.Error))
	})
	t.Run("no answer in time", func(t *testing.T) {
		site, _ := serve(t, func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
		address, err := url.Parse(site.URL)
		require.NoError(t, err)
		allow, err := webhook.ParseAllowlist(address.Host)
		require.NoError(t, err)

		_, err = feedreader.New(webhook.NewClientAllowing(50*time.Millisecond, allow)).Read(t.Context(), site.URL)

		require.ErrorAs(t, err, new(*feedreader.Error))
	})
}

// A read the caller gave up says nothing of the feed.
func TestAnInterruptedReadIsNotAnUnreadableFeed(t *testing.T) {
	site, reader := serve(t, func(http.ResponseWriter, *http.Request) {})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := reader.Read(ctx, site.URL)

	require.ErrorIs(t, err, context.Canceled)
	assert.NotErrorAs(t, err, new(*feedreader.Error))
}
