package response

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/ogen-go/ogen/ogenerrors"
	"github.com/ogen-go/ogen/validate"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// UnknownProperty is the field error of a property the contract does not declare: a request body
// is a closed object at every depth (ADR 0148).
const UnknownProperty = "unknown property: the contract does not declare it"

// FieldRequired is the field error of a property the contract requires and the body leaves out.
const FieldRequired = "field required"

// The messages of ogen's generated decoders: each object level wraps the error of a field it
// decodes as `decode field "<name>"`, and a closed object refuses a key it does not know as
// `unexpected field "<name>"`. The names are Go-quoted.
var (
	decodeFieldMessage     = regexp.MustCompile(`^decode field ("(?:[^"\\]|\\.)*")$`)
	unexpectedFieldMessage = regexp.MustCompile(`^unexpected field ("(?:[^"\\]|\\.)*")$`)
)

// undecodedProperty is the field a decoding error is about: the JSON Pointer of the request body
// property, the catalog's code for the failure and the reason it is refused: UnknownProperty for a
// property the contract does not declare, FieldRequired for one it requires and the body leaves
// out, the decoder's own message for a value it cannot read (a wrong type). It is nil when err is
// no request decoding error or names no property. The decoders name the object keys only; the item
// of each array on the way is found by decoding the body again (locate), with the decoder of the
// operation the surface's Middleware keeps, and a failure it cannot place keeps the keys alone.
func undecodedProperty(ctx context.Context, err error) *FieldFailure {
	request, ok := errors.AsType[*ogenerrors.DecodeRequestError](err)
	if !ok {
		return nil
	}
	keys, reason, found := propertyOf(err, nil)
	if !found {
		return nil
	}
	steps := make([]step, 0, len(keys))
	for _, key := range keys {
		steps = append(steps, step{key: key})
	}
	body, isBody := errors.AsType[*ogenerrors.DecodeBodyError](err)
	if decode := decoderOf(ctx, request.OperationName()); isBody && decode != nil {
		if located, ok := locate(ctx, body.Body, failure{keys, reason}, decode); ok {
			steps = located
		}
	}
	code := validation.CodeInvalidType
	switch reason {
	case UnknownProperty:
		code = validation.CodeUnknownProperty
	case FieldRequired:
		code = validation.CodeRequired
	}
	return &FieldFailure{Path: steps, Code: code, Detail: reason}
}

// propertyOf follows err's chain, a joined error into each of its errors, collecting the keys of
// the fields each level decodes, and stops at the first error that ends the chain under a field.
func propertyOf(err error, segments []string) (keys []string, reason string, found bool) {
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		for _, e := range joined.Unwrap() {
			if path, reason, found := propertyOf(e, segments); found {
				return path, reason, true
			}
		}
		return nil, "", false
	}
	if invalid, ok := err.(*validate.Error); ok { //nolint:errorlint // this link only: errors.As would find a deeper one and skip the keys on the way
		// The decoder of an object that lacks a required property ends its chain with the missing
		// names. The chain is followed one link at a time, so the keys above it are not skipped.
		for _, field := range invalid.Fields {
			if errors.Is(field.Error, validate.ErrFieldRequired) {
				return append(slices.Clip(segments), field.Name), FieldRequired, true
			}
		}
	}
	inner := errors.Unwrap(err)
	own := err.Error()
	if inner != nil {
		own = strings.TrimSuffix(own, ": "+inner.Error())
	}
	if name, ok := quoted(unexpectedFieldMessage, own); ok {
		return append(slices.Clip(segments), name), UnknownProperty, true
	}
	if name, ok := quoted(decodeFieldMessage, own); ok {
		segments = append(slices.Clip(segments), name)
	}
	if inner != nil {
		return propertyOf(inner, segments)
	}
	return segments, own, len(segments) > 0
}

// quoted is the Go-quoted name message carries in the only group of pattern.
func quoted(pattern *regexp.Regexp, message string) (string, bool) {
	match := pattern.FindStringSubmatch(message)
	if match == nil {
		return "", false
	}
	name, err := strconv.Unquote(match[1])
	return name, err == nil
}

// ogen's validators report a refused field as a validate.FieldError, whose only path is its Name:
// ogen (v1.25) has no structured path, so the two names below are read from its generated
// validators. TestAValueOutsideTheContractNamesItsPath pins both on a generated type: an upgrade
// of ogen that renames either fails it.

// unionWrapper is the name ogen's validators give the field that holds a union's variant, a
// field of the generated type that is no key of the body.
const unionWrapper = "OneOf"

// itemName is how ogen's validators name the item of an array they refuse: `[<index>]`.
var itemName = regexp.MustCompile(`^\[(\d+)\]$`)

