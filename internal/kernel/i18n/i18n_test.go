package i18n_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
)

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"en":      "en",
		"":        "en",
		"de":      "en",
		"EN":      "en", // case-sensitive: only exact matches are supported
		"ru":      "ru",
		"es":      "es",
		"ru-RU":   "en",
		"garbage": "en",
	}
	for in, want := range cases {
		got := i18n.Normalize(in)
		assert.Equalf(t, want, got, "Normalize(%q) = %q, want %q", in, got, want)
	}
}
