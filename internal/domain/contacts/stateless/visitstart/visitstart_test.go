package visitstart_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/visitstart"
)

func TestAnEntryKeepsTheAddressTheReferrerAndTheCampaignAlone(t *testing.T) {
	entry, ok := visitstart.Read(
		"https://ann:secret@Shop.example/reset/a%2Fb?token=t0ken&utm_source=news&email=ann%40example.com&gclid=g1&utm_my=x#access_token=abc",
		"https://bob:secret@mail.example/inbox?q=ann%40example.com#m1",
	)
	require.True(t, ok)
	assert.Equal(t, map[string]any{
		"url": "https://shop.example/reset/a%2Fb", "referrer": "https://mail.example/inbox",
		"utm_source": "news", "utm_my": "x", "gclid": "g1",
	}, entry.Properties())
	assert.Equal(t, entry, visitstart.Kept(entry.Properties()))
}

func TestEveryClickIDIsKept(t *testing.T) {
	entry, ok := visitstart.Read("https://shop.example/?gclid=1&gbraid=2&wbraid=3&msclkid=4&fbclid=5&ttclid=6&yclid=7", "")
	require.True(t, ok)
	assert.Equal(t, map[string]string{"gclid": "1", "gbraid": "2", "wbraid": "3", "msclkid": "4", "fbclid": "5", "ttclid": "6"}, entry.Campaign)
}

func TestAParameterThatCannotBeStoredIsLeftOut(t *testing.T) {
	entry, ok := visitstart.Read("https://shop.example/?utm_source=a%00b&utm_medium=%ff&utm_id=&utm_=x&utm_term=shoes&utm_bad=%zz", "")
	require.True(t, ok)
	assert.Equal(t, map[string]string{"utm_term": "shoes"}, entry.Campaign)
}

func TestOnlyAWebAddressIsAnEntry(t *testing.T) {
	for _, address := range []string{"", "/pricing", "shop.example/pricing", "file:///home/ann/page.html", "javascript:alert(1)", "https://", "https://shop.example:port/"} {
		_, ok := visitstart.Read(address, "")
		assert.False(t, ok, address)
	}
}

func TestAReferrerThatIsNoAddressIsNotKept(t *testing.T) {
	entry, ok := visitstart.Read("https://shop.example", "about:blank")
	require.True(t, ok)
	assert.Equal(t, visitstart.Entry{URL: "https://shop.example/", Campaign: map[string]string{}}, entry)
}

func TestWhatStartsAVisit(t *testing.T) {
	const entered, from = "https://www.shop.example/?utm_source=news&gclid=1", "https://search.example/"
	tests := []struct {
		name, url, referrer string
		want                bool
	}{
		{name: "a further page", url: "https://www.shop.example/pricing", referrer: "https://www.shop.example/"},
		{name: "a page of a subdomain", url: "https://app.shop.example/", referrer: "https://www.shop.example/pricing"},
		{name: "a page with no referrer", url: "https://www.shop.example/pricing"},
		{name: "a reload of the entry", url: entered, referrer: from},
		{name: "a second page opened from the same page of the other site", url: "https://www.shop.example/pricing", referrer: from},
		{name: "an entry from another site", url: "https://www.shop.example/", referrer: "https://blog.example/post", want: true},
		{name: "an entry from a site under the same public suffix", url: "https://ann.github.io/", referrer: "https://bob.github.io/", want: true},
		{name: "another campaign", url: "https://www.shop.example/?utm_source=social", want: true},
		{name: "a campaign that says less", url: "https://www.shop.example/?utm_source=news", want: true},
		{name: "another click of the same campaign", url: "https://www.shop.example/?utm_source=news&gclid=2", want: true},
		{name: "another port of the same host", url: "http://localhost:8080/", referrer: "http://localhost:3000/"},
	}
	current, ok := visitstart.Read(entered, from)
	require.True(t, ok)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry, ok := visitstart.Read(tt.url, tt.referrer)
			require.True(t, ok)
			assert.Equal(t, tt.want, visitstart.Starts(&current, entry))
			assert.True(t, visitstart.Starts(nil, entry), "a browser that is in no visit starts one")
		})
	}
}

func TestACampaignValueNoPlatformFilledIsAbsent(t *testing.T) {
	for value, kept := range map[string]bool{
		"{campaignid}": false, "{_campaignname}": false, "{{campaign.id}}": false, "__CAMPAIGN_ID__": false,
		"Sale {50%}": true, "{a} and {b}": true, "__init__": true, "spring_sale": true,
	} {
		entry := visitstart.Entry{Campaign: map[string]string{"utm_campaign": value}}

		_, ok := entry.Filled().Campaign["utm_campaign"]

		assert.Equal(t, kept, ok, value)
		assert.Equal(t, value, entry.Campaign["utm_campaign"], "what came stays")
	}
}