// invalidProperties is the field of each property of a decoded request body the contract's
// validation refuses (a value outside an enum, a range or a pattern), in the order the validators
// report them, by the JSON Pointer of the property (`/condition/entries/1/test/operator`). Unlike a
// decoding error, ogen's validators name every key and every array item on the way, so the body is
// not decoded again. A refused parameter (a `pageSize` over its maximum) is the one field named by
// the parameter. It is empty when err is no validation of a request.
func invalidProperties(err error) []FieldFailure {
	if _, ok := errors.AsType[*ogenerrors.DecodeParamsError](err); ok {
		return invalidParameter(err)
	}
	if _, ok := errors.AsType[*ogenerrors.DecodeRequestError](err); !ok {
		return nil
	}
	// A body that does not decode (a missing required property among them) is undecodedProperty's.
	if _, ok := errors.AsType[*ogenerrors.DecodeBodyError](err); ok {
		return nil
	}
	invalid, ok := errors.AsType[*validate.Error](err)
	if !ok {
		return nil
	}
	return collectInvalid(invalid, nil, nil)
}

// maxInvalidFields is how many refused properties an answer names at most: each carries its whole
// path, and a client corrects the first of them before it sends the body again.
const maxInvalidFields = 50

// invalidParameter is the field of the query, path or header parameter a request's decoding or
// validation refuses (a `pageSize` over its maximum, a `page` under its minimum), named by the
// parameter's own name as the one step of its pointer (`/pageSize`): ogen's DecodeParamError
// carries the name, and the parameter is no property of a body. It is nil when err names no parameter.
func invalidParameter(err error) []FieldFailure {
	param, ok := errors.AsType[*ogenerrors.DecodeParamError](err)
	if !ok {
		return nil
	}
	code := validation.CodeInvalidValue
	if _, isRange := errors.AsType[*validate.Error](param.Err); !isRange {
		code = validation.CodeInvalidType
	}
	return []FieldFailure{{Path: Path{step{key: param.Name}}, Code: code, Detail: param.Err.Error()}}
}

// collectInvalid adds to out the field of each property invalid refuses, the first
// maxInvalidFields of them, under the path steps leads to it.
func collectInvalid(invalid *validate.Error, steps []step, out []FieldFailure) []FieldFailure {
	for _, field := range invalid.Fields {
		if len(out) >= maxInvalidFields {
			return out
		}
		at := steps
		if match := itemName.FindStringSubmatch(field.Name); match != nil {
			index, err := strconv.Atoi(match[1])
			if err != nil {
				continue
			}
			at = append(slices.Clip(steps), step{index: index, item: true})
		} else if field.Name != unionWrapper {
			at = append(slices.Clip(steps), step{key: field.Name})
		}
		if nested, ok := errors.AsType[*validate.Error](field.Error); ok {
			out = collectInvalid(nested, at, out)
			continue
		}
		if len(at) > 0 {
			code := validation.CodeInvalidValue
			if errors.Is(field.Error, validate.ErrFieldRequired) {
				code = validation.CodeRequired
			}
			out = append(out, FieldFailure{Path: at, Code: code, Detail: field.Error.Error()})
		}
	}
	return out
}

// decodeMessages word a property a request body is refused for, in place of the decoder's or the
// validator's diagnostic, which names Go types and is English.
var decodeMessages = map[validation.Code]i18n.ID{
	validation.CodeInvalidType:     i18n.ProblemInvalidType,
	validation.CodeInvalidValue:    i18n.ProblemInvalidValue,
	validation.CodeRequired:        i18n.ProblemFieldRequired,
	validation.CodeUnknownProperty: i18n.ProblemUnknownProperty,
}

// DecodeDetail is the catalog's words in l for a property refused with code, and detail for a code
// it has no words of.
func DecodeDetail(l i18n.Language, code validation.Code, detail string) string {
	if id, worded := decodeMessages[code]; worded {
		return i18n.TIn(l, id, nil)
	}
	return detail
}

// DecodeReason is why a request body does not decode or is outside the contract, in l: each refused
// property by its JSON Pointer. It reports false when err names no property.
func DecodeReason(ctx context.Context, l i18n.Language, err error) (string, bool) {
	fields := invalidProperties(err)
	if bad := undecodedProperty(ctx, err); bad != nil {
		fields = []FieldFailure{*bad}
	}
	reasons := make([]string, len(fields))
	for i, field := range fields {
		reasons[i] = field.Path.Pointer() + ": " + DecodeDetail(l, field.Code, field.Detail)
	}
	return strings.Join(reasons, "; "), len(reasons) > 0
}
