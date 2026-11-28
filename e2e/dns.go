//go:build e2e

package e2e

import (
	"fmt"
	"log"
	"net"
	"time"

	"github.com/foxcpp/go-mockdns"
	"github.com/miekg/dns"

	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
)

// DNS is the suite's DNS server: the application runs in this process and resolves through the
// process's resolver, which StartDNS points at this server, so no domain of the suite needs real
// DNS and no host setting is touched. It starts empty: a scenario publishes the records the product
// shows it, as an Owner publishes them at a registrar, and the domains of the suite's addresses
// get a mail exchanger at boot (ADR 0117).
type DNS struct {
	srv *mockdns.Server
}

// mailDomains are the domains the suite's addresses are at; each gets a mail exchanger, so the
// Contact intake takes their addresses.
var mailDomains = []string{recipientsDomain, ownersDomain}

// StartDNS starts the server and points net.DefaultResolver at it; the stop function restores the
// resolver and stops the server.
func StartDNS() (*DNS, func(), error) {
	srv, err := mockdns.NewServerWithLogger(map[string]mockdns.Zone{}, log.New(log.Writer(), "e2e dns: ", log.LstdFlags), false)
	if err != nil {
		return nil, nil, fmt.Errorf("start DNS: %w", err)
	}
	stop := func() {
		mockdns.UnpatchNet(net.DefaultResolver)
		cleanup.Report("stop DNS", srv.Close())
	}
	if err := ready(srv); err != nil {
		stop()
		return nil, nil, err
	}
	d := &DNS{srv: srv}
	for _, domain := range mailDomains {
		if err := d.publish(domain, dns.TypeMX, "10 mx."+domain+"."); err != nil {
			stop()
			return nil, nil, err
		}
	}
	srv.PatchNet(net.DefaultResolver)
	return d, stop, nil
}

// ready returns once the server answers over UDP and TCP: go-mockdns starts both in goroutines,
// and a lookup before one of them has started fails.
func ready(srv *mockdns.Server) error {
	probe := new(dns.Msg)
	probe.SetQuestion("ready.e2e.test.", dns.TypeA)
	for _, network := range []string{"udp", "tcp"} {
		client := &dns.Client{Net: network, Timeout: 10 * time.Second}
		if _, _, err := client.Exchange(probe, srv.LocalAddr().String()); err != nil {
			return fmt.Errorf("DNS does not answer over %s: %w", network, err)
		}
	}
	return nil
}

// PublishTXT publishes a TXT record with value at name.
func (d *DNS) PublishTXT(name, value string) error {
	return d.publish(name, dns.TypeTXT, value)
}

func (d *DNS) publish(name string, rrType uint16, data string) error {
	if err := d.srv.AppendRR(name, rrType, data); err != nil {
		return fmt.Errorf("publish %s %s: %w", dns.TypeToString[rrType], name, err)
	}
	return nil
}
