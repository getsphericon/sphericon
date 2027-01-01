package sendingdomains

import (
	"context"
	"fmt"
	"math"
	"net"
	"slices"
	"strconv"
	"strings"

	moxdns "github.com/mjl-/mox/dns"
	"github.com/mjl-/mox/spf"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/trackingdomain"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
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
	host                string
	mxStatus, spfStatus domainname.RecordStatus
}

func recordsOf(row *ent.SendingDomainEnvelope) []MailFromRecord {
	if row.RecordHost == nil || row.MxExchanger == nil || row.MxPreference == nil || row.RecommendedTxt == nil {
		return nil
	}
	return []MailFromRecord{
		{Type: "MX", Host: *row.RecordHost, Value: strconv.FormatUint(uint64(*row.MxPreference), 10) + " " + *row.MxExchanger, Found: foundByStatus[row.MailFromMxStatus]},
		{Type: "TXT", Host: *row.RecordHost, Value: *row.RecommendedTxt, Found: foundByStatus[row.MailFromSpfStatus]},
	}
}

func recommendedHost(ctx context.Context, s *scoped.Scoped, domain string) (string, error) {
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

func validMailFromRecords(mailFrom messaging.MailFrom) bool {
	_, mxOK := domainname.Normalize(mailFrom.MXTarget)
	// SPF include names can have DNS labels such as _spf.
	include, err := moxdns.ParseDomainLax(strings.TrimSuffix(mailFrom.SPFInclude, "."))
	return mxOK && mailFrom.MXPreference <= math.MaxUint16 && err == nil && include.ASCII != "" &&
		spfIncludes([]string{mailFrom.RecommendedTXT}, mailFrom.SPFInclude)
}

func (m *Module) checkMailFromDNS(ctx context.Context, host string, expected messaging.MailFrom) envelopeDNS {
	name := host + "."
	mx, mxErr := m.lookupMX(ctx, name)
	txt, txtErr := m.dns.lookup(ctx, name)
	hasExchanger := slices.ContainsFunc(mx, func(r *net.MX) bool {
		return equalDNSName(r.Host, expected.MXTarget)
	})
	return envelopeDNS{
		host:      host,
		mxStatus:  lookupStatus(mxErr, hasExchanger),
		spfStatus: lookupStatus(txtErr, spfIncludes(txt, expected.SPFInclude)),
	}
}

func equalDNSName(a, b string) bool {
	return strings.EqualFold(strings.TrimSuffix(a, "."), strings.TrimSuffix(b, "."))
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

// RFC 7208 selects exactly one well-formed SPF record. A positive direct include
// must precede any all mechanism, which matches every sender.
func spfIncludes(records []string, include string) bool {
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
			if equalDNSName(d.DomainSpec, include) {
				return d.Qualifier == "" || d.Qualifier == "+"
			}
		}
	}
	return false
}
