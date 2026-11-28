// Package origin is a public origin of the Instance, such as https://app.example.com: the scheme
// and host a link, a cookie or a redirect is built on. It is read once, where the configuration is
// loaded, so a module that takes an Origin appends a path to it and parses nothing.
package origin

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
)

// Origin is an http or https scheme and a host, with an optional port, in lower case and with no
// path, query, fragment or trailing slash. Empty is none. Parse and UnmarshalText make one; a
// literal is trusted to be in that form.
type Origin string

// Parse reads raw as an origin. A lone trailing slash is dropped; a path, a query, a fragment or a
// user name is an error.
func Parse(raw string) (Origin, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	switch {
	case err != nil:
		return "", err
	case u.Scheme != "http" && u.Scheme != "https":
		return "", errors.New("the scheme must be http or https")
	case u.Hostname() == "":
		return "", errors.New("the host is missing")
	case u.User != nil:
		return "", errors.New("it must not carry a user name or password")
	case (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "":
		return "", errors.New("it must have no path, query or fragment")
	}
	return Origin(strings.ToLower(u.Scheme) + "://" + strings.ToLower(u.Host)), nil
}

// UnmarshalText reads a variable that holds an origin, such as https://app.example.com.
func (o *Origin) UnmarshalText(text []byte) error {
	parsed, err := Parse(string(text))
	if err != nil {
		return fmt.Errorf("%q is not an origin such as https://app.example.com: %w", text, err)
	}
	*o = parsed
	return nil
}

// String is the origin as a link starts with it.
func (o Origin) String() string { return string(o) }

// Host is the origin's host name, without the port or a trailing dot; empty for none.
func (o Origin) Host() string {
	_, hostport, ok := strings.Cut(string(o), "://")
	if !ok {
		return ""
	}
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		hostport = h
	}
	return strings.TrimSuffix(strings.Trim(hostport, "[]"), ".")
}

// Secure reports whether the origin is https.
func (o Origin) Secure() bool { return strings.HasPrefix(string(o), "https://") }
