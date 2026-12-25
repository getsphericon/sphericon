package i18n_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
)

func TestPreferredIsTheFirstLanguageOfTheBrowsersThatIsWritten(t *testing.T) {
	cases := map[string]i18n.Language{
		"ru-RU,ru;q=0.9,en;q=0.8": i18n.Russian,
		"es-MX":                   i18n.Spanish,
		"de, ru":                  i18n.Russian,
		"de":                      i18n.English,
		"en-GB,ru;q=0.5":          i18n.English,
		"es;q=0.4,ru;q=0.9":       i18n.Russian,
		// A related language is not stood in for.
		"uk":      i18n.English,
		"":        i18n.English,
		"*":       i18n.English,
		";;;":     i18n.English,
		"ru;q=no": i18n.English,
	}
	for header, want := range cases {
		got := i18n.Preferred(header)
		assert.Equalf(t, want, got, "Preferred(%q)", header)
	}
}

func TestAMessageACatalogLacksComesThroughInEnglish(t *testing.T) {
	got := i18n.TIn(i18n.Russian, i18n.EmailFooterUnsubscribeLink, nil)

	assert.Equal(t, "unsubscribe or change your preferences", got)
}
