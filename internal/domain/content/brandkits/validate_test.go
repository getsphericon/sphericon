package brandkits_test

import (
	"errors"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/content/brandkits"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

func kitInput() brandkits.Input {
	return brandkits.Input{
		AccentColor: "#FF5500", TextColor: "#102030", BackgroundColor: "#F0F4F8", ButtonTextColor: "#ffffff",
		HeadingFont: "  Georgia, serif ", BodyFont: "Verdana, sans-serif", ButtonRadius: 12,
		LogoURL: " https://cdn.acme.co/logo.png", WebsiteURL: "https://acme.co/shop",
	}
}

// The kit's message fields are a message's style: refused by the style's rules, each under the
// kit's own name for it.
func TestAKitIsRefusedByTheStylesRulesUnderItsOwnNames(t *testing.T) {
	in := kitInput()
	in.AccentColor = "blue"
	in.ButtonRadius = 33

	_, err := brandkits.PrepareSave(in)

	refused, ok := errors.AsType[*validation.FieldsError](err)
	require.Truef(t, ok, "want a *validation.FieldsError, got %v", err)
	assert.Equal(t, map[string][]string{
		"accentColor":  {`A color is written #rrggbb, got "blue".`},
		"buttonRadius": {"Must be at most 32, got 33."},
	}, refused.Messages())
	assert.Equal(t, []string{"accentColor", "buttonRadius"},
		lo.Map(refused.Fields, func(f validation.FieldRefusal, _ int) string { return f.Name }))
}

// A kit is saved as the console sends it, its colors in lower case and its texts trimmed.
func TestAKitIsSavedNormalized(t *testing.T) {
	prepared, err := brandkits.PrepareSave(kitInput())
	require.NoError(t, err)

	kit := prepared.Kit()

	assert.Equal(t, []string{"#ff5500", "#102030", "#f0f4f8", "Georgia, serif", "https://cdn.acme.co/logo.png"},
		[]string{kit.AccentColor, kit.TextColor, kit.BackgroundColor, kit.HeadingFont, kit.LogoURL})
}
