// Package convert holds small generic adapters between the ogen-generated
// Opt*/OptNil* option types and the plain Go pointers that ent setters expect.
// They replace the per-package optNil* helpers that the site and external API
// handlers previously duplicated.
package convert

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/go-faster/jx"

	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
)

// RawMap decodes an ogen Record<unknown> body (map of raw JSON values) into a plain
// map[string]any so value types match what the service layer expects (float64 for
// numbers, bool, nested maps, …). Used for typed custom field values on the wire.
func RawMap[M ~map[string]jx.Raw](m M) map[string]any {
	if m == nil {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		var decoded any
		if err := json.Unmarshal(v, &decoded); err != nil {
			continue
		}
		out[k] = decoded
	}
	return out
}

// RawValue decodes one ogen `unknown` value into a plain value (float64 for a number, bool, string,
// nested maps and lists): nil for none, JSON null and a value that does not decode.
func RawValue(v jx.Raw) any {
	if len(v) == 0 {
		return nil
	}
	var decoded any
	if err := json.Unmarshal(v, &decoded); err != nil {
		return nil
	}
	return decoded
}

// RawOf is a stored value as an ogen `unknown` (the reverse of RawValue): empty for none. A value
// that does not encode is left out.
func RawOf(v any) jx.Raw {
	if v == nil {
		return nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return jx.Raw(b)
}

// NumberMap is RawMap keeping each number as the text that was sent (json.Number): an amount of an
// order Event is checked for its decimal places (ADR 0064), which a float64 would blur.
func NumberMap[M ~map[string]jx.Raw](m M) map[string]any {
	if m == nil {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		dec := json.NewDecoder(bytes.NewReader(v))
		dec.UseNumber()
		var decoded any
		if err := dec.Decode(&decoded); err != nil {
			continue
		}
		out[k] = decoded
	}
	return out
}

// getter is implemented by every ogen Opt*/OptNil* value type.
type getter[T any] interface {
	Get() (T, bool)
}

// PtrVia is a pointer to the option's value mapped through f, nil when it is unset/null: an optional
// enum of a request goes through its Inputs enum method,
// PtrVia(o, c.SignupSource).
func PtrVia[S any, T any, O getter[S]](o O, f func(S) T) *T {
	if v, ok := o.Get(); ok {
		return new(f(v))
	}
	return nil
}

// option is implemented by every ogen Opt*/OptNil* value type: IsSet reports whether the key was
// present, and Get whether it carried a value (an OptNil's explicit null is present, without one).
type option[T any] interface {
	getter[T]
	IsSet() bool
}

// Patch is a request field as a patch field (JSON Merge Patch): an absent key keeps the stored
// value, an explicit null clears it, a value sets it. An Opt that cannot be null never clears.
func Patch[T any, O option[T]](o O) patch.Field[T] {
	v, ok := o.Get()
	return patch.Of(v, o.IsSet(), o.IsSet() && !ok)
}

// StringPatch is Patch for a named string (an EmailAddress, a TimeZoneName), as a plain string.
func StringPatch[T ~string, O option[T]](o O) patch.Field[string] {
	return Patch(o).Map(func(v T) string { return string(v) })
}

// KeyPatch is Patch for an EntityID, as the primary key (Key).
func KeyPatch[T ~string, O option[T]](o O) patch.Field[int64] {
	return Patch(o).Map(Key[T])
}

// IntPatch is Patch for a named int32 (a limit), as an int.
func IntPatch[T ~int32, O option[T]](o O) patch.Field[int] {
	return Patch(o).Map(func(v T) int { return int(v) })
}

// ListPatch is a list field that cannot be null as a patch field: an absent key (a nil slice)
// keeps the stored list, any list (empty included) replaces it.
func ListPatch[S ~[]E, E any](list S) patch.Field[[]E] {
	if list == nil {
		return patch.Keep[[]E]()
	}
	return patch.Set([]E(list))
}

// MapPatch is an opaque object field (a Record of raw JSON values) as a patch field of plain values:
// an absent key keeps, an explicit null clears.
func MapPatch[M ~map[string]jx.Raw, O option[M]](o O) patch.Field[map[string]any] {
	return Patch(o).Map(RawMap[M])
}

// JSONObject is a stored JSON object as the opaque object of a contract; nil for none, or for JSON
// that is not an object.
func JSONObject[M ~map[string]jx.Raw](raw json.RawMessage) M {
	if len(raw) == 0 {
		return nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil
	}
	out := make(M, len(fields))
	for k, v := range fields {
		out[k] = jx.Raw(v)
	}
	return out
}

// BlocksJSON is the document of Email blocks of a write as the JSON the modules check and render
// (ADR 0218); nil when the request names none. An empty array is a document, not an absent one.
func BlocksJSON[D ~[]B, B ~map[string]jx.Raw](doc D, set bool) json.RawMessage {
	if !set {
		return nil
	}
	blocks := make([]map[string]json.RawMessage, len(doc))
	for i, block := range doc {
		blocks[i] = make(map[string]json.RawMessage, len(block))
		for k, v := range block {
			blocks[i][k] = json.RawMessage(v)
		}
	}
	b, err := json.Marshal(blocks)
	if err != nil {
		return nil
	}
	return b
}

// Blocks is a stored document of Email blocks as the contract's; nil for a message with nothing
// written, which has none.
func Blocks[D ~[]B, B ~map[string]jx.Raw](doc json.RawMessage) D {
	if len(doc) == 0 {
		return nil
	}
	var blocks []map[string]json.RawMessage
	if err := json.Unmarshal(doc, &blocks); err != nil {
		return nil
	}
	out := make(D, len(blocks))
	for i, block := range blocks {
		out[i] = make(B, len(block))
		for k, v := range block {
			out[i][k] = jx.Raw(v)
		}
	}
	return out
}

// NilVia is the ogen Nil* value N of v mapped through f, null when v is nil: a nullable object
// goes through its converter's method, NilVia[siteapi.NilSendCap](v, c.SendCapToResource). A
// value that needs no mapping takes the type's own NewNil*FromPtr.
func NilVia[N any, S any, T any, P interface {
	*N
	SetTo(v T)
	SetToNull()
}](v *S, f func(S) T) N {
	if v == nil {
		return nilOf[N, T, P](nil)
	}
	return nilOf[N, T, P](new(f(*v)))
}

// setter is implemented by the pointer to every ogen Opt*/OptNil*/Nil* value type.
type setter[O any, T any] interface {
	*O
	SetTo(v T)
}

// OptVia is the ogen Opt* value O of v mapped through f, absent when v is nil: an optional enum
// goes through its converter's enum method, OptVia[siteapi.OptTrackingReason](v,
// c.TrackingReasonToResource). A value that needs no mapping takes the type's own NewOpt*FromPtr.
func OptVia[O any, S any, T any, P setter[O, T]](v *S, f func(S) T) O {
	if v == nil {
		return optOf[O, T, P](nil)
	}
	return optOf[O, T, P](new(f(*v)))
}

// OptMapVia is the ogen Opt* value O of m with each value mapped through f, absent when m is nil: a
// map of enums goes through its converter's enum method.
func OptMapVia[O any, M ~map[string]T, S any, T any, P setter[O, M]](m map[string]S, f func(S) T) O {
	if m == nil {
		return optOf[O, M, P](nil)
	}
	out := make(M, len(m))
	for k, v := range m {
		out[k] = f(v)
	}
	return optOf[O, M, P](&out)
}

// OptNonZero is the ogen Opt* or OptNil* value O of v, absent when v is its zero value: an empty
// text a contract leaves out rather than sending "".
func OptNonZero[O any, T comparable, P setter[O, T]](v T) O {
	var zero T
	if v == zero {
		return optOf[O, T, P](nil)
	}
	return optOf[O, T, P](&v)
}

// OptID is the ogen Opt* value O of the id of key, absent when key is 0: a key a module leaves 0
// when there is no row to name, such as the cursor after a feed's last page.
func OptID[O any, T ~string, P setter[O, T]](key int64) O {
	if key == 0 {
		return optOf[O, T, P](nil)
	}
	id := ID[T](key)
	return optOf[O, T, P](&id)
}

// NilNonZero is the ogen Nil* value N of v, null when v is its zero value: an empty text a
// response says as null rather than "".
func NilNonZero[N any, T comparable, P interface {
	*N
	SetTo(v T)
	SetToNull()
}](v T) N {
	var zero T
	if v == zero {
		return nilOf[N, T, P](nil)
	}
	return nilOf[N, T, P](&v)
}

// Document is a stored document (a jsonb column's Go value, ADR 0169) as the contract's typed model
// T: the document's JSON read by T's own decoder. A stored document is checked when it is written,
// so one T refuses is a broken row, and the error fails the response that reads it.
func Document[T any, PT interface {
	*T
	json.Unmarshaler
}](doc any) (T, error) {
	var t T
	b, err := json.Marshal(doc)
	if err == nil {
		err = PT(&t).UnmarshalJSON(b)
	}
	if err != nil {
		return t, fmt.Errorf("a stored document does not read as %T: %w", t, err)
	}
	return t, nil
}

// OptObject is the ogen Opt* or OptNil* value O of an opaque object, absent when m is nil.
func OptObject[O any, M ~map[string]jx.Raw, P setter[O, M]](m M) O {
	if m == nil {
		var o O
		return o
	}
	return optOf[O, M, P](&m)
}

// NilObject is the ogen Nil* value N of an opaque object, null when m is nil.
func NilObject[N any, M ~map[string]jx.Raw, P interface {
	*N
	SetTo(v M)
	SetToNull()
}](m M) N {
	if m == nil {
		return nilOf[N, M, P](nil)
	}
	return nilOf[N, M, P](&m)
}

// RawObject is a stored JSON object as an ogen Record<unknown> (the reverse of RawMap): nil when it
// has no keys. A value that does not encode is left out.
func RawObject[M ~map[string]jx.Raw](m map[string]any) M {
	if len(m) == 0 {
		return nil
	}
	out := make(M, len(m))
	for k, v := range m {
		b, err := json.Marshal(v)
		if err != nil {
			continue
		}
		out[k] = jx.Raw(b)
	}
	return out
}

// Int32Ptr is v narrowed to the int32 the contracts use (saturating, see internal/kernel/narrow), nil
// when v is nil.
func Int32Ptr(v *int) *int32 {
	if v == nil {
		return nil
	}
	return new(narrow.Int32(*v))
}

// WholeSeconds is d in whole seconds, nil when there is no duration.
func WholeSeconds(d *time.Duration) *int64 {
	if d == nil {
		return nil
	}
	return new(int64(d.Seconds()))
}

// nilOf is the ogen Nil* value N of v, null when v is nil: the NewNil*FromPtr of a type the
// helpers above know only as N.
func nilOf[N any, T any, P interface {
	*N
	SetTo(v T)
	SetToNull()
}](v *T) N {
	var n N
	if v == nil {
		P(&n).SetToNull()
	} else {
		P(&n).SetTo(*v)
	}
	return n
}

// optOf is the ogen Opt* or OptNil* value O of v, absent when v is nil: the NewOpt*FromPtr of a
// type the helpers above know only as O.
func optOf[O any, T any, P setter[O, T]](v *T) O {
	var o O
	if v != nil {
		P(&o).SetTo(*v)
	}
	return o
}

// ID is the wire form of a primary key: the decimal string an EntityID holds. Every key the
// domain and ent hold is a positive int64 of at most eighteen digits, so the result is always
// within the EntityID pattern.
func ID[T ~string](key int64) T {
	return T(strconv.FormatInt(key, 10))
}

// IDs is ID of each key of a list.
func IDs[T ~string](keys []int64) []T {
	if keys == nil {
		return nil
	}
	out := make([]T, len(keys))
	for i, k := range keys {
		out[i] = ID[T](k)
	}
	return out
}

// Key is the primary key an EntityID holds. The server's generated decoders refuse an id outside
// the EntityID pattern (a positive number of at most eighteen digits, so it fits an int64) with a
// 400 before a handler runs, so Key is only ever called on a value that parses. If one does not
// (an id built by hand, or a decoder that skipped the pattern), Key panics instead of returning a
// zero that would read as an id: the server's recoverer answers 500 and logs it.
func Key[T ~string](id T) int64 {
	key, err := strconv.ParseInt(string(id), 10, 64)
	if err != nil {
		panic(fmt.Sprintf("convert.Key: %q is not an EntityID: %v", string(id), err))
	}
	return key
}

// Keys is Key of each id of a list.
func Keys[T ~string](ids []T) []int64 {
	if ids == nil {
		return nil
	}
	out := make([]int64, len(ids))
	for i, id := range ids {
		out[i] = Key(id)
	}
	return out
}

// IDPtr is ID of an optional key: nil when there is none.
func IDPtr[T ~string](key *int64) *T {
	if key == nil {
		return nil
	}
	return new(ID[T](*key))
}

// KeyPtr is the key of an optional EntityID (an Opt or OptNil option), nil when it is unset or null.
func KeyPtr[T ~string, O getter[T]](o O) *int64 {
	return PtrVia(o, Key[T])
}

// OptKey is the key of an optional EntityID, 0 when it is unset or null: no row has the key 0, so
// the module reads it as "none".
func OptKey[T ~string, O getter[T]](o O) int64 {
	if id, ok := o.Get(); ok {
		return Key(id)
	}
	return 0
}

// ParseEnum reads s as a member of the ogen enum T through the enum's own UnmarshalText, which
// refuses a value outside it: the way a string a domain package keeps open (a stored name) becomes a
// contract enum, never a conversion T(s). ok is false for a value the enum does not have.
func ParseEnum[T ~string, P interface {
	*T
	UnmarshalText(data []byte) error
}](s string) (T, bool) {
	var v T
	if err := P(&v).UnmarshalText([]byte(s)); err != nil {
		var none T
		return none, false
	}
	return v, true
}
