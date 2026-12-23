package sms_test

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/libs/sms"
)

// partsCase is one row of the table both counters read (testdata/parts.json): a text given as
// pieces, each repeated, and the figures worked out by hand.
type partsCase struct {
	Name       string            `json:"name"`
	Text       []json.RawMessage `json:"text"`
	Encoding   string            `json:"encoding"`
	Characters int               `json:"characters"`
	Parts      int               `json:"parts"`
	// Fits is, for a limit case, whether the text is within the supplied limit.
	Fits bool `json:"fits"`
}

// caseText is the text of c, its pieces repeated and joined.
func caseText(t *testing.T, c partsCase) string {
	t.Helper()
	var b strings.Builder
	for _, raw := range c.Text {
		var piece []any
		require.NoError(t, json.Unmarshal(raw, &piece))
		b.WriteString(strings.Repeat(piece[0].(string), int(piece[1].(float64))))
	}
	return b.String()
}

func TestMeasureAgreesWithTheSharedTable(t *testing.T) {
	raw, err := os.ReadFile("testdata/parts.json")
	require.NoError(t, err)
	var table struct {
		Cases []partsCase `json:"cases"`
	}
	require.NoError(t, json.Unmarshal(raw, &table))
	require.NotEmpty(t, table.Cases)

	for _, c := range table.Cases {
		t.Run(c.Name, func(t *testing.T) {
			got := sms.Measure(caseText(t, c))

			assert.Equal(t, sms.Size{Encoding: sms.Encoding(c.Encoding), Characters: c.Characters, Parts: c.Parts}, got)
		})
	}
}

func TestOneCharacterOutsideGSM7MakesAnyTextUCS2(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		text := []rune(rapid.StringOf(rapid.RuneFrom([]rune("abcXYZ019 .,!?@£$éÇ€{}"))).Draw(t, "text"))
		at := rapid.IntRange(0, len(text)).Draw(t, "at")

		got := sms.Measure(string(text[:at]) + "ж" + string(text[at:]))

		assert.Equal(t, sms.UCS2, got.Encoding)
	})
}

func TestALongerTextNeverTakesFewerParts(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		text := rapid.String().Draw(t, "text")
		more := rapid.String().Draw(t, "more")

		shorter, longer := sms.Measure(text), sms.Measure(text+more)

		assert.LessOrEqual(t, shorter.Parts, longer.Parts)
	})
}

func TestCheckLengthRefusesATextOverTheLimitOfItsEncoding(t *testing.T) {
	limit := sms.Limit{GSM7: 306, UCS2: 70}
	at := strings.Repeat("a", 306)

	fits := sms.CheckLength(at, limit, 0)
	err := sms.CheckLength(at+"a", limit, 0)

	require.NoError(t, fits)
	tooLong, ok := errors.AsType[*sms.TooLongError](err)
	require.True(t, ok, "got %v", err)
	assert.Equal(t, sms.TooLongError{Size: sms.Size{Encoding: sms.GSM7, Characters: 307, Parts: 3}, Limit: 306}, *tooLong)
	assert.Equal(t, "the text is 307 characters in GSM-7 (3 segments); it may take 306 characters in GSM-7 at most", err.Error())
}

func TestLengthLimitAgreesWithTheSharedTable(t *testing.T) {
	raw, err := os.ReadFile("testdata/parts.json")
	require.NoError(t, err)
	var table struct {
		Limit      map[sms.Encoding]int `json:"limit"`
		LimitCases []partsCase          `json:"limitCases"`
	}
	require.NoError(t, json.Unmarshal(raw, &table))
	require.NotEmpty(t, table.LimitCases)

	limit := sms.Limit{GSM7: table.Limit[sms.GSM7], UCS2: table.Limit[sms.UCS2]}
	for _, c := range table.LimitCases {
		t.Run(c.Name, func(t *testing.T) {
			err := sms.CheckLength(caseText(t, c), limit, 0)

			assert.Equal(t, c.Fits, err == nil, "refused: %v", err)
		})
	}
}

// linksCase is one row of testdata/links.json: a text and its figures once
// each link is a short link of linkLength characters.
type linksCase struct {
	partsCase

	LinkLength int `json:"linkLength"`
}

func TestShortLinkLengthsAgreeWithTheSharedTable(t *testing.T) {
	raw, err := os.ReadFile("testdata/links.json")
	require.NoError(t, err)
	var table struct {
		Cases []linksCase `json:"cases"`
	}
	require.NoError(t, json.Unmarshal(raw, &table))
	require.NotEmpty(t, table.Cases)

	for _, c := range table.Cases {
		t.Run(c.Name, func(t *testing.T) {
			text := caseText(t, c.partsCase)

			assert.Equal(t, sms.Size{Encoding: sms.Encoding(c.Encoding), Characters: c.Characters, Parts: c.Parts},
				sms.MeasureLinked(text, c.LinkLength))
		})
	}
}

func TestCheckLengthCountsTheShortLinks(t *testing.T) {
	text := strings.Repeat("a", 280) + " https://shop.example/" + strings.Repeat("p", 100)
	limit := sms.Limit{GSM7: 306, UCS2: 134}

	asWritten := sms.CheckLength(text, limit, 0)
	shortened := sms.CheckLength(text, limit, 25)

	require.ErrorContains(t, asWritten, "it may take 306 characters", "as written the text is 402 characters")
	assert.NoError(t, shortened, "with its link short it is 306")
}
