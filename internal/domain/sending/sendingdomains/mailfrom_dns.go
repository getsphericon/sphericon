package sendingdomains

import (
	"context"
	"fmt"
	"net"
	"slices"
	"strings"

	"github.com/mjl-/mox/spf"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/trackingdomain"
	"github.com/getsphericon/sphericon/internal/vocabulary/domainname"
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
		{Type: "MX", Host: *row.RecordHost, Value: "10 " + *row.MxExchanger, Found: foundByStatus[row.MailFromMxStatus]},
		{Type: "TXT", Host: *row.RecordHost, Value: "v=spf1 include:amazonses.com ~all", Found: foundByStatus[row.MailFromSpfStatus]},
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

var foundByStatus = map[domainname.RecordStatus]*bool{
	domainname.RecordUnknown: nil,
	domainname.RecordFound:   new(true),
	domainname.RecordMissing: new(false),
}

// RFC 7208 selects exactly one well-formed SPF record. A positive SES include
// must precede any all mechanism, which matches every sender.
func spfIncludesSES(records []string) bool {
	var policy *spf.Record
	for _, txt := range records {
		parsed, isSPF, err := spf.ParseRecord(txt)
		if !isSPF {
			continue
		}
		if policy != nil || err != nil {
			return false
		}
		policy = parsed
	}
	if policy == nil {
		return false
	}
	for _, d := range policy.Directives {
		switch d.Mechanism {
		case "all":
			return false
		case "include":
			if strings.EqualFold(strings.TrimSuffix(d.DomainSpec, "."), "amazonses.com") {
				return d.Qualifier == "" || d.Qualifier == "+"
			}
		}
	}
	return false
}
