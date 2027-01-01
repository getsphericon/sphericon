package app_test

import (
	"context"
	"net"
	"testing"

	"github.com/foxcpp/go-mockdns"
	"github.com/samber/do/v2"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/vocabulary/domainname"
)

// Domain proofs are read from the DNS server the configuration names. The Contact intake is not: that
// server publishes the Instance's own records only, and knows no address's domain.
func TestDomainProofsAreReadFromTheConfiguredDNSServer(t *testing.T) {
	noDatabase(t)
	proofs := dnstest.Address(t, map[string]mockdns.Zone{
		"proof.example.com.": {TXT: []string{"sphericon-verification=1"}, MX: []net.MX{{Host: "mx.example.com.", Pref: 10}}},
	})
	t.Setenv("SPHERICON_DNS_ADDR", proofs)
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	injector := app.Container(cfg)
	t.Cleanup(func() { app.ReportShutdown(injector.ShutdownWithContext(context.WithoutCancel(t.Context()))) })
	lookupTXT, err := do.Invoke[domainname.TXTLookup](injector)
	require.NoError(t, err)
	lookupMX, err := do.Invoke[domainname.MXLookup](injector)
	require.NoError(t, err)

	txt, err := lookupTXT(t.Context(), "proof.example.com")
	require.NoError(t, err)
	mx, err := lookupMX(t.Context(), "proof.example.com")
	require.NoError(t, err)

	assert.Equal(t, []string{"sphericon-verification=1"}, txt)
	assert.Equal(t, []string{"mx.example.com."}, lo.Map(mx, func(record *net.MX, _ int) string { return record.Host }))
}
