// Package sms measures SMS text and checks length limits in the selected encoding.
package sms

import (
	"fmt"
	"strings"
	"unicode/utf16"

	"github.com/samber/lo"

	messagelinks "github.com/getsphericon/sphericon/libs/message-links"
)

// Encoding is the alphabet a text goes out in, which sets how many characters a part holds.
type Encoding string

const (
	// GSM7 is the GSM 03.38 default alphabet: 160 characters in one part, 153 per part when the
	// text is split.
	GSM7 Encoding = "GSM-7"
	// UCS2 is any text with a character outside GSM-7 (any Cyrillic, any emoji): 70 characters in
	// one part, 67 per part when the text is split.
	UCS2 Encoding = "UCS-2"
)

// Size is a text as an SMS counts it: its encoding, its characters in that encoding (a GSM-7
// extension character is two, a UCS-2 character beyond the BMP is two UTF-16 code units) and the
// parts it is sent in. sms.ts counts the same way, and both agree on
// testdata/parts.json.
type Size struct {
	Encoding   Encoding
	Characters int
	Parts      int
}

// gsm7Basic is the default alphabet; gsm7Extension the characters sent as an escape and a second
// septet.
const (
	gsm7Basic = "@£$¥èéùìòÇ\nØø\rÅåΔ_ΦΓΛΩΠΨΣΘΞÆæßÉ !\"#¤%&'()*+,-./0123456789:;<=>?" +
		"¡ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÑÜ§¿abcdefghijklmnopqrstuvwxyzäöñüà"
	gsm7Extension = "\f^{}\\[~]|€"
)

var gsm7Width = func() map[rune]int {
	widths := map[rune]int{}
	for _, r := range gsm7Basic {
		widths[r] = 1
	}
	for _, r := range gsm7Extension {
		widths[r] = 2
	}
	return widths
}()

// Measure counts text as written, including any unrendered template tags.
func Measure(text string) Size {
	septets, gsm := 0, true
	for _, r := range text {
		w, ok := gsm7Width[r]
		if !ok {
			gsm = false
			break
		}
		septets += w
	}
	if gsm {
		return Size{Encoding: GSM7, Characters: septets, Parts: parts(text, septets, GSM7)}
	}
	units := lo.SumBy([]rune(text), utf16.RuneLen)
	return Size{Encoding: UCS2, Characters: units, Parts: parts(text, units, UCS2)}
}

// A GSM-7 escape and its character, or a UTF-16 surrogate pair, must fit in the same part.
func parts(text string, units int, encoding Encoding) int {
	single, capacity := 160, 153
	if encoding == UCS2 {
		single, capacity = 70, 67
	}
	if units <= single {
		return min(units, 1)
	}
	count, used := 1, 0
	for _, r := range text {
		var width int
		if encoding == GSM7 {
			width = gsm7Width[r]
		} else {
			width = utf16.RuneLen(r)
		}
		if used+width > capacity {
			count++
			used = 0
		}
		used += width
	}
	return count
}

// Limit is the longest text a provider sends, in characters of each encoding as Measure counts them
// (Size.Characters): a provider takes fewer characters in UCS-2 than in GSM-7.
type Limit struct {
	GSM7 int
	UCS2 int
}

// Of is the limit in encoding e.
func (l Limit) Of(e Encoding) int {
	if e == UCS2 {
		return l.UCS2
	}
	return l.GSM7
}

// TooLongError is a text that, as written, is longer than the provider sends in its encoding.
type TooLongError struct {
	Size  Size
	Limit int
}

func (e *TooLongError) Error() string {
	return fmt.Sprintf("the text is %d characters in %s (%d segments); it may take %d characters in %s at most",
		e.Size.Characters, e.Size.Encoding, e.Size.Parts, e.Limit, e.Size.Encoding)
}

// CheckLength refuses a text that, as written with its links as short links of linkLength
// characters (MeasureLinked; 0 when they are not tracked), is longer than limit, the provider's, in
// its encoding. The error is a *TooLongError.
func CheckLength(text string, limit Limit, linkLength int) error {
	size := MeasureLinked(text, linkLength)
	if size.Characters > limit.Of(size.Encoding) {
		return &TooLongError{Size: size, Limit: limit.Of(size.Encoding)}
	}
	return nil
}

// MeasureLinked counts text as it goes out when every link becomes a short link of linkLength
// characters (all of them GSM-7); a linkLength of 0 is a text whose links are not tracked, counted
// as written.
func MeasureLinked(text string, linkLength int) Size {
	if linkLength <= 0 {
		return Measure(text)
	}
	short := strings.Repeat("x", linkLength)
	// The replacement never fails.
	return Measure(lo.Must(messagelinks.Rewrite(text, func(string) (string, error) { return short, nil })))
}
