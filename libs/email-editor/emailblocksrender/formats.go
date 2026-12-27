package emailblocksrender

import (
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/getsphericon/sphericon/libs/liquid"
)

// formats are the custom formats of the schemas, each a rule a pattern cannot say or a person
// could not read, with its refusal in words. A value of another type passes: its type is the
// schema's to refuse.
var formats = []*jsonschema.Format{
	{Name: formatLinkURL, Validate: onString(func(v string) error { return checkURL(v, formatLinkURL) })},
	{Name: formatImageURL, Validate: onString(func(v string) error { return checkURL(v, formatImageURL) })},
	{Name: formatVariableName, Validate: onString(checkVariableName)},
	{Name: formatVariableFallback, Validate: onString(checkVariableFallback)},
	{Name: formatEmailText, Validate: onString(checkEmailText)},
}

func onString(check func(string) error) func(any) error {
	return func(v any) error {
		s, ok := v.(string)
		if !ok {
			return nil
		}
		return check(s)
	}
}

// variableNamePattern is a variable's name: a Liquid variable, a name or a dotted path of names
// (first_name, event.action, awaited.signup.action), each name the ASCII part of a Liquid
// identifier. A name is written into the body as Liquid code ({{ name }}), so nothing else, not a
// space, a filter or a brace, may be in it.
var variableNamePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*(\.[A-Za-z_][A-Za-z0-9_-]*)*$`)

func checkVariableName(name string) error {
	if variableNamePattern.MatchString(name) {
		return nil
	}
	return refuse(KindVariableName, map[string]any{ArgGot: show(name)})
}

// checkVariableFallback refuses what the fallback's Liquid string cannot hold as typed: a double
// quote would end it, a backslash escapes what follows it, and a brace or a line break would end or
// break its tag.
func checkVariableFallback(fallback string) error {
	if strings.ContainsAny(fallback, "\"\\{}\r\n") {
		return refuse(KindVariableFallback, map[string]any{ArgGot: show(fallback)})
	}
	return nil
}

// checkEmailText refuses Liquid typed into a text: what differs per recipient is a variable
// (ADR 0391). Nothing is parsed; the two characters that open a tag are enough.
func checkEmailText(text string) error {
	if strings.Contains(text, "{{") || strings.Contains(text, "{%") {
		return refuse(KindLiquidInText, nil)
	}
	return nil
}

var (
	// schemePrefix is a URL's scheme with its colon.
	schemePrefix = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)
	// unsafeInURL are the characters a URL is refused for outside a Liquid tag: white space and
	// control characters, which hide a scheme (java\tscript:), and those that would end the
	// attribute it is written into.
	unsafeInURL = regexp.MustCompile(`[\x00-\x20\x7f"<>]`)
	// unsafeInLiquid are those refused inside a Liquid tag, which keeps its spaces.
	unsafeInLiquid = regexp.MustCompile(`[\x00-\x1f\x7f"<>]`)
)

// checkURL holds the address of a link, a button or an image to an absolute URL of an allowed
// scheme, or to one that begins with a Liquid output tag. An image's may be empty: an image not
// chosen yet.
func checkURL(value, format string) error {
	schemes, unsafe, relative := linkSchemes, KindAddressUnsafe, KindAddressNotAbsolute
	if format == formatImageURL {
		schemes, unsafe, relative = imageSchemes, KindImageAddressUnsafe, KindImageAddressNotAbsolute
		if value == "" {
			return nil
		}
	}
	if value == "" {
		return refuse(KindAddressEmpty, nil)
	}
	plain, inside := splitTags(value)
	if unsafeInURL.MatchString(plain) || unsafeInLiquid.MatchString(inside) {
		return refuse(unsafe, map[string]any{ArgGot: show(value)})
	}
	if !allowedAddress(value, plain, schemes) {
		return refuse(relative, map[string]any{ArgGot: show(value), "Schemes": quoted(prefixed(schemes))})
	}
	return nil
}

// splitTags is an address with each of its Liquid tags (which Liquid replaces at send, found as
// liquid.Split does, as the editor's check finds them) replaced by an "x", and the tags joined.
func splitTags(value string) (plain, inside string) {
	var outside, tags strings.Builder
	for _, piece := range liquid.Split(value) {
		if piece.Kind == liquid.Text {
			outside.WriteString(piece.Source)
			continue
		}
		tags.WriteString(piece.Source)
		outside.WriteString("x")
	}
	return outside.String(), tags.String()
}

// outputsLead is the length of the Liquid outputs (`{{ … }}`) an address begins with.
func outputsLead(value string) int {
	at := 0
	for _, piece := range liquid.Split(value) {
		if piece.Kind != liquid.Output {
			break
		}
		at += len(piece.Source)
	}
	return at
}

// allowedAddress says whether an address, plain with its Liquid tags replaced, is an absolute URL of
// one of schemes. An address that begins with Liquid (a variable of the whole URL, or of its start)
// is known only at send; whatever scheme follows the tags is still held to the list.
func allowedAddress(value, plain string, schemes []string) bool {
	if rest := value[outputsLead(value):]; rest != value {
		scheme := strings.ToLower(strings.TrimSuffix(schemePrefix.FindString(rest), ":"))
		return scheme == "" || slices.Contains(schemes, scheme)
	}
	scheme := strings.ToLower(strings.TrimSuffix(schemePrefix.FindString(plain), ":"))
	parsed, err := url.Parse(plain)
	webWithoutHost := (scheme == "http" || scheme == "https") && (err != nil || parsed.Host == "")
	return slices.Contains(schemes, scheme) && !webWithoutHost
}
