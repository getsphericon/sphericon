package visitsource_test

import (
	"encoding/json"
	"maps"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/visitsource"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/visitstart"
	"github.com/getsphericon/sphericon/internal/vocabulary/sourcekind"
)

const page = "https://shop.example/pricing"

func entered(t require.TestingT, query, referrer string) visitstart.Entry {
	entry, ok := visitstart.Read(page+"?"+query, referrer)
	require.True(t, ok)
	return entry
}

func TestTheKindOfAVisit(t *testing.T) {
	for name, tc := range map[string]struct {
		query, referrer string
		want            sourcekind.Kind
	}{
		"nothing said":                          {want: sourcekind.Direct},
		"a term alone":                          {query: "utm_term=shoes", want: sourcekind.Direct},
		"a source Meta fills for Threads":       {query: "utm_source=th", want: sourcekind.OrganicSocial},
		"a medium no platform filled":           {query: "utm_medium={{campaign.medium}}", want: sourcekind.Direct},
		"a search engine":                       {referrer: "https://www.google.com/", want: sourcekind.OrganicSearch},
		"a search engine of a country":          {referrer: "https://www.google.co.uk/", want: sourcekind.OrganicSearch},
		"a country's host of a search engine":   {referrer: "https://fr.search.yahoo.com/", want: sourcekind.OrganicSearch},
		"an image search of a country":          {referrer: "https://images.uk.ask.com/", want: sourcekind.OrganicSearch},
		"a search below a portal's page":        {referrer: "https://apollo.lv/portal/search/?q=shoes", want: sourcekind.OrganicSearch},
		"another page of the portal":            {referrer: "https://apollo.lv/news", want: sourcekind.Referral},
		"a network that has a search too":       {referrer: "https://www.facebook.com/", want: sourcekind.OrganicSocial},
		"a search app":                          {referrer: "android-app://com.google.android.googlequicksearchbox/", want: sourcekind.OrganicSearch},
		"a page hosted under an engine's name":  {referrer: "https://google.github.io/styleguide/", want: sourcekind.Referral},
		"a social network":                      {referrer: "https://l.facebook.com/", want: sourcekind.OrganicSocial},
		"a short link of a social network":      {referrer: "https://t.co/abc", want: sourcekind.OrganicSocial},
		"a host that ends like a network's":     {referrer: "https://notfacebook.com/", want: sourcekind.Referral},
		"an AI assistant by its referrer":       {referrer: "https://chatgpt.com/", want: sourcekind.AIAssistant},
		"an assistant on an engine's domain":    {referrer: "https://gemini.google.com/app", want: sourcekind.AIAssistant},
		"an assistant below a network's page":   {referrer: "https://x.com/i/grok", want: sourcekind.AIAssistant},
		"a network beside its assistant":        {referrer: "https://x.com/i/grokking", want: sourcekind.OrganicSocial},
		"an AI assistant by its UTM":            {query: "utm_source=chatgpt.com", want: sourcekind.AIAssistant},
		"a mailbox":                             {referrer: "https://mail.google.com/mail/", want: sourcekind.Email},
		"a mail app":                            {referrer: "android-app://com.google.android.gm/", want: sourcekind.Email},
		"another site":                          {referrer: "https://blog.example.org/post", want: sourcekind.Referral},
		"an ad of a search engine by UTM":       {query: "utm_source=google&utm_medium=cpc", want: sourcekind.PaidSearch},
		"an ad platform's name in two words":    {query: "utm_source=google_ads&utm_medium=cpc", want: sourcekind.PaidSearch},
		"an ad of a network by UTM":             {query: "utm_source=Facebook&utm_medium=CPC", want: sourcekind.PaidSocial},
		"an ad of a network by Meta's own name": {query: "utm_source=ig&utm_medium=paid", want: sourcekind.PaidSocial},
		"a medium that names the network":       {query: "utm_source=agency&utm_medium=paid_social", want: sourcekind.PaidSocial},
		"a medium that names the search":        {query: "utm_source=agency&utm_medium=paid-search", want: sourcekind.PaidSearch},
		"an ad of a source we do not know":      {query: "utm_source=podcast&utm_medium=cpm", want: sourcekind.PaidOther},
		"a banner":                              {query: "utm_source=google&utm_medium=display", want: sourcekind.PaidOther},
		"an email by UTM":                       {query: "utm_source=june&utm_medium=e-mail", want: sourcekind.Email},
		"a newsletter":                          {query: "utm_source=newsletter", want: sourcekind.Email},
		"a social medium":                       {query: "utm_source=agency&utm_medium=social", want: sourcekind.OrganicSocial},
		"an organic medium":                     {query: "utm_source=engine&utm_medium=organic", want: sourcekind.OrganicSearch},
		"a partner":                             {query: "utm_source=partner&utm_medium=affiliate", referrer: "https://www.google.com/", want: sourcekind.Referral},
		"a UTM of no known word":                {query: "utm_source=spring&utm_medium=qr", want: sourcekind.Referral},
		"gclid":                                 {query: "gclid=1", want: sourcekind.PaidSearch},
		"gbraid":                                {query: "gbraid=1", want: sourcekind.PaidSearch},
		"wbraid":                                {query: "wbraid=1", want: sourcekind.PaidSearch},
		"msclkid":                               {query: "msclkid=1", want: sourcekind.PaidSearch},
		"ttclid":                                {query: "ttclid=1", want: sourcekind.PaidSocial},
		"fbclid alone is no ad":                 {query: "fbclid=1", want: sourcekind.OrganicSocial},
		"UTM before a click ID":                 {query: "utm_source=june&utm_medium=email&gclid=1", referrer: "https://www.google.com/", want: sourcekind.Email},
		"a click ID before the referrer":        {query: "msclkid=1", referrer: "https://blog.example.org/", want: sourcekind.PaidSearch},
		"a click ID proves the ad of a source":  {query: "utm_source=google&gclid=1", want: sourcekind.PaidSearch},
		"a click ID under an unknown UTM":       {query: "utm_source=spring&utm_medium=qr&gclid=1", want: sourcekind.PaidSearch},
	} {
		t.Run(name, func(t *testing.T) {
			got, ok := visitsource.OfVisit(entered(t, tc.query, tc.referrer), nil, nil)

			assert.True(t, ok)
			assert.Equal(t, tc.want, got.Kind)
		})
	}
}

