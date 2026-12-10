// Package applink builds the links the Instance hands out from the routes they lead to: an
// Endpoint the server registers on a ServeMux (the link surface, the hooks, OAuth), and the
// generated links of the /site and /api operations (sitelinks, apilinks) and of the app's pages
// (pagelinks). A Link is a path with its query and fragment, each parameter escaped as one path
// segment; On makes it absolute on an origin. No caller joins a URL by hand.
package applink

import (
	"net/url"
	"strings"

	"github.com/getsphericon/sphericon/internal/kernel/origin"
)

// Link is a path of the Instance with its query and fragment: String is the relative link, and On the absolute
// one.
type Link struct {
	// path is the path as a link writes it: the prefix or the pattern as written, each parameter
	// escaped as one path segment.
	path     string
	query    url.Values
	fragment string
}

// At is the link of a path: prefix as written (a constant of paths), then each segment escaped as
// one path segment.
func At(prefix string, segments ...string) Link {
	var path strings.Builder
	path.WriteString(strings.TrimSuffix(prefix, "/"))
	for _, s := range segments {
		path.WriteString("/" + url.PathEscape(s))
	}
	return Link{path: path.String()}
}

// With is l with the parameters of q added to its query.
func (l Link) With(q url.Values) Link {
	merged := url.Values{}
	for k, vs := range l.query {
		merged[k] = append(merged[k], vs...)
	}
	for k, vs := range q {
		merged[k] = append(merged[k], vs...)
	}
	l.query = merged
	return l
}

// WithFragment sets a browser-only fragment, which is never sent with the HTTP request.
func (l Link) WithFragment(fragment string) Link {
	l.fragment = fragment
	return l
}

// String is the relative link: the path, query and fragment.
func (l Link) String() string {
	suffix := url.URL{RawQuery: l.query.Encode(), Fragment: l.fragment}
	return l.path + suffix.String()
}

// On is the absolute link on o; on no origin (empty) it is the relative link. An Origin is a scheme
// and a host with no path, so the link follows it as written.
func (l Link) On(o origin.Origin) string { return o.String() + l.String() }
