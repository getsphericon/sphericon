package emailblocksrender

import (
	"fmt"
	"strings"

	"github.com/samber/lo"
)

// Kind names what a Violation refuses, so that a reader of another language can word it from the
// Violation's Args; its Reason is the English wording. A failure this package has no words of its
// own for has no Kind.
type Kind string

// The kinds of a Violation, each with the Args of its template.
const (
	KindDocumentTooLarge        Kind = "DocumentTooLarge"
	KindNotJSON                 Kind = "NotJSON"
	KindTooDeep                 Kind = "TooDeep"
	KindTooManyNodes            Kind = "TooManyNodes"
	KindMissing                 Kind = "Missing"
	KindUnknownKey              Kind = "UnknownKey"
	KindType                    Kind = "Type"
	KindValue                   Kind = "Value"
	KindOneOf                   Kind = "OneOf"
	KindMinimum                 Kind = "Minimum"
	KindMaximum                 Kind = "Maximum"
	KindMaxLength               Kind = "MaxLength"
	KindColor                   Kind = "Color"
	KindFont                    Kind = "Font"
	KindBlank                   Kind = "Blank"
	KindVariableName            Kind = "VariableName"
	KindVariableFallback        Kind = "VariableFallback"
	KindLiquidInText            Kind = "LiquidInText"
	KindAddressEmpty            Kind = "AddressEmpty"
	KindAddressUnsafe           Kind = "AddressUnsafe"
	KindImageAddressUnsafe      Kind = "ImageAddressUnsafe"
	KindAddressNotAbsolute      Kind = "AddressNotAbsolute"
	KindImageAddressNotAbsolute Kind = "ImageAddressNotAbsolute"
)

// The names of the Args: Got is the value refused, Want what the schema asks for, Limit the bound
// it passes.
const (
	ArgGot   = "Got"
	ArgWant  = "Want"
	ArgLimit = "Limit"
)

// reasons is the English wording of each Kind, its Args named in braces.
var reasons = map[Kind]string{
	KindDocumentTooLarge:        "The document is {Bytes} bytes and the limit is {Limit}.",
	KindNotJSON:                 "The document is not valid JSON: {Detail}.",
	KindTooDeep:                 "The document nests deeper than {Limit} levels here, the limit.",
	KindTooManyNodes:            "The document has more than {Limit} blocks and inline content in all, the limit.",
	KindMissing:                 "Missing: this is required.",
	KindUnknownKey:              "Unknown key {Key}. The keys here are {Allowed}.",
	KindValue:                   "Must be {Want}, got {Got}.",
	KindOneOf:                   "Must be one of {Want}, got {Got}.",
	KindMinimum:                 "Must be at least {Limit}, got {Got}.",
	KindMaximum:                 "Must be at most {Limit}, got {Got}.",
	KindMaxLength:               "Must be at most {Limit} characters, got {Got}.",
	KindColor:                   "A color is written #rrggbb, got {Got}.",
	KindFont:                    "A font is a CSS font-family list of web-safe families, such as \"Arial, Helvetica, sans-serif\": letters, digits, spaces, commas and hyphens, got {Got}.",
	KindBlank:                   "Must not be blank.",
	KindVariableName:            "The variable's name {Got} is not a Liquid name: write a name such as first_name or a dotted path such as event.action, letters, digits, _ and - only.",
	KindVariableFallback:        "The fallback {Got} holds a double quote, a backslash, a brace or a line break; write plain text without any.",
	KindLiquidInText:            "A text holds no {{ or {%: insert a variable instead.",
	KindAddressEmpty:            "The address is empty: write the absolute URL it opens.",
	KindAddressUnsafe:           "The address {Got} holds a space, a control character, a quote or an angle bracket; write the URL without any.",
	KindImageAddressUnsafe:      "The image's address {Got} holds a space, a control character, a quote or an angle bracket; write the URL without any.",
	KindAddressNotAbsolute:      "The address {Got} must be an absolute URL starting with {Schemes}, or begin with a {{ variable }}.",
	KindImageAddressNotAbsolute: "The image's address {Got} must be an absolute URL starting with {Schemes}, or begin with a {{ variable }}.",
}

// refusal is why one value is refused: a Kind with its Args, or the words of a failure that has
// none. It is the error a format of formats.go refuses with.
type refusal struct {
	kind Kind
	args map[string]any
	text string
}

func refuse(kind Kind, args map[string]any) refusal { return refusal{kind: kind, args: args} }

// Error is the refusal in English.
func (r refusal) Error() string {
	if r.kind == "" {
		return r.text
	}
	if r.kind == KindType {
		want, _ := r.args[ArgWant].([]string)
		got, _ := r.args[ArgGot].(string)
		return fmt.Sprintf("Must be %s, got %s.", strings.Join(lo.Map(want, func(t string, _ int) string { return typeName(t) }), " or "), typeName(got))
	}
	pairs := make([]string, 0, 2*len(r.args))
	for name, value := range r.args {
		pairs = append(pairs, "{"+name+"}", fmt.Sprint(value))
	}
	return strings.NewReplacer(pairs...).Replace(reasons[r.kind])
}

// typeName is a JSON type as a reason names it.
func typeName(t string) string {
	switch t {
	case jsonInteger:
		return "a whole number"
	case jsonBoolean:
		return "true or false"
	case jsonArray, jsonObject:
		return "an " + t
	}
	return "a " + t
}
