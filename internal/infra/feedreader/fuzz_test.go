package feedreader_test

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/infra/feedreader"
	"github.com/getsphericon/sphericon/internal/vocabulary/feeditem"
)

// answering is a client whose every call answers the body.
type answering []byte

func (b answering) Do(r *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(bytes.NewReader(b)), Request: r}, nil
}

// onTheWeb reports whether the address is an absolute one a browser opens, or none.
func onTheWeb(address string) bool {
	u, err := url.Parse(address)
	return address == "" || err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// What a stranger's site answers is read or refused, and every address read of it is one of the web.
func FuzzAFeedIsReadOrRefused(f *testing.F) {
	for _, seed := range []string{
		`<rss version="2.0"><channel><item><guid>a</guid><title>One</title><link>https://blog.example.com/a</link></item></channel></rss>`,
		`<feed xmlns="http://www.w3.org/2005/Atom"><entry><id>a</id><title>One</title><link href="javascript:steal()"/></entry></feed>`,
		`{"version":"https://jsonfeed.org/version/1.1","title":"Blog","items":[{"id":"a","url":"/a","title":"One","image":"data:text/html,x"}]}`,
		`<html></html>`,
		"",
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, body []byte) {
		items, err := feedreader.New(answering(body)).Read(t.Context(), "https://blog.example.com/feed.xml")

		offWeb := lo.Filter(items, func(i feeditem.Item, _ int) bool { return !onTheWeb(i.URL) || !onTheWeb(i.ImageURL) })
		assert.True(t, err == nil || items == nil, "a feed refused has nothing read")
		assert.Empty(t, offWeb)
	})
}
