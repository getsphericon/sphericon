package credentials_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/credentials"
)

func TestAGeneratedCredentialParsesBackIntoItsParts(t *testing.T) {
	for _, kind := range []credentials.Kind{credentials.APIToken, credentials.ServiceCredential} {
		issued := kind.Generate()
		assert.Regexp(t, `^[a-z0-9]{12}$`, issued.Prefix)
		assert.Regexp(t, `^[A-Za-z0-9_-]{40}$`, issued.Secret)

		parsed := kind.Parse(issued.Value)
		require.NotNil(t, parsed)
		assert.Equal(t, issued.Parts, *parsed)
	}
}

func TestGeneratedPrefixesDrawFromTheWholeAlphabetOnly(t *testing.T) {
	seen := map[rune]bool{}
	for range 200 {
		prefix := credentials.APIToken.Generate().Prefix
		assert.Regexp(t, `^[a-z0-9]{12}$`, prefix)
		for _, c := range prefix {
			seen[c] = true
		}
	}
	drawn := slices.Sorted(maps.Keys(seen))
	assert.Equal(t, []rune("0123456789abcdefghijklmnopqrstuvwxyz"), drawn, "every character turns up")
}

func TestACredentialValueIsItsTagThenItsParts(t *testing.T) {
	value := credentials.APIToken.Value("prefix", "secret")
	assert.Equal(t, "omtk_prefix_secret", value)

	service := credentials.ServiceCredential.Value("prefix", "secret")
	assert.Equal(t, "smsc_prefix_secret", service)
}

func TestParseRejectsMalformedValues(t *testing.T) {
	prefix, secret := strings.Repeat("p", 12), strings.Repeat("s", 40)
	require.NotNil(t, credentials.APIToken.Parse("omtk_"+prefix+"_"+secret), "the well-formed base of the cases below")
	for _, bad := range []string{
		"", "omtk", "omtk_" + prefix, "xxxx_" + prefix + "_" + secret, "omtk__" + secret,
		"omtk_" + strings.ToUpper(prefix) + "_" + secret,
		"omtk_" + prefix + "_" + secret[1:] + " ",
		"omtk_" + prefix[1:] + "_" + secret, "omtk_" + prefix + "p_" + secret,
		"omtk_" + prefix + "_" + secret[1:], "omtk_" + prefix + "_" + secret + "s",
	} {
		assert.Nil(t, credentials.APIToken.Parse(bad), "%q", bad)
	}
}

func TestGeneratedPrefixesAndSecretsDrawFromTheWholeAlphabetOnly(t *testing.T) {
	prefixChars, secretChars := map[rune]bool{}, map[rune]bool{}
	for range 300 {
		issued := credentials.APIToken.Generate()
		prefix, secret := issued.Prefix, issued.Secret
		assert.Regexp(t, `^[a-z0-9]{12}$`, prefix)
		assert.Regexp(t, `^[A-Za-z0-9_-]{40}$`, secret)
		for _, c := range prefix {
			prefixChars[c] = true
		}
		for _, c := range secret {
			secretChars[c] = true
		}
	}
	prefixAlphabet := slices.Sorted(maps.Keys(prefixChars))
	secretAlphabet := slices.Sorted(maps.Keys(secretChars))
	assert.Equal(t, []rune("0123456789abcdefghijklmnopqrstuvwxyz"), prefixAlphabet)
	assert.Equal(t, []rune("-0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ_abcdefghijklmnopqrstuvwxyz"), secretAlphabet)
}

func TestAPITokenAndServiceCredentialDoNotParseAsEachOther(t *testing.T) {
	issued := credentials.ServiceCredential.Generate()
	token := credentials.APIToken.Value(issued.Prefix, issued.Secret)

	assert.Nil(t, credentials.APIToken.Parse(issued.Value))
	assert.Nil(t, credentials.ServiceCredential.Parse(token))
}

func TestSecretHashVerifiesOnlyTheOriginal(t *testing.T) {
	hash := credentials.HashSecret("s3cret")
	assert.NotEqual(t, "s3cret", hash)
	assert.True(t, credentials.VerifySecret("s3cret", hash))
	assert.False(t, credentials.VerifySecret("other", hash))
	assert.False(t, credentials.VerifySecret("s3cret", "not-a-sha256-hex"))
	assert.False(t, credentials.VerifySecret("s3cret", ""))
}

func TestWorkspaceKeysAreTypedAndUnique(t *testing.T) {
	collect := credentials.GenerateCollectKey()
	ingest := credentials.GenerateIngestKey()
	assert.Regexp(t, `^omck_[A-Za-z0-9_-]{40}$`, collect)
	assert.Regexp(t, `^omik_[A-Za-z0-9_-]{40}$`, ingest)

	again := credentials.GenerateCollectKey()
	assert.NotEqual(t, collect, again)
}

func TestPasswordHashVerifiesOnlyTheOriginal(t *testing.T) {
	hash, err := credentials.NewHasher().Hash("correct horse")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(hash, "$argon2id$"))
	assert.True(t, credentials.VerifyPassword(hash, "correct horse"))
	assert.False(t, credentials.VerifyPassword(hash, "wrong"))
	assert.False(t, credentials.VerifyPassword("not-a-phc-hash", "correct horse"), "an undecodable hash never matches")
	assert.False(t, credentials.VerifyPassword("", ""))
}
