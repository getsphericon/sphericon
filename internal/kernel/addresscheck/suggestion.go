package addresscheck

import (
	"strings"
	"sync"

	"github.com/getsphericon/sphericon/internal/kernel/addresscheck/typos"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

var typoDomains = sync.OnceValue(func() typos.Domains {
	return typos.Domains{
		Free:        strings.Fields(freeDomains),
		Providers:   strings.Fields(suggestionDomains),
		SecondLevel: strings.Fields(suggestionSecondLevelDomains),
		TopLevel:    strings.Fields(suggestionTopLevelDomains),
	}
})

// SuggestEmail returns the address with a likely typo of its domain corrected, or the empty
// string. The local part is left as typed. The check makes no network requests.
func SuggestEmail(address string) string {
	parsed, err := emailaddress.Parse(address)
	if err != nil {
		return ""
	}
	domain := typoDomains().Suggest(parsed.Domain())
	if domain == "" {
		return ""
	}
	address = strings.TrimSpace(address)
	suggested := address[:strings.LastIndexByte(address, '@')+1] + domain
	if _, err := emailaddress.Parse(suggested); err != nil {
		return ""
	}
	return suggested
}
