// Package editorlength measures a text the way the app's editors count it: in UTF-16 code units,
// as a browser's string length is, so a character beyond the Basic Multilingual Plane (an emoji)
// counts two. What the server refuses as too long is what the editor showed as too long: a
// Telegram text's written length, an SMS's characters in UCS-2.
package editorlength

import (
	"unicode/utf16"

	"github.com/samber/lo"
)

// Of is the length of text in UTF-16 code units.
func Of(text string) int { return lo.SumBy([]rune(text), utf16.RuneLen) }
