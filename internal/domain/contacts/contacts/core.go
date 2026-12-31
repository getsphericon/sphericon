package contacts

import (
	"maps"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/language"

	"github.com/getsphericon/sphericon/internal/kernel/bounds/contactbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/csvimport"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
)

// reservedKeys are the keys that name an alias key, a core attribute of a Contact or whether its
// email address is verified (ADR 0428), the contract's camelCase names (ADR 0072): a trait of one is
// no Custom field, and no Custom field takes one.
var reservedKeys = map[string]bool{
	fieldname.SubjectID: true, fieldname.Email: true, fieldname.Phone: true,
	fieldname.FirstName: true, fieldname.LastName: true, fieldname.TimeZone: true, fieldname.Country: true,
	fieldname.Locale: true, fieldname.Birthday: true, fieldname.City: true, fieldname.Avatar: true,
	fieldname.EmailVerified: true,
}

// textAttribute reads one text core attribute from a trait or a CSV import's cell: where it goes in
// a Core, the value a string stands for (false when it is no valid value of the attribute), the
// reason an import gives for a cell that is none, and what Live Events says a trait had to be,
// with the attribute's maximum length where the words name one.
type textAttribute struct {
	field    func(*Core) *patch.Field[string]
	value    func(string) (string, bool)
	reason   csvimport.Reason
	expected i18n.ID
	limit    int
}

// boundedText is a text attribute any text of at most limit characters is a value of.
func boundedText(field func(*Core) *patch.Field[string], limit int) textAttribute {
	value := func(s string) (string, bool) { return text(s, limit) }
	return textAttribute{field, value, csvimport.ReasonTooLong, i18n.WarningsLiveExpectedText, limit}
}

// DroppedTrait is a trait of a core attribute, or emailVerified, that was left out as no valid
// value of it: the trait's name and the value that was sent.
type DroppedTrait struct {
	Name  string
	Value any
}

// textAttributes are the text core attributes, by the contract's name of each.
var textAttributes = map[string]textAttribute{
	fieldname.FirstName: boundedText(func(c *Core) *patch.Field[string] { return &c.FirstName }, contactbounds.NameMaxLength),
	fieldname.LastName:  boundedText(func(c *Core) *patch.Field[string] { return &c.LastName }, contactbounds.NameMaxLength),
	fieldname.City:      boundedText(func(c *Core) *patch.Field[string] { return &c.City }, contactbounds.CityMaxLength),
	fieldname.TimeZone: {
		func(c *Core) *patch.Field[string] { return &c.TimeZone }, timeZoneName,
		csvimport.ReasonNotTimeZone, i18n.WarningsLiveExpectedTimeZone, 0,
	},
	fieldname.Country: {
		func(c *Core) *patch.Field[string] { return &c.Country }, countryCode,
		csvimport.ReasonNotCountry, i18n.WarningsLiveExpectedCountry, 0,
	},
	fieldname.Locale: {
		func(c *Core) *patch.Field[string] { return &c.Locale }, localeTag,
		csvimport.ReasonNotLocale, i18n.WarningsLiveExpectedLocale, 0,
	},
	fieldname.Avatar: {
		func(c *Core) *patch.Field[string] { return &c.Avatar }, avatarURL,
		csvimport.ReasonNotImageURL, i18n.WarningsLiveExpectedImageUrl, contactbounds.ImageURLMaxLength,
	},
}

// FromTraits splits the traits of an Identify into the core attributes they assert and the Custom
// fields (ADR 0072). A null trait clears its attribute, a value that is no valid value of it is
// dropped, and a trait of an alias key is dropped too: Identify carries those itself. So is the
// emailVerified trait, which only a server's Identify reads (EmailVerifiedTrait). The traits
// of a core attribute it dropped come out in dropped, ordered by name.
func FromTraits(traits map[string]any) (core Core, fields map[string]any, dropped []DroppedTrait) {
	fields = make(map[string]any, len(traits))
	for _, key := range slices.Sorted(maps.Keys(traits)) {
		value := traits[key]
		var left bool
		switch {
		case !reservedKeys[key]:
			fields[key] = value
		case key == fieldname.Birthday:
			core.Birthday, left = traitOf(value, birthday)
		default:
			if a, ok := textAttributes[key]; ok {
				*a.field(&core), left = traitOf(value, a.value)
			}
		}
		if left {
			dropped = append(dropped, DroppedTrait{Name: key, Value: value})
		}
	}
	return core, fields, dropped
}

// traitOf is the patch a trait makes: null clears, a string read as a valid value sets, anything
// else keeps. left says a value was left out; a blank text is no value, as a CSV import's blank
// cell is none, so it is not one.
func traitOf[T any](value any, read func(string) (T, bool)) (field patch.Field[T], left bool) {
	if value == nil {
		return patch.Clear[T](), false
	}
	s, ok := value.(string)
	if !ok {
		return patch.Keep[T](), true
	}
	v, ok := read(s)
	if !ok {
		return patch.Keep[T](), strings.TrimSpace(s) != ""
	}
	return patch.Set(v), false
}

// guess is a browser's guess read as a valid value, nil when it is none.
func guess(s *string, read func(string) (string, bool)) *string {
	if s == nil {
		return nil
	}
	if v, ok := read(*s); ok {
		return &v
	}
	return nil
}

func (c Core) normalized() Core {
	c.Country = c.Country.Map(canonicalCountry)
	c.Locale = c.Locale.Map(canonicalLocale)
	return c
}

// canonicalCountry is a country code as it is stored: trimmed and in upper case.
func canonicalCountry(s string) string { return strings.ToUpper(strings.TrimSpace(s)) }

// canonicalLocale is a BCP 47 tag in its canonical form (`pt-br` is `pt-BR`); a tag the language
// package cannot read stays as it was given.
func canonicalLocale(s string) string {
	tag, err := language.Parse(s)
	if err != nil {
		return s
	}
	return tag.String()
}

// text is a trimmed text attribute of at most limit characters. Identify's traits are an untyped
// object in the collect contract, so one read from a trait is held to the contacts contract's bound.
func text(s string, limit int) (string, bool) {
	s = strings.TrimSpace(s)
	return s, s != "" && utf8.RuneCountInString(s) <= limit
}

func timeZoneName(s string) (string, bool) {
	s = strings.TrimSpace(s)
	_, err := timezone.Load(s)
	return s, err == nil
}

func countryCode(s string) (string, bool) {
	s = canonicalCountry(s)
	return s, validation.Pattern(fieldname.Country, s, contactbounds.CountryCodePattern) == nil
}

func localeTag(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" || utf8.RuneCountInString(s) > contactbounds.LocaleTagMaxLength {
		return "", false
	}
	tag, err := language.Parse(s)
	if err != nil {
		return "", false
	}
	// The canonical form is held to the contract's pattern too, as the Contact's write is
	// (checked), so a trait the write would refuse is dropped instead.
	canonical := tag.String()
	return canonical, validation.Pattern(fieldname.Locale, canonical, contactbounds.LocaleTagPattern) == nil
}

func avatarURL(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > contactbounds.ImageURLMaxLength || strings.ContainsAny(s, " \t\r\n") {
		return "", false
	}
	u, err := url.Parse(s)
	return s, err == nil && u.Scheme == "https" && u.Host != "" &&
		validation.Pattern(fieldname.Avatar, s, contactbounds.ImageURLPattern) == nil
}

func birthday(s string) (time.Time, bool) {
	d, err := time.Parse(time.DateOnly, strings.TrimSpace(s))
	return d, err == nil
}
