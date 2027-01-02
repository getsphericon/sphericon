package providercatalog_test

import (
	"testing"

	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// accountSchema is the account schema of a Provider with two secrets and two plain settings.
func accountSchema(t *testing.T) *providercatalog.Schema {
	t.Helper()
	manifest := proto.CloneOf(vonage.New(nil, "").Manifest)
	manifest.AccountSchemaJson = `{
		"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","additionalProperties":false,
		"properties":{
			"apiKey":{"type":"string","writeOnly":true},"apiSecret":{"type":"string","writeOnly":true},
			"region":{"type":"string"},"team":{"type":"string"}
		}
	}`
	setup, err := catalogOf(t, manifest).AccountSetup(t.Context(), vonage.ID)
	require.NoError(t, err)
	return setup.Account
}

// Whatever the settings, Split puts each secret, and nothing else, among the secrets, and Join of the two
// maps gives the settings back.
func TestSplitPartsTheSecretsAndJoinUndoesIt(t *testing.T) {
	schema := accountSchema(t)
	rapid.Check(t, func(rt *rapid.T) {
		settings := rapid.MapOf(rapid.SampledFrom([]string{"apiKey", "apiSecret", "region", "team"}), rapid.String()).Draw(rt, "settings")

		parted := schema.Split(settings)
		whole, refusal := schema.Join(parted)

		assert.Nil(rt, refusal)
		assert.Equal(rt, settings, whole)
		for name := range parted.Secrets {
			assert.True(rt, schema.IsSecret(name), name)
		}
		for name := range parted.Values {
			assert.False(rt, schema.IsSecret(name), name)
		}
	})
}

// A field in the wrong map is refused where it was given, whatever its value, and the refusal does not
// carry the value.
func TestJoinRefusesAFieldInTheOtherMap(t *testing.T) {
	schema := accountSchema(t)
	rapid.Check(t, func(rt *rapid.T) {
		secret := rapid.SampledFrom([]string{"apiKey", "apiSecret"}).Draw(rt, "secret")
		plain := rapid.SampledFrom([]string{"region", "team"}).Draw(rt, "plain")
		value := rapid.StringMatching(`misplaced-[a-z]{8}`).Draw(rt, "value")

		_, refusal := schema.Join(providercatalog.Fields{Values: map[string]string{secret: value}, Secrets: map[string]string{plain: value}})

		require.NotNil(rt, refusal)
		refused := lo.Map(refusal.Fields, func(field validation.FieldRefusal, _ int) string { return field.Name })
		assert.Equal(rt, []string{"values." + secret, "secrets." + plain}, refused)
		// Detail names the fields alone when several are refused; the answer carries each one's messages.
		said := refusal.Reasons().In(i18n.English)
		assert.Contains(rt, said, "is a secret: send it in `secrets`")
		assert.Contains(rt, said, "is not a secret: send it in `values`")
		assert.NotContains(rt, said, value)
	})
}
