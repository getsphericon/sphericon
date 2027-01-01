// Package dnstest runs an in-process DNS server for tests, so code that resolves
// names goes through a real *net.Resolver (NXDOMAIN, SERVFAIL, multi-string TXT)
// instead of a hand-built stub.
package dnstest

import (
	"context"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/foxcpp/go-mockdns"
	"github.com/miekg/dns"

	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
)

// Resolver serves zones (keys are fully qualified, with the trailing dot) and
// returns a *net.Resolver wired to the server; the server stops with the test.
// A name outside every zone answers NXDOMAIN; a zone with Err set answers SERVFAIL.
func Resolver(tb testing.TB, zones map[string]mockdns.Zone) *net.Resolver {
	tb.Helper()
	return start(tb, zones).NewResolver()
}

// Address is Resolver for a test that gives the server's address (host:port) to code which dials it.
func Address(tb testing.TB, zones map[string]mockdns.Zone) string {
	tb.Helper()
	return start(tb, zones).LocalAddr().String()
}

// start serves zones until the test ends.
func start(tb testing.TB, zones map[string]mockdns.Zone) *mockdns.Server {
	tb.Helper()
	srv, err := Serve(zones, logger{tb})
	if err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(func() { cleanup.Report("stop the mock DNS server", srv.Close()) })
	return srv
}

// Serve starts a server for zones, logging to log, for a caller that stops it itself (the
// end-to-end suite, which runs it for the whole process). go-mockdns starts its UDP and TCP
// servers in goroutines, and a Close that comes before one of them has started stops nothing:
// that server then serves for the rest of the process, and goleak fails the package. So Serve
// returns only once the server has answered over both.
func Serve(zones map[string]mockdns.Zone, log mockdns.Logger) (*mockdns.Server, error) {
	srv, err := mockdns.NewServerWithLogger(zones, log, false)
	if err != nil {
		return nil, fmt.Errorf("start mock DNS server: %w", err)
	}
	probe := new(dns.Msg)
	probe.SetQuestion("ready.dnstest.", dns.TypeA)
	for _, network := range []string{"udp", "tcp"} {
		client := &dns.Client{Net: network, Timeout: 10 * time.Second}
		if _, _, err := client.Exchange(probe, srv.LocalAddr().String()); err != nil {
			cleanup.Report("stop the mock DNS server", srv.Close())
			return nil, fmt.Errorf("mock DNS server does not answer over %s: %w", network, err)
		}
	}
	return srv, nil
}

// Zone is an in-process DNS server whose TXT records a test edits while it runs, so a
// test publishes and withdraws a record (a Join domain's proof) between two calls of the
// code under test. Each Zone is its own server, so tests never share records.
type Zone struct {
	srv *mockdns.Server
	r   *net.Resolver
}

// NewZone starts an empty zone: every name answers NXDOMAIN until a record is published.
// The server stops with the test.
func NewZone(tb testing.TB) *Zone {
	tb.Helper()
	srv := start(tb, map[string]mockdns.Zone{})
	return &Zone{srv: srv, r: srv.NewResolver()}
}

// PublishTXT adds a TXT record with value at name (no trailing dot needed).
func (z *Zone) PublishTXT(tb testing.TB, name, value string) {
	tb.Helper()
	if err := z.srv.AppendRR(name, dns.TypeTXT, value); err != nil {
		tb.Fatalf("publish TXT %s: %v", name, err)
	}
}

// WithdrawTXT removes every TXT record at name.
func (z *Zone) WithdrawTXT(name string) { z.srv.RemoveRR(name, dns.TypeTXT) }

// LookupTXT resolves through the zone's server; it satisfies domainname.TXTLookup.
func (z *Zone) LookupTXT(ctx context.Context, name string) ([]string, error) {
	return z.r.LookupTXT(ctx, name)
}

// logger routes the server's own log lines to the test log.
type logger struct{ t testing.TB }

func (l logger) Printf(format string, args ...any) { l.t.Logf(format, args...) }
