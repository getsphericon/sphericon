package sendingdomains

import (
	"context"
	"fmt"
	"net"
	"slices"
	"strings"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/trackingdomain"
	"github.com/getsphericon/sphericon/internal/kernel/domainname"
)

// MailFromRecord describes a configured or recommended envelope record. Found is nil
// when the resolver could not determine whether the record exists.
type MailFromRecord struct {
	Type  string
	Host  string
	Value string
	Found *bool
}

type envelopeDNS struct {
	host, exchanger     string
	mxStatus, spfStatus domainname.RecordStatus
}

func recordsOf(row *ent.SendingDomainEnvelope) []MailFromRecord {
	if row.RecordHost == nil || row.MxExchanger == nil {
		return nil
	}
	return []MailFromRecord{
		{Type: "MX", Host: *row.RecordHost, Value: "10 " + *row.MxExchanger, Found: recordFound(row.MailFromMxStatus)},
		{Type: "TXT", Host: *row.RecordHost, Value: "v=spf1 include:amazonses.com ~all", Found: recordFound(row.MailFromSpfStatus)},
	}
}

func recommendedHost(ctx context.Context, s *ent.Scoped, domain string) (string, error) {
	hosts, err := s.TrackingDomain().Query().Select(trackingdomain.FieldHost).Strings(ctx)
	if err != nil {
		return "", err
	}
	host := "mailfrom." + domain
	for n := 2; slices.Contains(hosts, host); n++ {
		host = fmt.Sprintf("mailfrom%d.%s", n, domain)
	}
	return host, nil
}

func (m *Module) checkMailFromDNS(ctx context.Context, host, region string) envelopeDNS {
	exchanger := "feedback-smtp." + region + ".amazonses.com"
	name := strings.TrimSuffix(host, ".") + "."
	mx, mxErr := m.lookupMX(ctx, name)
	txt, txtErr := m.dns.lookup(ctx, name)
	hasExchanger := slices.ContainsFunc(mx, func(r *net.MX) bool {
		return strings.EqualFold(strings.TrimSuffix(r.Host, "."), exchanger)
	})
	return envelopeDNS{
		host:      host,
		exchanger: exchanger,
		mxStatus:  lookupStatus(mxErr, hasExchanger),
		spfStatus: lookupStatus(txtErr, spfIncludesSES(txt)),
	}
}

func lookupStatus(err error, found bool) domainname.RecordStatus {
	if err != nil && !domainname.NotFound(err) {
		return domainname.RecordUnknown
	}
	if found && err == nil {
		return domainname.RecordFound
	}
	return domainname.RecordMissing
}

func recordFound(status domainname.RecordStatus) *bool {
	if status == domainname.RecordUnknown {
		return nil
	}
	return new(status == domainname.RecordFound)
}

// SPF selects one v=spf1 record (RFC 7208 section 4.5). Only a positive include
// mechanism authorizes the sender; modifiers, other domains and negative qualifiers do not.
func spfIncludesSES(records []string) bool {
	seen, includes := false, false
	for _, record := range records {
		version, terms, _ := strings.Cut(record, " ")
		if !strings.EqualFold(version, "v=spf1") {
			continue
		}
		if seen {
			return false
		}
		seen = true
		for term := range strings.SplitSeq(terms, " ") {
			mechanism, arg, _ := strings.Cut(strings.TrimPrefix(term, "+"), ":")
			if strings.EqualFold(mechanism, "include") && strings.EqualFold(strings.TrimSuffix(arg, "."), "amazonses.com") {
				includes = true
			}
		}
	}
	return includes
}
