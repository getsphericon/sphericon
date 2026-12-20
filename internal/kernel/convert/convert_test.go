package convert_test

import (
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
)

// optNilInt mimics an ogen OptNilInt: absent, null or a value.
type optNilInt struct {
	v         int
	set, null bool
}

func (o optNilInt) Get() (int, bool) { return o.v, o.set && !o.null }
func (o optNilInt) IsSet() bool      { return o.set }

func TestPatchKeepsAnAbsentKeyClearsANullAndSetsAValue(t *testing.T) {
	assert.True(t, convert.Patch[int](optNilInt{}).IsKeep())
	assert.True(t, convert.Patch[int](optNilInt{set: true, null: true}).IsClear())
	assert.Equal(t, patch.Set(7), convert.Patch[int](optNilInt{v: 7, set: true}))
}

func TestStringPatchCoercesANamedString(t *testing.T) {
	assert.Equal(t, patch.Set("Europe/Berlin"), convert.StringPatch[zone](optZone{v: "Europe/Berlin", set: true}))
	assert.True(t, convert.StringPatch[zone](optZone{}).IsKeep())
}

func TestListPatchKeepsANilListAndSetsAnEmptyOne(t *testing.T) {
	assert.True(t, convert.ListPatch([]string(nil)).IsKeep())
	assert.Equal(t, patch.Set([]string{}), convert.ListPatch([]string{}))
}

type zone string

type optZone struct {
	v   zone
	set bool
}

func (o optZone) Get() (zone, bool) { return o.v, o.set }
func (o optZone) IsSet() bool       { return o.set }

func TestRawMapDecodesValues(t *testing.T) {
	type rawRecord map[string]jx.Raw
	got := convert.RawMap(rawRecord{
		"n":      jx.Raw(`42`),
		"b":      jx.Raw(`true`),
		"s":      jx.Raw(`"hi"`),
		"nested": jx.Raw(`{"a":[1,2]}`),
		"null":   jx.Raw(`null`),
	})

	assert.Equal(t, map[string]any{
		"n":      float64(42),
		"b":      true,
		"s":      "hi",
		"nested": map[string]any{"a": []any{float64(1), float64(2)}},
		"null":   nil,
	}, got)
}

func TestRawMapNilAndInvalid(t *testing.T) {
	assert.Nil(t, convert.RawMap(map[string]jx.Raw(nil)))

	got := convert.RawMap(map[string]jx.Raw{"ok": jx.Raw(`1`), "broken": jx.Raw(`{nope`)})
	assert.Equal(t, map[string]any{"ok": float64(1)}, got, "undecodable values are dropped")

	assert.Equal(t, map[string]any{}, convert.RawMap(map[string]jx.Raw{}), "empty stays an empty, non-nil map")
}

// nilInt mimics an ogen NilInt64: a value, or null.
type nilInt struct {
	v    int64
	null bool
}

func (n *nilInt) SetTo(v int64) { n.v, n.null = v, false }
func (n *nilInt) SetToNull()    { n.v, n.null = 0, true }

func TestNilViaMapsAValueAndMakesNoneNull(t *testing.T) {
	tenfold := func(v int) int64 { return int64(v * 10) }
	seven := 7

	set := convert.NilVia[nilInt](&seven, tenfold)
	unset := convert.NilVia[nilInt]((*int)(nil), tenfold)

	assert.Equal(t, nilInt{v: 70}, set)
	assert.Equal(t, nilInt{null: true}, unset)
}

type optText struct {
	v   string
	set bool
}

func (o *optText) SetTo(v string) { o.v, o.set = v, true }

func TestOptViaMapsAValueAndLeavesNoneAbsent(t *testing.T) {
	upper := func(v int) string { return strconv.Itoa(v * 10) }
	seven := 7

	assert.Equal(t, optText{v: "70", set: true}, convert.OptVia[optText](&seven, upper))
	assert.Equal(t, optText{}, convert.OptVia[optText]((*int)(nil), upper))
}

func TestOptNonZeroLeavesOutTheZeroValue(t *testing.T) {
	assert.Equal(t, optText{v: "hi", set: true}, convert.OptNonZero[optText]("hi"))
	assert.Equal(t, optText{}, convert.OptNonZero[optText](""))
}