func TestAnEntryFromAPageThatIsNoSourceHasNone(t *testing.T) {
	for name, tc := range map[string]struct {
		referrer string
		excluded []string
	}{
		"a payment page":                   {referrer: "https://checkout.stripe.com/c/pay"},
		"a subdomain of a payment page":    {referrer: "https://www.paypal.com/checkoutnow"},
		"a sign-in page":                   {referrer: "https://accounts.google.com/"},
		"a page the Workspace left out":    {referrer: "https://pay.bank.example.org/3ds", excluded: []string{"other.example.org", "bank.example.org"}},
		"one it wrote with www":            {referrer: "https://secure.bank.example.org/3ds", excluded: []string{"www.bank.example.org"}},
		"one it wrote in full":             {referrer: "https://www.bank.example.org/3ds", excluded: []string{"bank.example.org"}},
		"an international name in Unicode": {referrer: "https://pay.bücher.example/3ds", excluded: []string{"xn--bcher-kva.example"}},
		"the site itself":                  {referrer: "https://shop.example/cart"},
		"another subdomain of the site":    {referrer: "https://help.shop.example/article"},
		"the site with a campaign on top":  {referrer: "https://www.shop.example/"},
	} {
		t.Run(name, func(t *testing.T) {
			_, ok := visitsource.OfVisit(entered(t, "utm_source=google&utm_medium=cpc", tc.referrer), nil, tc.excluded)

			assert.False(t, ok)
		})
	}
}

// A server may name one page in Unicode and the other as punycode.
func TestAMoveInsideASiteWithAnInternationalNameIsNoSource(t *testing.T) {
	entry, read := visitstart.Read("https://bücher.example/pricing", "https://help.xn--bcher-kva.example/")
	require.True(t, read)

	_, ok := visitsource.OfVisit(entry, nil, nil)

	assert.False(t, ok)
}

