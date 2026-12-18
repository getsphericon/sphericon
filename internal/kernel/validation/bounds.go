package validation

import (
	"math"
	"regexp"
	"sync"
	"unicode/utf8"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
)

// The placeholders a bound's refusal fills: the field, and the bound it passed.
const (
	argField = "Field"
	argMin   = "Min"
	argMax   = "Max"
	// argNameMax is the bound of a User's name, which errors.name_invalid names.
	argNameMax = "NameMax"
)

// The refusals of a value outside a bound of the contract (package bounds), each reported against
// the request field it names and worded with the bound.
var (
	ErrTooShort        = Refuse("validation: too short", i18n.ErrorsTooShort)
	ErrTooLong         = Refuse("validation: too long", i18n.ErrorsTooLong)
	ErrOutOfRange      = Refuse("validation: out of range", i18n.ErrorsOutOfRange)
	ErrTooSmall        = Refuse("validation: too small", i18n.ErrorsTooSmall)
	ErrTooMany         = Refuse("validation: too many items", i18n.ErrorsTooMany)
	ErrTooFew          = Refuse("validation: too few items", i18n.ErrorsTooFew)
	ErrPatternMismatch = Refuse("validation: does not match the pattern", i18n.ErrorsPatternMismatch)
)

// Length refuses value on field when it has fewer than lo or more than hi characters (the
// contract's minLength and maxLength count characters); lo 0 sets no lower bound.
func Length(field, value string, lo, hi int) error {
	return lengthRefusal(field, value, lo, hi, true)
}

// HeaderLength is Length for a request header: the refusal names the header in its message and
// reports no field, since a header is no part of the body a JSON Pointer points into (ADR 0222),
// as the refusal of an unreadable If-Match reports none.
func HeaderLength(header, value string, lo, hi int) error {
	return lengthRefusal(header, value, lo, hi, false)
}

func lengthRefusal(name, value string, lo, hi int, field bool) error {
	n := utf8.RuneCountInString(value)
	var r *RefusalError
	switch {
	case n < lo:
		r = ErrTooShort.Args(map[string]any{argField: name, argMin: lo})
	case n > hi:
		r = ErrTooLong.Args(map[string]any{argField: name, argMax: hi})
	default:
		return nil
	}
	if field {
		return r.On(name)
	}
	return r
}

// MaxLength is Length with no lower bound.
func MaxLength(field, value string, hi int) error { return Length(field, value, 0, hi) }

// MinLength is Length with no upper bound: a value the owner normalizes before it judges the rest,
// whose raw length says nothing about the stored one.
func MinLength(field, value string, lo int) error { return Length(field, value, lo, math.MaxInt) }

// Range refuses value on field when it is below lo or above hi.
func Range(field string, value, lo, hi int) error {
	if value < lo || value > hi {
		return ErrOutOfRange.On(field).Args(map[string]any{argField: field, argMin: lo, argMax: hi})
	}
	return nil
}

// Min refuses value on field when it is below lo: a range with no upper bound.
func Min(field string, value, lo int) error {
	if value < lo {
		return ErrTooSmall.On(field).Args(map[string]any{argField: field, argMin: lo})
	}
	return nil
}

// Items refuses a list of n items on field when it holds fewer than lo or more than hi; lo 0 sets
// no lower bound.
func Items(field string, n, lo, hi int) error {
	if n < lo {
		return ErrTooFew.On(field).Args(map[string]any{argField: field, argMin: lo})
	}
	if n > hi {
		return ErrTooMany.On(field).Args(map[string]any{argField: field, argMax: hi})
	}
	return nil
}

// MinItems is Items with no upper bound.
func MinItems(field string, n, lo int) error { return Items(field, n, lo, math.MaxInt) }

// patterns are the compiled patterns of the contract, by their source.
var patterns sync.Map

// compiled is the contract's pattern compiled once; a pattern the contract declares always compiles.
func compiled(pattern string) *regexp.Regexp {
	if re, ok := patterns.Load(pattern); ok {
		if r, isRe := re.(*regexp.Regexp); isRe {
			return r
		}
	}
	re := regexp.MustCompile(pattern)
	patterns.Store(pattern, re)
	return re
}

// Pattern refuses value on field when the contract's pattern does not match it.
func Pattern(field, value, pattern string) error {
	if !compiled(pattern).MatchString(value) {
		return PatternRefusal(field)
	}
	return nil
}

// PatternRefusal names the field whose value a parser refused for its shape.
func PatternRefusal(field string) error {
	return ErrPatternMismatch.On(field).Args(map[string]any{argField: field})
}
