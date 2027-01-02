package testhelper

import (
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

// BlogPost is an item of a Blog's feed.
type BlogPost struct {
	// ID is the item's id in the feed; the fixture series have seen the one of id SeenPost.
	ID    string `xml:"guid"`
	Title string `xml:"title"`
	Link  string `xml:"link"`
	// Summary is the item's description, which a feed gives as HTML.
	Summary string `xml:"description"`
}

// SeenPost is the id of the item that every fixture series has seen in the feed it names.
const SeenPost = "seen"

// Blog is a site whose RSS feed a Broadcast series reads (ADR 0135): a test gives its URL to
// WithWebhookReceiver, and every feed a series names is read from it, the newest post first.
type Blog struct {
	*httptest.Server

	mu    sync.Mutex
	posts []BlogPost
	down  bool
	// reading is what happens while the next reader waits for its answer.
	reading func()
}

// NewBlog serves a feed that holds the post the fixture series have seen.
func NewBlog(t *testing.T) *Blog {
	t.Helper()
	b := &Blog{posts: []BlogPost{{ID: SeenPost, Title: "Seen before", Link: "https://blog.example.com/seen"}}}
	b.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		b.mu.Lock()
		down, reading := b.down, b.reading
		b.reading = nil
		b.mu.Unlock()
		if reading != nil {
			reading()
		}
		b.mu.Lock()
		defer b.mu.Unlock()
		if down {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		type channel struct {
			Posts []BlogPost `xml:"item"`
		}
		assert.NoError(t, xml.NewEncoder(w).Encode(struct {
			XMLName xml.Name `xml:"rss"`
			Version string   `xml:"version,attr"`
			Channel channel  `xml:"channel"`
		}{Version: "2.0", Channel: channel{Posts: b.posts}}))
	}))
	t.Cleanup(b.Close)
	return b
}

// Post publishes posts of the ids, the last of them the newest, each titled `Post <id>`.
func (b *Blog) Post(ids ...string) {
	b.Publish(lo.Map(ids, func(id string, _ int) BlogPost {
		return BlogPost{ID: id, Title: "Post " + id, Link: "https://blog.example.com/" + id}
	})...)
}

// Publish adds the posts to the feed, the last of them the newest.
func (b *Blog) Publish(posts ...BlogPost) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, p := range posts {
		b.posts = slices.Insert(b.posts, 0, p)
	}
}

// WhileRead runs event once, while the next reader of the feed waits for its answer. The reader gets the
// feed down or up as it was before the event.
func (b *Blog) WhileRead(event func()) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.reading = event
}

// SetDown makes the feed unreadable, or readable again.
func (b *Blog) SetDown(down bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.down = down
}
