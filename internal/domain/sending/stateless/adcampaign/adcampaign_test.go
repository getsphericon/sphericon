package adcampaign_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/adcampaign"
)

// A row of an id and a name, one of the name alone, two campaigns of one name, and a name of nobody else.
var named = adcampaign.CampaignsOf([]adcampaign.Names{
	{ID: "1", Name: "Spring"}, {Name: "Spring"}, {ID: "2", Name: "Brand"}, {ID: "3", Name: "Brand"}, {Name: "Brand"}, {Name: "Alone"},
})

func TestARowOfANameAloneIsTheCampaignOfTheOneIDWithThatName(t *testing.T) {
	assert.Equal(t, adcampaign.Campaign{ID: "1"}, named.Of(adcampaign.Names{Name: "Spring"}))
	assert.Equal(t, adcampaign.Campaign{Name: "Brand"}, named.Of(adcampaign.Names{Name: "Brand"}), "two ids have the name")
	assert.Equal(t, adcampaign.Campaign{Name: "Alone"}, named.Of(adcampaign.Names{Name: "Alone"}))
}

func TestAVisitIsMatchedByTheIDElseByAnIDInTheNameElseByTheExactName(t *testing.T) {
	for _, c := range []struct {
		visit adcampaign.Names
		want  []adcampaign.Campaign
	}{
		{visit: adcampaign.Names{ID: "2", Name: "Spring"}, want: []adcampaign.Campaign{{ID: "2"}}},
		{visit: adcampaign.Names{Name: "3"}, want: []adcampaign.Campaign{{ID: "3"}}},
		{visit: adcampaign.Names{Name: "Spring"}, want: []adcampaign.Campaign{{ID: "1"}}},
		{visit: adcampaign.Names{Name: "Alone"}, want: []adcampaign.Campaign{{Name: "Alone"}}},
		{visit: adcampaign.Names{Name: "Brand"}, want: []adcampaign.Campaign{{ID: "2"}, {ID: "3"}, {Name: "Brand"}}},
		{visit: adcampaign.Names{Name: "spring"}, want: []adcampaign.Campaign{}},
		{visit: adcampaign.Names{}, want: []adcampaign.Campaign{}},
	} {
		assert.Equal(t, c.want, named.Fitting(c.visit), "%+v", c.visit)
	}
}

// An id that is given and unknown is another campaign than each that has an id, whatever the name beside it.
func TestTheNameBesideAnUnknownIDIsOnlyThatOfACampaignWithoutAnID(t *testing.T) {
	for _, c := range []struct {
		name string
		want []adcampaign.Campaign
	}{
		{name: "Spring", want: []adcampaign.Campaign{}},
		{name: "3", want: []adcampaign.Campaign{}},
		{name: "Alone", want: []adcampaign.Campaign{{Name: "Alone"}}},
		{name: "Brand", want: []adcampaign.Campaign{{Name: "Brand"}}},
	} {
		assert.Equal(t, c.want, named.Fitting(adcampaign.Names{ID: "777", Name: c.name}), c.name)
	}
}
