package testhelper

import (
	"context"
	"net"
	"net/netip"
	"strings"
	"sync"
	"testing"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/internal/jobs"
)

// MailExchangers is the host's resolver of a test that says who runs the mail of the domains it
// names (ADR 0185): each named domain answers with the one MX host the test gave it, or with the
// failure it gave it, and every other domain answers as the fixtures' DNS does (allAccept), so the
// Contact intake's address check, which reads the same resolver, still accepts their addresses.
// A test hands it to Setup with WithMailResolver and changes an answer between two lookups with
// Serve, Missing or Fail.
type MailExchangers struct {
	mu      sync.Mutex
	answers map[string]mxAnswer
}

type mxAnswer struct {
	host string
	err  error
}

// NewMailExchangers answers each domain of hosts (a domain to its MX host, with or without the
// root's dot) with that host.
func NewMailExchangers(hosts map[string]string) *MailExchangers {
	m := &MailExchangers{answers: map[string]mxAnswer{}}
	for domain, host := range hosts {
		m.Serve(domain, host)
	}
	return m
}

// Serve makes domain answer with host as its one MX host from now on.
func (m *MailExchangers) Serve(domain, host string) {
	m.set(domain, mxAnswer{host: strings.TrimSuffix(host, ".") + "."})
}

// Missing makes domain answer as a name that does not exist does (NXDOMAIN).
func (m *MailExchangers) Missing(domain string) {
	m.set(domain, mxAnswer{err: &net.DNSError{Err: "no such host", Name: domain, IsNotFound: true}})
}

// Fail makes domain's lookups fail as an unreachable server does (a temporary error, no answer).
func (m *MailExchangers) Fail(domain string) {
	m.set(domain, mxAnswer{err: &net.DNSError{Err: "server misbehaving", Name: domain, IsTemporary: true}})
}

func (m *MailExchangers) set(domain string, a mxAnswer) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.answers[strings.ToLower(strings.TrimSuffix(domain, "."))] = a
}

// LookupMX answers a named domain as the test said, and any other as allAccept does.
func (m *MailExchangers) LookupMX(ctx context.Context, name string) ([]*net.MX, error) {
	m.mu.Lock()
	a, ok := m.answers[strings.ToLower(strings.TrimSuffix(name, "."))]
	m.mu.Unlock()
	if !ok {
		return allAccept{}.LookupMX(ctx, name)
	}
	if a.err != nil {
		return nil, a.err
	}
	return []*net.MX{{Host: a.host, Pref: 10}}, nil
}

// LookupNetIP is never reached: every domain has an MX or fails.
func (m *MailExchangers) LookupNetIP(context.Context, string, string) ([]netip.Addr, error) {
	return nil, nil
}

// LookUpMailboxProviders runs the Mailbox provider jobs as the Instance's schedule does, one after
// the other (ADR 0185): the sweep, which records every recipient domain the delivery Events of the
// retention window or the retained sent email messages name and deletes the rest, then the lookup, which reads the MX of every
// domain due one through the host's resolver (WithMailResolver). A test that sends or posts
// callbacks and then reads a figure by Mailbox provider calls it in between.
func (env *TestEnv) LookUpMailboxProviders(t *testing.T) {
	t.Helper()
	kinds := []river.JobArgs{jobs.SweepRecipientDomainsArgs{}, jobs.LookUpRecipientDomainsArgs{}}
	env.EnqueueJobs(t, kinds...)
	env.PerformEnqueuedJobs(t, kinds...)
}
