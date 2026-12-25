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

func FuzzPreferred(f *testing.F) {
	for _, header := range []string{"", "ru-RU,ru;q=0.9", "de, es;q=0.1", ";q=;,,*"} {
		f.Add(header)
	}
	f.Fuzz(func(t *testing.T, header string) {
		got := i18n.Preferred(header)

		assert.Contains(t, []i18n.Language{i18n.English, i18n.Russian, i18n.Spanish}, got)
	})
}

func TestASpanishListSaysEBeforeTheSoundI(t *testing.T) {
	cases := map[string]string{"Importar": "a e Importar", "«Hijos»": "a e «Hijos»", "hielo": "a y hielo", "Nombre": "a y Nombre"}

	for last, want := range cases {
		assert.Equal(t, want, i18n.List(i18n.Raw("a"), i18n.Raw(last)).In(i18n.Spanish), last)
	}
}
