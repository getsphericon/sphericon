package emailblocks

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"

	// easement:disable-next-line dependency -- leaves with #2662 (ADR 0253)
	"github.com/getsphericon/sphericon/internal/kernel/liquid"
)

// formats are the custom formats of the schemas, each a rule a pattern cannot say or a person
// could not read, with its refusal in words. A value of another type passes: its type is the
// schema's to refuse.
var formats = []*jsonschema.Format{
	{Name: formatLinkURL, Validate: onString(func(v string) error { return checkURL(v, formatLinkURL) })},
	{Name: formatImageURL, Validate: onString(func(v string) error { return checkURL(v, formatImageURL) })},
	{Name: formatVariableName, Validate: onString(checkVariableName)},
}

// formatError is why a format refuses a value: a sentence a person reads, which the refusal
// carries as it is.
type formatError string

func (r formatError) Error() string { return string(r) }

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
	return formatError(fmt.Sprintf("The variable's name %s is not a Liquid name: write a name such as first_name or a dotted path such as event.action, letters, digits, _ and - only.", show(name)))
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
	schemes, what := linkSchemes, "The address"
	if format == formatImageURL {
		schemes, what = imageSchemes, "The image's address"
		if value == "" {
			return nil
		}
	}
	if value == "" {
		return formatError("The address is empty: write the absolute URL it opens.")
	}
	plain, inside := splitTags(value)
	if unsafeInURL.MatchString(plain) || unsafeInLiquid.MatchString(inside) {
		return formatError(fmt.Sprintf("%s %s holds a space, a control character, a quote or an angle bracket; write the URL without any.", what, show(value)))
	}
	if !allowedAddress(value, plain, schemes) {
		return formatError(fmt.Sprintf("%s %s must be an absolute URL starting with %s, or begin with a {{ variable }}.", what, show(value), quoted(prefixed(schemes))))
	}
	return nil
}

// splitTags is an address with each of its Liquid tags (which Liquid replaces at send, found as
// liquid.Spans does, as the editor's check finds them) replaced by an "x", and the tags joined.
func splitTags(value string) (plain, inside string) {
	var outside, tags strings.Builder
	last := 0
	for _, s := range liquid.Spans(value) {
		outside.WriteString(value[last:s[0]])
		outside.WriteString("x")
		tags.WriteString(value[s[0]:s[1]])
		last = s[1]
	}
	outside.WriteString(value[last:])
	return outside.String(), tags.String()
}

// outputsLead is the length of the Liquid outputs (`{{ … }}`) an address begins with.
func outputsLead(value string) int {
	at := 0
	for strings.HasPrefix(value[at:], "{{") {
		end := liquid.End(value, at)
		if end == -1 {
			break
		}
		at = end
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
