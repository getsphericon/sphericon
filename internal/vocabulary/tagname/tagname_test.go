package tagname_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/vocabulary/tagname"
)

func TestNamesDifferingInCaseOrSurroundingSpaceAreOneTag(t *testing.T) {
	assert.True(t, tagname.Same("VIP", " vip "))
	assert.True(t, tagname.Same("Café", "CAFÉ"))
	assert.False(t, tagname.Same("vip", "vip2"))
	assert.Equal(t, "vip list", tagname.Key("  VIP List "))
}

func TestNamesInDifferentUnicodeFormsOrCaseFoldsAreOneTag(t *testing.T) {
	for name, pair := range map[string][2]string{
		"composed and decomposed accent": {"Café", "Café"},
		"composed and decomposed yo":     {"Ёлка", "Ёлка"},
		"sharp s and SS":                 {"Straße", "STRASSE"},
		"final and medial sigma":         {"ΣΑΣ", "σας"},
		"decomposed upper and composed":  {"ÉCOLE", "école"},
		"surrounding space and form":     {"  Café ", "CAFÉ"},
	} {
		t.Run(name, func(t *testing.T) {
			assert.True(t, tagname.Same(pair[0], pair[1]))
			assert.Equal(t, tagname.Key(pair[0]), tagname.Key(pair[1]))
		})
	}
}

func TestKeyIsNormalizedAfterFolding(t *testing.T) {
	// The key is in NFC, so a folded name that would decompose stays composed.
	assert.Equal(t, "café", tagname.Key("CAFÉ"))
	assert.Equal(t, "strasse", tagname.Key("Straße"))
}

func TestKeyIsSafeForConcurrentUse(t *testing.T) {
	t.Parallel()
	for range 8 {
		go func() { _ = tagname.Key("ΣΑΣ Straße") }()
	}
	assert.Equal(t, "σασ strasse", tagname.Key("ΣΑΣ Straße"))
}
