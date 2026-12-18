package onsiteformdef

import (
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/net/idna"
)

var numericLabel = regexp.MustCompile(`(?i)^(?:[0-9]+|0x[0-9a-f]*)$`)

// targetHost verifies an HTTP destination and returns the hostname the browser reaches.
func targetHost(raw string) string {
	if strings.ContainsAny(raw, `\<>{}`) || strings.ContainsFunc(raw, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	}) {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	if port := u.Port(); port != "" {
		if _, err := strconv.ParseUint(port, 10, 16); err != nil {
			return ""
		}
	}
	hostname := u.Hostname()
	if address, err := netip.ParseAddr(hostname); err == nil {
		if address.Zone() != "" || hostname != address.String() {
			return ""
		}
		if address.Is6() {
			return "[" + hostname + "]"
		}
		return hostname
	}
	if strings.HasPrefix(u.Host, "[") {
		return ""
	}
	host, err := idna.Lookup.ToASCII(hostname)
	if err != nil || strings.Contains(host, "..") {
		return ""
	}
	host = strings.TrimSuffix(host, ".")
	last := host[strings.LastIndexByte(host, '.')+1:]
	// Browsers interpret an authority ending in a number as IPv4, including compact and
	// nondecimal spellings. Require canonical addresses so review shows the destination.
	if last == "" || numericLabel.MatchString(last) || strings.HasPrefix(host, ".") {
		return ""
	}
	return host
}
