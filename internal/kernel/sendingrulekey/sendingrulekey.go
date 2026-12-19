// Package sendingrulekey is what a Workspace's Frequency caps and Sending windows have one of per
// Workspace (ADR 0134, ADR 0137): a Channel and a country, "" for the Channel's own. Both rules are
// checked, ordered and refused by it, so the two owners (internal/domain/sending/frequencycap and
// internal/domain/sending/sendingwindow) word one key alike.
package sendingrulekey

import (
	"cmp"

	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// The refusals of a key, each reported against the field of the cap or window it is about, as the
// request names it (frequencyCaps[<i>].country).
var (
	// ErrChannel refuses a Channel that is none.
	ErrChannel = validation.RefuseField(fieldname.FrequencyCaps,
		"sendingrulekey: unknown channel", i18n.ErrorsSendingRuleChannelUnknown)
	// ErrCountry refuses a country on a Channel other than a phone's: the country is the number's
	// (channels.Channel.TakesCountry).
	ErrCountry = validation.RefuseField(fieldname.FrequencyCaps,
		"sendingrulekey: a country takes a rule only on a phone channel", i18n.ErrorsSendingRuleCountryOffPhone)
	// ErrRepeated refuses a second cap, or a second window, for one Channel and country.
	ErrRepeated = validation.RefuseField(fieldname.FrequencyCaps,
		"sendingrulekey: two rules for one channel and country", i18n.ErrorsSendingRuleRepeated)
)

// Key is a Channel and a country, "" for the Channel's own rule.
type Key struct {
	Channel channels.Channel
	Country string
}

// Field is the field of the cap or window at that names its key: its country, or its Channel for
// the Channel's own rule.
func (k Key) Field(at string) string {
	if k.Country == "" {
		return validation.Nested(at, fieldname.Channel)
	}
	return validation.Nested(at, fieldname.Country)
}

// Check checks the Channel and the country of the cap or window at. countryPattern is the contract's
// form of a country code (contactbounds.CountryCodePattern), which each owner checks its write
// against, so it is handed in.
func Check(at string, ch channels.Channel, country *string, countryPattern string) (Key, error) {
	if !ch.Valid() {
		return Key{}, ErrChannel.On(validation.Nested(at, fieldname.Channel))
	}
	if country == nil {
		return Key{Channel: ch}, nil
	}
	if err := validation.Pattern(validation.Nested(at, fieldname.Country), *country, countryPattern); err != nil {
		return Key{}, err
	}
	if !ch.TakesCountry() {
		return Key{}, ErrCountry.On(validation.Nested(at, fieldname.Country))
	}
	return Key{Channel: ch, Country: *country}, nil
}

// Compare orders rules as the rows are read: by Channel, then the Channel's own row before a
// country's, the countries in order.
func Compare(aCh channels.Channel, aCountry *string, bCh channels.Channel, bCountry *string) int {
	if c := cmp.Compare(aCh, bCh); c != 0 {
		return c
	}
	switch {
	case aCountry == nil && bCountry == nil:
		return 0
	case aCountry == nil:
		return -1
	case bCountry == nil:
		return 1
	}
	return cmp.Compare(*aCountry, *bCountry)
}
