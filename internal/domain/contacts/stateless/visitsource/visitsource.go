// Package visitsource is the rule of a Source (GLOSSARY: Source, ADR 0425): what brought a person to
// the site, read from the start of a visit or from a lead of an ad platform's form. It is the one
// place the kind is named, so everything that shows, filters or exports a Source agrees.
package visitsource

import (
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/visitstart"
	"github.com/getsphericon/sphericon/internal/vocabulary/sourcekind"
)

// ActionLead is the action of a lead a person left in a form an ad platform shows, as every
// integration that reads such leads records it.
const ActionLead = "Lead Form Submitted"

// Source is what brought a person: its kind and what the address or the lead said of it.
type Source struct {
	Kind sourcekind.Kind
	// CampaignID is `utm_id` or the campaign of the lead, CampaignName its readable name.
	CampaignID, CampaignName string
	UTMSource, UTMMedium     string
	UTMTerm, UTMContent      string
	// Referrer is the page before the entry, without its query.
	Referrer string
	// BroadcastID or AutomationID is whose message brought the person, for sourcekind.Message.
	BroadcastID, AutomationID int64
}

// origin is what a referrer or a `utm_source` belongs to, by the lists.
type origin int

const (
	fromElsewhere origin = iota
	fromSearch
	fromSocial
	fromAssistant
	fromMail
)

// unpaid is the kind of a link that is no ad, by where it is.
var unpaid = map[origin]sourcekind.Kind{
	fromElsewhere: sourcekind.Referral, fromSearch: sourcekind.OrganicSearch, fromSocial: sourcekind.OrganicSocial,
	fromAssistant: sourcekind.AIAssistant, fromMail: sourcekind.Email,
}

// paid is the kind of an ad, by where it was shown.
var paid = map[origin]sourcekind.Kind{
	fromElsewhere: sourcekind.PaidOther, fromSearch: sourcekind.PaidSearch, fromSocial: sourcekind.PaidSocial,
	fromAssistant: sourcekind.PaidOther, fromMail: sourcekind.PaidOther,
}

// The parameters of an address that name the campaign.
const (
	utmID       = "utm_id"
	utmCampaign = "utm_campaign"
)

// PropertyNames are the properties of an Event that hold the id and the name of a campaign.
type PropertyNames struct{ ID, Name string }

// CampaignProperties are those of a visit, or of a lead for ActionLead.
func CampaignProperties(action string) PropertyNames {
	if action == ActionLead {
		return PropertyNames{ID: propertyCampaignID, Name: propertyCampaignName}
	}
	return PropertyNames{ID: utmID, Name: utmCampaign}
}

// OfVisit is the Source of a visit that started with entry; false when the visit has none: it came
// from a page a person only passes through or from the site itself, and goes on with the visit before
// it. message is the click on a message that led to it (MessageBefore), nil when none did. excluded
// are the hosts the Workspace leaves out beside the built-in ones, its other sites among them, each with
// its subdomains.
func OfVisit(entry visitstart.Entry, message *Click, excluded []string) (Source, bool) {
	c := known()
	entry = entry.Filled()
	if entry.Referrer != "" {
		host, _ := split(entry.Referrer)
		excluded = lo.Map(excluded, func(listed string, _ int) string { return bare(listed) })
		if visitstart.SameSite(entry.URL, entry.Referrer) || covers(c.passThrough, host, "") || covers(excluded, host, "") {
			return Source{}, false
		}
	}
	source := Source{
		CampaignID: entry.Campaign[utmID], CampaignName: entry.Campaign[utmCampaign],
		UTMSource: entry.Campaign["utm_source"], UTMMedium: entry.Campaign["utm_medium"],
		UTMTerm: entry.Campaign["utm_term"], UTMContent: entry.Campaign["utm_content"],
		Referrer: entry.Referrer,
	}
	if message != nil {
		source.Kind, source.BroadcastID, source.AutomationID = sourcekind.Message, message.BroadcastID, message.AutomationID
		return source, true
	}
	source.Kind = c.kindOf(entry)
	return source, true
}

// kindOf reads the UTM first, then a click ID, then the referrer.
func (c catalog) kindOf(entry visitstart.Entry) sourcekind.Kind {
	from, medium := normal(entry.Campaign["utm_source"]), normal(entry.Campaign["utm_medium"])
	ad := adClick(entry.Campaign)
	// A source with no medium does not say whether it was paid for, and the click ID of an ad does.
	if medium != "" || ad == "" {
		if kind := c.kindOfUTM(from, medium); kind != "" {
			return kind
		}
	}
	if ad != "" {
		return ad
	}
	// Meta adds it to unpaid links too, so it says where the link was and nothing of an ad.
	if entry.Campaign["fbclid"] != "" {
		return sourcekind.OrganicSocial
	}
	if entry.Referrer != "" {
		return unpaid[c.originOf(entry.Referrer)]
	}
	if from != "" || medium != "" {
		return sourcekind.Referral
	}
	return sourcekind.Direct
}

// AdClick is the click ID an ad platform adds: Name is the parameter it is known by, Params every
// parameter it comes in, Kind the kind of such an ad.
type AdClick struct {
	Name   string
	Params []string
	Kind   sourcekind.Kind
}

// AdClicks are the click IDs that prove an ad.
var AdClicks = []AdClick{
	{"gclid", []string{"gclid", "gbraid", "wbraid"}, sourcekind.PaidSearch},
	{"msclkid", []string{"msclkid"}, sourcekind.PaidSearch},
	{"ttclid", []string{"ttclid"}, sourcekind.PaidSocial},
}

// adClick is the kind of the ad whose platform added its click ID; empty when none did.
func adClick(campaign map[string]string) sourcekind.Kind {
	for _, click := range AdClicks {
		if slices.ContainsFunc(click.Params, func(p string) bool { return campaign[p] != "" }) {
			return click.Kind
		}
	}
	return ""
}