// www.com is a host of its own, not every site under .com.
func TestLeavingOutAHostLeavesOutNoWholeSuffix(t *testing.T) {
	_, ok := visitsource.OfVisit(entered(t, "", "https://blog.example.com/"), nil, []string{"www.com"})

	assert.True(t, ok)
}

func TestASourceKeepsWhatTheAddressSaid(t *testing.T) {
	entry := entered(t, "utm_id=77&utm_campaign=Spring&utm_source=google&utm_medium=cpc&utm_term=shoes&utm_content=v2", "https://www.google.com/search?q=shoes")

	got, ok := visitsource.OfVisit(entry, nil, nil)

	assert.True(t, ok)
	assert.Equal(t, visitsource.Source{
		Kind: sourcekind.PaidSearch, CampaignID: "77", CampaignName: "Spring", UTMSource: "google", UTMMedium: "cpc",
		UTMTerm: "shoes", UTMContent: "v2", Referrer: "https://www.google.com/search",
	}, got)
}

func TestALeadIsTheAdOfItsPlatform(t *testing.T) {
	for name, tc := range map[string]struct {
		lead map[string]any
		want visitsource.Source
	}{
		"of a network": {
			lead: map[string]any{"leadId": "l1", "platform": "ig", "campaignId": "120", "campaignName": "Spring"},
			want: visitsource.Source{Kind: sourcekind.PaidSocial, CampaignID: "120", CampaignName: "Spring"},
		},
		"of a form no ad led to": {
			lead: map[string]any{"leadId": "l1", "platform": "fb", "organic": true},
			want: visitsource.Source{Kind: sourcekind.OrganicSocial},
		},
		"of a platform that does not say where, its campaign a stored number": {
			lead: map[string]any{"leadId": "l1", "campaignId": float64(21000000001)},
			want: visitsource.Source{Kind: sourcekind.PaidOther, CampaignID: "21000000001"},
		},
		"its campaign a number as it came": {
			lead: map[string]any{"leadId": json.Number("7"), "campaignId": json.Number("21000000001")},
			want: visitsource.Source{Kind: sourcekind.PaidOther, CampaignID: "21000000001"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			got, ok := visitsource.OfLead(tc.lead)

			assert.True(t, ok)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestAnEventThatNamesNoLeadHasNoSource(t *testing.T) {
	_, ok := visitsource.OfLead(map[string]any{"campaignId": "120"})

	assert.False(t, ok)
}

var visited = time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)

func clicked(before time.Duration, link string) visitsource.Click {
	return visitsource.Click{At: visited.Add(-before), URL: link, BroadcastID: 7}
}

func TestAVisitIsOfTheClickThatLedToIt(t *testing.T) {
	for name, tc := range map[string]struct {
		query    string
		referrer string
		click    visitsource.Click
	}{
		"read in a webmail":                       {referrer: "https://mail.google.com/", click: clicked(time.Second, page)},
		"read in a messenger":                     {referrer: "https://web.telegram.org/", click: clicked(time.Second, page)},
		"at once":                                 {click: clicked(0, page)},
		"at the end of the window":                {click: clicked(visitsource.ClickWindow, page)},
		"another page of the site":                {click: clicked(time.Second, "https://www.shop.example/")},
		"with the link's campaign":                {query: "utm_campaign=june", click: clicked(time.Second, "https://shop.example/pricing?utm_campaign=june&id=5")},
		"the site dropped it":                     {click: clicked(time.Second, "https://shop.example/pricing?utm_campaign=june")},
		"in an app that marks a click":            {query: "fbclid=1", click: clicked(time.Second, page)},
		"through a page of the webmail's company": {referrer: "https://www.google.com/url", click: clicked(time.Second, page)},
		"through it, on the page moved to https":  {referrer: "https://www.google.com/", click: clicked(time.Second, "http://www.shop.example/pricing/?id=5")},
		"through it, with the link's campaign": {
			query: "utm_campaign=june", referrer: "https://www.google.com/", click: clicked(time.Second, "https://shop.example/june?utm_campaign=june"),
		},
		"in a network's app, on the page": {query: "fbclid=1", referrer: "https://www.facebook.com/", click: clicked(time.Second, page)},
	} {
		t.Run(name, func(t *testing.T) {
			entry := entered(t, tc.query, tc.referrer)

			got := visitsource.MessageBefore(entry, visited, []visitsource.Click{tc.click})

			require.NotNil(t, got)
			source, ok := visitsource.OfVisit(entry, got, nil)
			assert.True(t, ok)
			assert.Equal(t, sourcekind.Message, source.Kind)
			assert.Equal(t, int64(7), source.BroadcastID)
		})
	}
}

func TestAVisitIsOfNoOtherClick(t *testing.T) {
	const elsewhere = "https://shop.example/june"
	for name, tc := range map[string]struct {
		query    string
		referrer string
		click    visitsource.Click
	}{
		"an arrival from a search":      {referrer: "https://www.google.com/", click: clicked(time.Second, elsewhere)},
		"an arrival from a network":     {query: "fbclid=1", referrer: "https://www.facebook.com/", click: clicked(time.Second, elsewhere)},
		"an arrival from an assistant":  {referrer: "https://chatgpt.com/", click: clicked(time.Second, elsewhere)},
		"an ad on the page of the link": {query: "gclid=1", referrer: "https://www.google.com/", click: clicked(time.Second, page)},
		"a click after it":              {click: clicked(-time.Second, page)},
		"a click long before it":        {click: clicked(visitsource.ClickWindow+time.Second, page)},
		"a link to another site":        {click: clicked(time.Second, "https://blog.example.org/")},
		"a campaign it did not have":    {query: "utm_campaign=ad", click: clicked(time.Second, page)},
		"a link that opens no page":     {click: clicked(time.Second, "mailto:ann@example.com")},
	} {
		t.Run(name, func(t *testing.T) {
			got := visitsource.MessageBefore(entered(t, tc.query, tc.referrer), visited, []visitsource.Click{tc.click})

			assert.Nil(t, got)
		})
	}
}

func TestTheLatestClickIsTheOneThatLedToAVisit(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		seconds := rapid.SliceOfNDistinct(rapid.IntRange(0, 299), 1, 6, rapid.ID).Draw(t, "seconds before the visit")
		clicks, latest := make([]visitsource.Click, 0, len(seconds)), seconds[0]
		for _, s := range seconds {
			clicks = append(clicks, visitsource.Click{At: visited.Add(-time.Duration(s) * time.Second), URL: page, AutomationID: int64(s) + 1})
			latest = min(latest, s)
		}

		got := visitsource.MessageBefore(entered(t, "", ""), visited, clicks)

		assert.Equal(t, int64(latest)+1, got.AutomationID)
	})
}

// Two clicks of one moment give the same answer in whatever order they are read.
func TestOfTwoClicksAtOnceTheLaterRecordedLedToTheVisit(t *testing.T) {
	older, newer := clicked(time.Second, page), clicked(time.Second, page)
	older.ID, newer.ID = 1, 2
	for name, clicks := range map[string][]visitsource.Click{"oldest first": {older, newer}, "newest first": {newer, older}} {
		t.Run(name, func(t *testing.T) {
			got := visitsource.MessageBefore(entered(t, "", ""), visited, clicks)

			require.NotNil(t, got)
			assert.Equal(t, newer.ID, got.ID)
		})
	}
}

// Whoever sends the visit, its kind is one of the closed set and what it says is not lost.
func FuzzOfVisit(f *testing.F) {
	f.Add("utm_source=google&utm_medium=cpc", "https://www.google.com/")
	f.Add("utm_source=.&fbclid=1", "android-app://com.google.android.gm/")
	f.Add("utm_medium=cp", "https://./")
	f.Fuzz(func(t *testing.T, query, referrer string) {
		entry, _ := visitstart.Read(page+"?"+query, referrer)
		campaign := maps.Clone(entry.Campaign)

		got, counted := visitsource.OfVisit(entry, nil, nil)

		assert.Equal(t, counted, sourcekind.Kinds.Has(got.Kind))
		assert.Equal(t, campaign, entry.Campaign)
	})
}
