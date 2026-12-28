// Package credentials generates, hashes and verifies the secrets the application issues or accepts:
// passwords, API tokens, service credentials and recovery codes.
package credentials

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"math/big"
	"regexp"
)

// Kind is a credential its holder presents as `<tag>_<prefix>_<secret>`: an API token (`omtk`), an
// Organization token (`omot`) or a Service credential (`smsc`). The prefix is the public half, by which the credential is looked
// up; the secret is stored only by its hash (HashSecret). The tags differ, so a value of one kind
// never parses as the other.
type Kind struct {
	tag string
	// re matches a value of the kind and captures its prefix and its secret. Both have exactly the
	// generated length, so a value of any other shape is refused before it costs a database lookup.
	re *regexp.Regexp
}

// The kinds of credential the application issues.
var (
	// APIToken is a Workspace's API token, a Personal token or an Agent connection (ADR 0061).
	APIToken = newKind("omtk")
	// OrganizationToken is an Organization's token (ADR 0412): the API token's format under a tag of
	// its own, so one is never taken for the other.
	OrganizationToken = newKind("omot")
	// ServiceCredential is a credential of a service that calls the Service API.
	ServiceCredential = newKind("smsc")
	// EventSourceKey is the Key of an Event source (ADR 0236), sent as a bearer by a customer data
	// platform.
	EventSourceKey = newKind("omes")
)

const (
	collectKeyTag = "omck"
	ingestKeyTag  = "omik"

	prefixAlphabet = "0123456789abcdefghijklmnopqrstuvwxyz"
	prefixLen      = 12
	secretLen      = 40
)

func newKind(tag string) Kind {
	return Kind{tag: tag, re: regexp.MustCompile(fmt.Sprintf(`^%s_([a-z0-9]{%d})_([A-Za-z0-9_-]{%d})$`,
		regexp.QuoteMeta(tag), prefixLen, secretLen))}
}

// Parts are the two halves of a credential's value.
type Parts struct {
	Prefix string
	Secret string
}

// Issued is a credential just generated: its parts, which are stored (the secret by its hash), and
// the value its holder is shown once.
type Issued struct {
	Parts

	Value string
}

// Generate draws a new credential of the kind.
func (k Kind) Generate() Issued {
	parts := Parts{Prefix: generatePrefix(), Secret: GenerateTokenSecret()}
	return Issued{Parts: parts, Value: k.Value(parts.Prefix, parts.Secret)}
}

// Value is what the holder of a credential of the kind with these parts presents.
func (k Kind) Value(prefix, secret string) string {
	return k.tag + "_" + prefix + "_" + secret
}

// Parse splits a presented value into its parts; nil when the value is not shaped like a
// credential of the kind.
func (k Kind) Parse(value string) *Parts {
	m := k.re.FindStringSubmatch(value)
	if m == nil {
		return nil
	}
	return &Parts{Prefix: m[1], Secret: m[2]}
}

// generatePrefix returns prefixLen random characters of [a-z0-9]: the public half of a credential.
// They are drawn uniformly and independently with crypto/rand.Int. Like crypto/rand.Text it returns
// no error: crypto/rand.Reader never fails (the runtime aborts if the system source does), and that
// is rand.Int's only error for a positive size.
func generatePrefix() string {
	size := big.NewInt(int64(len(prefixAlphabet)))
	out := make([]byte, prefixLen)
	for i := range out {
		k, err := rand.Int(rand.Reader, size)
		if err != nil {
			panic(err)
		}
		out[i] = prefixAlphabet[k.Int64()]
	}
	return string(out)
}

// GenerateTokenSecret returns secretLen URL-safe base64 characters. secretLen is a multiple of
// 4, so the random bytes fill every character and the last one carries no zero padding bits. It
// is the secret of a credential of every Kind, and the whole of a random token that is looked up
// by its hash (an Invitation's, a Binding's, a download link's). It returns no error:
// crypto/rand.Read never fails (the runtime aborts if the system source does).
func GenerateTokenSecret() string {
	b := make([]byte, base64.RawURLEncoding.DecodedLen(secretLen))
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// GenerateCollectKey returns a per-workspace collect write-key (x-collect-key).
func GenerateCollectKey() string {
	return prefixedKey(collectKeyTag)
}

// GenerateIngestKey returns an Integration's hook key (POST /hooks/{key}): the
// address of one Integration's inbound provider callbacks, which also names its
// Workspace. Unlike the collect key it is never exposed in the browser tracker.
func GenerateIngestKey() string {
	return prefixedKey(ingestKeyTag)
}

// prefixedKey returns `<tag>_<secret>` with a fresh secret. A collect or an ingest key has no
// prefix: it is looked up by its whole value and never parsed, so it is no Kind.
func prefixedKey(tag string) string {
	return tag + "_" + GenerateTokenSecret()
}

// HashSecret is the stored form of a generated secret: its SHA-256 hex.
// The secret is 240 random bits, so a fast unsalted hash is enough, and it is checked on every request,
// where a slow password hash would be a cost with no gain.
func HashSecret(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

// VerifySecret reports whether secret hashes to the stored hash, in constant time.
func VerifySecret(secret, hash string) bool {
	return subtle.ConstantTimeCompare([]byte(HashSecret(secret)), []byte(hash)) == 1
}
