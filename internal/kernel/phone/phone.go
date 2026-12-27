// Package phone reads a phone number as the E.164 form a Contact's phone is stored in (ADR 0075):
// one person, one key, so one consent and one opt-out. It is pure: every door that sets a phone
// (the contacts module, its migration) calls Normalize.
package phone

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"regexp"
	"strings"

	"entgo.io/ent/dialect/sql"
	"github.com/nyaruka/phonenumbers/v2"
)

var (
	// ErrInvalid is a value that is no phone number of any country.
	ErrInvalid = errors.New("phone: not a phone number")
	// ErrCountryRequired is a number without a country code read with no (known) country.
	ErrCountryRequired = errors.New("phone: a number without a country code needs a country")
	// ErrExtension is a number with an extension: E.164 has none, and a text cannot reach one.
	ErrExtension = errors.New("phone: a number with an extension")
)

// E164Pattern is the form Normalize returns: a plus, a country code that does not start with zero
// and at most fifteen digits in all (ITU-T E.164).
const E164Pattern = `^\+[1-9]\d{1,14}$`

var e164 = regexp.MustCompile(E164Pattern)

// IsE164 reports whether s has the form E164Pattern states: the one test of a number already in
// E.164, such as a stored Destination or a sender number.
func IsE164(s string) bool { return e164.MatchString(s) }

// internationalPrefix is the ITU's international call prefix, used in most countries; a number
// written with it ("0049 30 …") is read as international whatever the Contact's country.
const internationalPrefix = "00"

// Normalize returns raw in E.164 (`+14155550100`). A number without a country code is read with
// country, an ISO 3166-1 alpha-2 code ("" when there is none). It refuses with ErrCountryRequired
// a number that needs a country it lacks, with ErrExtension one with an extension, and with
// ErrInvalid anything else that is not a valid number of its country.
func Normalize(raw, country string) (string, error) {
	raw = strings.TrimSpace(raw)
	region := strings.ToUpper(strings.TrimSpace(country))
	n, err := phonenumbers.Parse(raw, region)
	if err != nil || !phonenumbers.IsValidNumber(n) {
		if rest, ok := strings.CutPrefix(raw, internationalPrefix); ok {
			n, err = phonenumbers.Parse("+"+rest, "")
		}
	}
	switch {
	case errors.Is(err, phonenumbers.ErrInvalidCountryCode):
		return "", ErrCountryRequired
	case err != nil, !phonenumbers.IsValidNumber(n):
		return "", ErrInvalid
	case n.GetExtension() != "":
		return "", ErrExtension
	}
	return phonenumbers.Format(n, phonenumbers.E164), nil
}

// Country is the ISO 3166-1 alpha-2 country of the E.164 number, "" when it has none: a number of
// no country (a global service number) or one that does not parse.
func Country(number string) string {
	n, err := phonenumbers.Parse(number, "")
	if err != nil {
		return ""
	}
	return countryOf(n)
}

// unknownRegion is CLDR's code for no known region, which the library answers with and does not
// export (its upgrading guide says to keep a copy).
const unknownRegion = "ZZ"

// countryOf is Country of a number already parsed.
func countryOf(n *phonenumbers.PhoneNumber) string {
	switch region := phonenumbers.GetRegionCodeForNumber(n); region {
	case unknownRegion, phonenumbers.REGION_CODE_FOR_NON_GEO_ENTITY:
		return ""
	default:
		return region
	}
}

// Hash is the form a number takes on the opt-outs and Suppressions that outlive the Contact whose
// phone it was (ADR 0021): the lowercase hex SHA-256 of the E.164 number, the value the Erasure
// record keeps as the phone's hash. The eligibility layers on sms match a stored number by it too,
// so the refusal holds when the person comes back with the number. A phone number is guessable, so
// the hash keeps the number out of the rows, not out of reach.
func Hash(number string) string {
	sum := sha256.Sum256([]byte(number))
	return hex.EncodeToString(sum[:])
}

var hash = regexp.MustCompile(`^[0-9a-f]{64}$`)

// IsHash reports whether s is the Hash of a number, which no number in E.164 reads as.
func IsHash(s string) bool { return hash.MatchString(s) }

// Erased is what a row kept by destination holds once the number is erased: its Hash, or
// destination itself when it is one already.
func Erased(destination string) string {
	if IsHash(destination) {
		return destination
	}
	return Hash(destination)
}

// KeyedBy is whether the key column of a row kept by a number holds the number that number writes,
// as it is or as its Hash: Hash in SQL, for a query that matches a refusal kept by the number or, once
// its Contact was erased, by the hash. column names the key column and number renders the
// number's SQL (a column of an outer query, or a bound value), both when the query is built, so
// they are quoted in its dialect.
func KeyedBy(column func() string, number func(*sql.Builder)) *sql.Predicate {
	// raw sql: SQL has no form of Hash an ent predicate states; the number side is a correlation.
	return sql.P(func(b *sql.Builder) {
		b.WriteString(column()).WriteString(" IN (")
		number(b)
		b.WriteString(", ")
		b.Join(HashSQL(number))
		b.WriteString(")")
	})
}

// HashedIn is whether the column hashed holds the Hash of the number in the column number, both
// columns of the statement: a row kept by the hash of another row's number, its twin.
func HashedIn(hashed, number string) *sql.Predicate {
	// raw sql: SQL has no form of Hash an ent predicate states; both sides are columns.
	return sql.P(func(b *sql.Builder) {
		b.Ident(hashed).WriteString(" = ")
		b.Join(HashSQL(func(b *sql.Builder) { b.Ident(number) }))
	})
}

// HashSQL is Hash in SQL of the number that number renders (a column, or a bound value): what an
// Erasure rekeys a row kept by the number to, and what KeyedBy matches a refusal kept by it.
func HashSQL(number func(*sql.Builder)) sql.Querier {
	// raw sql: SQL has no form of Hash an ent predicate states.
	return sql.ExprFunc(func(b *sql.Builder) {
		b.WriteString("encode(sha256(convert_to(")
		number(b)
		b.WriteString(", 'UTF8')), 'hex')")
	})
}