func TestOptIDLeavesOutTheZeroKey(t *testing.T) {
	assert.Equal(t, optText{v: "42", set: true}, convert.OptID[optText, string](42))
	assert.Equal(t, optText{}, convert.OptID[optText, string](0))
}

type object map[string]jx.Raw

type optObject struct {
	v   object
	set bool
}

func (o *optObject) SetTo(v object) { o.v, o.set = v, true }

func TestOptObjectIsAbsentOnlyWithoutAnObject(t *testing.T) {
	assert.Equal(t, optObject{v: object{}, set: true}, convert.OptObject[optObject](object{}))
	assert.Equal(t, optObject{}, convert.OptObject[optObject](object(nil)))
}

func TestRawObjectEncodesEachValue(t *testing.T) {
	got := convert.RawObject[object](map[string]any{"plan": "pro", "seats": 3.0})

	assert.Equal(t, object{"plan": jx.Raw(`"pro"`), "seats": jx.Raw(`3`)}, got)
	assert.Nil(t, convert.RawObject[object](map[string]any{}))
}

func TestInt32PtrSaturates(t *testing.T) {
	big := math.MaxInt32 + 1

	got := convert.Int32Ptr(&big)

	require.NotNil(t, got)
	assert.Equal(t, int32(math.MaxInt32), *got)
	assert.Nil(t, convert.Int32Ptr(nil))
}

func TestWholeSecondsDropsTheFraction(t *testing.T) {
	d := 90*time.Second + 999*time.Millisecond

	got := convert.WholeSeconds(&d)
	none := convert.WholeSeconds(nil)

	require.NotNil(t, got)
	assert.Equal(t, int64(90), *got)
	assert.Nil(t, none)
}

// group mimics an ogen model with its own decoder, which refuses a document without its entries.
type group struct {
	Entries []int `json:"entries"`
}

func (g *group) UnmarshalJSON(b []byte) error {
	var raw struct {
		Entries *[]int `json:"entries"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	if raw.Entries == nil {
		return errors.New("entries are required")
	}
	g.Entries = *raw.Entries
	return nil
}

func TestDocumentReadsADocumentByTheModelsDecoderAndFailsOnOneItRefuses(t *testing.T) {
	read, err := convert.Document[group](map[string]any{"entries": []int{1, 2}})
	require.NoError(t, err)
	_, refused := convert.Document[group](map[string]any{"items": []int{1}})

	assert.Equal(t, group{Entries: []int{1, 2}}, read)
	require.ErrorContains(t, refused, "entries are required")
}

func TestRawValueAndRawOfRoundTripAValue(t *testing.T) {
	for raw, want := range map[string]any{`42`: float64(42), `true`: true, `"pro"`: "pro", `{"a":[1]}`: map[string]any{"a": []any{float64(1)}}} {
		assert.Equal(t, want, convert.RawValue(jx.Raw(raw)), raw)
		assert.JSONEq(t, raw, string(convert.RawOf(want)), raw)
	}
	assert.Nil(t, convert.RawValue(nil), "none")
	assert.Nil(t, convert.RawValue(jx.Raw(`null`)), "null")
	assert.Nil(t, convert.RawValue(jx.Raw(`{nope`)), "undecodable")
	assert.Empty(t, convert.RawOf(nil))
}

type optLabels struct {
	v   map[string]string
	set bool
}

func (o *optLabels) SetTo(v map[string]string) { o.v, o.set = v, true }

func TestOptMapViaMapsEachValueAndLeavesNoneAbsent(t *testing.T) {
	got := convert.OptMapVia[optLabels, map[string]string](map[string]int{"a": 1}, strconv.Itoa)
	assert.Equal(t, optLabels{v: map[string]string{"a": "1"}, set: true}, got)
	assert.Equal(t, optLabels{}, convert.OptMapVia[optLabels, map[string]string](map[string]int(nil), strconv.Itoa))
}

type suit string

func (s *suit) UnmarshalText(data []byte) error {
	switch string(data) {
	case "hearts", "spades":
		*s = suit(data)
		return nil
	}
	return errors.New("unexpected value")
}

func TestParseEnumReadsAMemberAndRefusesAnyOtherValue(t *testing.T) {
	got, ok := convert.ParseEnum[suit]("hearts")
	assert.True(t, ok)
	assert.Equal(t, suit("hearts"), got)

	_, ok = convert.ParseEnum[suit]("clubs")
	assert.False(t, ok)
}
