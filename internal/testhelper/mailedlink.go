package testhelper

import (
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/net/html"

	"github.com/getsphericon/sphericon/internal/kernel/applink"
)

// LinkTo is the first link of a message's HTML that leads to to, an endpoint of the link surface with
// an empty token (paths.UnsubscribeEndpoint.Link("")) or a page of the app (pagelinks). It reads the
// HTML as a mail client does.
func LinkTo(t *testing.T, body string, to applink.Link) *url.URL {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(body))
	require.NoError(t, err)
	var hrefs []string
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode || n.Data != "a" {
			continue
		}
		for _, attr := range n.Attr {
			if attr.Key == "href" {
				hrefs = append(hrefs, attr.Val)
			}
		}
	}
	return firstTo(t, hrefs, to)
}

// TextLinkTo is LinkTo for a message that has a text part only, as the Instance's own mail does.
func TextLinkTo(t *testing.T, text string, to applink.Link) *url.URL {
	t.Helper()
	return firstTo(t, strings.Fields(text), to)
}

// leadsTo holds for the page itself, and for any token of an endpoint, whose link ends with a slash.
func leadsTo(path, to string) bool {
	return path == to || (strings.HasSuffix(to, "/") && strings.HasPrefix(path, to))
}

func firstTo(t *testing.T, candidates []string, to applink.Link) *url.URL {
	t.Helper()
	for _, candidate := range candidates {
		u, err := url.Parse(candidate)
		if err == nil && u.IsAbs() && leadsTo(u.Path, to.String()) {
			return u
		}
	}
	require.FailNow(t, "the message has no such link", "no link to %s among %q", to, candidates)
	return nil
}
