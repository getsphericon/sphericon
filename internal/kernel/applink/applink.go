// Package applink builds the links the Instance hands out from the routes they lead to: the pages
// of the app (the SPA's routes, src/routes) a mail or a redirect sends a person to, and the
// endpoints the server registers on a ServeMux (the link surface, the hooks, OAuth). A Link is a
// path with its query, each parameter escaped as one path segment; On makes it absolute on an
// origin. No caller joins a URL by hand.
package applink

import (
	"net/url"
	"strings"

	"github.com/getsphericon/sphericon/internal/kernel/origin"
)

// Link is a path of the Instance with its query: String is the relative link, and On the absolute
// one.
type Link struct {
	// path is the path as it reads, escaped the path with each parameter escaped as one segment.
	path, escaped string
	query         url.Values
}

// At is the link of a path: prefix as written (a constant of paths), then each segment escaped as
// one path segment.
func At(prefix string, segments ...string) Link {
	var path, escaped strings.Builder
	prefix = strings.TrimSuffix(prefix, "/")
	path.WriteString(prefix)
	escaped.WriteString(prefix)
	for _, s := range segments {
		path.WriteString("/" + s)
		escaped.WriteString("/" + url.PathEscape(s))
	}
	return Link{path: path.String(), escaped: escaped.String()}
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

// String is the relative link: the escaped path and, when there is one, the query.
func (l Link) String() string {
	if len(l.query) == 0 {
		return l.escaped
	}
	return l.escaped + "?" + l.query.Encode()
}

// On is the absolute link on o; on no origin (empty) it is the relative link.
func (l Link) On(o origin.Origin) string {
	scheme, host, _ := strings.Cut(o.String(), "://")
	u := url.URL{Scheme: scheme, Host: host, Path: l.path, RawPath: l.escaped, RawQuery: l.query.Encode()}
	return u.String()
}