// The media of kindOfUTM for a query over many visits, matched against a `utm_medium` in lower case
// with no space around it: PaidMedia always say an ad, UnpaidMedia never, and MailSource is the
// `utm_source` that says an email.
var (
	PaidMedia   = paidMedium.String() + "|" + bannerMedium.String()
	UnpaidMedia = mail.String() + "|" + socialMedium.String() + "|" + organicMedium.String() + "|" + referralMedium.String()
	MailSource  = mail.String()
)

// The media, spelled as the default channel groups of web analytics read them.
var (
	paidMedium   = regexp.MustCompile(`^(.*cp.*|ppc|retargeting|paid.*)$`)
	bannerMedium = regexp.MustCompile(`^(display|banner|expandable|interstitial)$`)
	socialMedium = regexp.MustCompile(`^(social|social-network|social-media|sm|social network|social media)$`)
	mail         = regexp.MustCompile(`^(e[-_ ]?mail|newsletter)$`)

	organicMedium  = regexp.MustCompile(`^organic$`)
	referralMedium = regexp.MustCompile(`^(referral|affiliate)$`)
)

// kindOfUTM is what `utm_source` and `utm_medium` say; empty when neither is one we know.
func (c catalog) kindOfUTM(source, medium string) sourcekind.Kind {
	from := c.originNamed(source)
	switch {
	case paidMedium.MatchString(medium):
		switch {
		case strings.Contains(medium, "social"):
			return sourcekind.PaidSocial
		case strings.Contains(medium, "search"):
			return sourcekind.PaidSearch
		}
		return paid[from]
	case bannerMedium.MatchString(medium):
		return sourcekind.PaidOther
	case mail.MatchString(medium), mail.MatchString(source):
		return sourcekind.Email
	case from != fromElsewhere:
		return unpaid[from]
	case socialMedium.MatchString(medium):
		return sourcekind.OrganicSocial
	case organicMedium.MatchString(medium):
		return sourcekind.OrganicSearch
	case referralMedium.MatchString(medium):
		return sourcekind.Referral
	}
	return ""
}

func normal(text string) string { return strings.ToLower(strings.TrimSpace(text)) }

// The properties of a lead.
const (
	propertyLeadID       = "leadId"
	propertyPlatform     = "platform"
	propertyOrganic      = "organic"
	propertyCampaignID   = "campaignId"
	propertyCampaignName = "campaignName"
)

// OfLead is the Source of a lead with the given properties; false when they are not of a lead an ad
// platform sent. The lead is an ad unless it says that it is organic, and its platform, when it names
// one, says where the ad was.
func OfLead(properties map[string]any) (Source, bool) {
	if text(properties[propertyLeadID]) == "" {
		return Source{}, false
	}
	from := known().originNamed(normal(text(properties[propertyPlatform])))
	kinds := paid
	if organic, _ := properties[propertyOrganic].(bool); organic {
		kinds = unpaid
	}
	return Source{
		Kind: kinds[from], CampaignID: text(properties[propertyCampaignID]), CampaignName: text(properties[propertyCampaignName]),
	}, true
}

// text is a property as text: a platform may send an id as a number.
func text(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case json.Number:
		return v.String()
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	return ""
}

// ClickWindow is how long after a click on a message its page may open and still be that click's.
const ClickWindow = 5 * time.Minute

// Click is a click on a link in a message of a Broadcast or an Automation, as it was recorded before
// the person was sent on to URL. ID is its Event's.
type Click struct {
	ID                        int64
	At                        time.Time
	URL                       string
	BroadcastID, AutomationID int64
}

// MessageBefore is the click that led to a visit of the same person that started with entry at the
// time at: the latest of clicks, in whatever order they come, within ClickWindow before it whose link leads to the entry
// (leadsTo); nil when there is none.
func MessageBefore(entry visitstart.Entry, at time.Time, clicks []Click) *Click {
	var latest *Click
	for i, click := range clicks {
		if click.At.After(at) || at.Sub(click.At) > ClickWindow || !leadsTo(click.URL, entry) {
			continue
		}
		if latest == nil || click.after(*latest) {
			latest = &clicks[i]
		}
	}
	return latest
}

// after reports whether c is later than o. Of two clicks of one moment it is the one recorded later.
func (c Click) after(o Click) bool {
	return c.At.After(o.At) || c.At.Equal(o.At) && c.ID > o.ID
}

// leadsTo reports whether the link may have opened entry. The site may move the person to another page
// of its own, but it adds no campaign, so a visit with one the link does not carry came another way.
// Only Meta's apps add their click ID to any link opened in them.
//
// A referrer that names another way, such as a search, rules the link out unless the visit shows the link
// itself, its page or its campaign: a webmail may send the person through a page of its company's, and a
// click made while the person is on the site claims no arrival from a search after it.
func leadsTo(link string, entry visitstart.Entry) bool {
	target, ok := visitstart.Read(link, "")
	if !ok || !visitstart.SameSite(target.URL, entry.URL) {
		return false
	}
	campaign := lo.OmitByKeys(entry.Campaign, []string{"fbclid"})
	for name, value := range campaign {
		if target.Campaign[name] != value {
			return false
		}
	}
	return len(campaign) > 0 || samePage(target.URL, entry.URL) || !known().leadsHere(entry.Referrer)
}

// samePage compares two pages by host and path: a site may move the person to https or add a final slash.
func samePage(a, b string) bool {
	hostA, pathA := split(a)
	hostB, pathB := split(b)
	return hostA == hostB && strings.TrimSuffix(pathA, "/") == strings.TrimSuffix(pathB, "/")
}
