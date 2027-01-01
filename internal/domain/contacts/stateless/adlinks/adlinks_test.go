package adlinks_test

import (
	"net/url"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/adlinks"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/visitsource"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/visitstart"
	"github.com/getsphericon/sphericon/internal/vocabulary/sourcekind"
)

// Each suffix, filled as its platform fills it, on the address of a page a visit starts with.
func TestASuffixFilledByItsPlatformIsAPaidVisitOfTheCampaign(t *testing.T) {
	// A name as a platform escapes it. Google's is a custom parameter, which holds no space.
	const name, escaped = "Spring sale", "Spring%20sale"
	tests := map[string]struct {
		placeholders []string
		kind         sourcekind.Kind
		campaign     string
		// referrer is where the ad was, which must not change the answer.
		referrer string
		// sources are what the platform fills in for `{{site_source_name}}`, one empty without it.
		sources []string
	}{
		"google_ads": {
			[]string{"{campaignid}", "120", "{_campaignname}", "spring-sale"},
			sourcekind.PaidSearch, "spring-sale", "https://www.google.com/",
			[]string{""},
		},
		"microsoft_advertising": {
			[]string{"{CampaignId}", "120", "{Campaign}", escaped},
			sourcekind.PaidSearch, name, "https://www.bing.com/",
			[]string{""},
		},
		"tiktok_ads": {
			[]string{"__CAMPAIGN_ID__", "120", "__CAMPAIGN_NAME__", escaped},
			sourcekind.PaidSocial, name, "",
			[]string{""},
		},
		"meta_ads": {
			[]string{"{{campaign.id}}", "120", "{{campaign.name}}", escaped},
			sourcekind.PaidSocial, name, "https://l.instagram.com/",
			[]string{"fb", "ig", "msg", "an", "th"},
		},
	}
	listed := lo.Map(adlinks.All(), func(l adlinks.Link, _ int) string { return l.ID })
	require.ElementsMatch(t, lo.Keys(tests), listed, "every platform is tested")
	for _, link := range adlinks.All() {
		t.Run(link.ID, func(t *testing.T) {
			tt := tests[link.ID]
			for _, source := range tt.sources {
				filled := strings.NewReplacer(append(tt.placeholders, "{{site_source_name}}", source)...).Replace(link.Suffix)
				entry, ok := visitstart.Read(shopPage(filled), tt.referrer)
				require.True(t, ok)

				got, ok := visitsource.OfVisit(entry, nil, nil)

				require.True(t, ok)
				assert.Equal(t, tt.kind, got.Kind, filled)
				assert.Equal(t, "120", got.CampaignID, filled)
				assert.Equal(t, tt.campaign, got.CampaignName, filled)
			}
		})
	}
}

// shopPage is a landing page of a shop with the query as a platform wrote it, unescaped.
func shopPage(query string) string {
	return (&url.URL{Scheme: "https", Host: "shop.example", Path: "/pricing", RawQuery: query}).String()
}

// A name a platform left unescaped cuts off what follows it, so the id comes before the name.
func TestTheCampaignIDSurvivesANameLeftUnescaped(t *testing.T) {
	ids := strings.NewReplacer("{campaignid}", "120", "{CampaignId}", "120", "__CAMPAIGN_ID__", "120", "{{campaign.id}}", "120")
	names := strings.NewReplacer("{_campaignname}", "A #1 & more", "{Campaign}", "A #1 & more",
		"__CAMPAIGN_NAME__", "A #1 & more", "{{campaign.name}}", "A #1 & more", "{{site_source_name}}", "fb")
	for _, link := range adlinks.All() {
		entry, ok := visitstart.Read(shopPage(names.Replace(ids.Replace(link.Suffix))), "")
		require.True(t, ok)
		assert.Equal(t, "120", entry.Campaign["utm_id"], link.ID)
	}
}

// A suffix is pasted as it is: each platform refuses or doubles a leading separator, and a space
// ends an address.
func TestASuffixIsABareQuery(t *testing.T) {
	for _, link := range adlinks.All() {
		assert.NotContains(t, link.Suffix, " ")
		assert.False(t, strings.HasPrefix(link.Suffix, "?") || strings.HasPrefix(link.Suffix, "&"), link.Suffix)
		_, err := url.ParseQuery(link.Suffix)
		assert.NoError(t, err)
	}
}

func TestAVisitIsPaidByItsAddressAlone(t *testing.T) {
	for name, tc := range map[string]struct {
		source, medium, clickID string
		want                    bool
	}{
		"an ad by its medium":         {source: "facebook", medium: "paid_social", want: true},
		"an ad by its click ID":       {clickID: "gclid", want: true},
		"an email":                    {source: "june", medium: "email"},
		"a click ID that proves none": {clickID: "fbclid"},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, adlinks.IsPaid(tc.source, tc.medium, tc.clickID))
		})
	}
}
