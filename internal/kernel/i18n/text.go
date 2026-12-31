package i18n

import (
	"errors"
	"maps"
	"strings"
	"unicode/utf8"
)

// Text is a message that is worded when it is shown, in the language of whoever reads it: a refusal
// is made once and answers the frontend in the Instance's language and the external API in English
// (ADR 0381).
type Text interface{ In(l Language) string }

// Msg is the catalog's message id filled by args. An argument that is a Text is worded in the same
// language; an argument named Count picks the message's plural form.
func Msg(id ID, args map[string]any) Text { return message{id: id, args: args} }

type message struct {
	id   ID
	args map[string]any
}

func (m message) In(l Language) string {
	args := maps.Clone(m.args)
	for name, value := range args {
		if text, ok := value.(Text); ok {
			args[name] = text.In(l)
		}
	}
	return TIn(l, m.id, args)
}

// Raw is a text no catalog words: a name or a value the reader knows it by, a merge tag, or the
// words of a system outside the app.
func Raw(s string) Text { return raw(s) }

type raw string

func (r raw) In(Language) string { return string(r) }

// Concat is the texts one after the other.
func Concat(texts ...Text) Text { return joined{texts: texts} }

// Joined is the texts with separator between each two.
func Joined(separator string, texts ...Text) Text { return joined{separator: separator, texts: texts} }

type joined struct {
	separator string
	texts     []Text
}

func (j joined) In(l Language) string {
	words := make([]string, len(j.texts))
	for i, text := range j.texts {
		words[i] = text.In(l)
	}
	return strings.Join(words, j.separator)
}

// List is the texts listed the way the language lists them: "a, b and c".
func List(texts ...Text) Text { return list(texts) }

type list []Text

func (items list) In(l Language) string {
	words := make([]string, len(items))
	for i, item := range items {
		words[i] = item.In(l)
	}
	if len(words) < 2 {
		return strings.Join(words, "")
	}
	last := len(words) - 1
	id := ListLast
	if l == Spanish && startsWithSoundI(words[last]) {
		id = ListLastBeforeI
	}
	return TIn(l, id, map[string]any{"Head": strings.Join(words[:last], ", "), "Last": words[last]})
}

// startsWithSoundI reports whether a Spanish word starts with the sound i, before which "y" is
// said "e": "i" or "hi", but not "hi" before a vowel ("hielo"). Quotes around the word are passed
// over.
func startsWithSoundI(word string) bool {
	w := strings.ToLower(strings.TrimLeft(word, `"'«“¿¡(`))
	if rest, ok := strings.CutPrefix(w, "h"); ok {
		w = rest
		if after, ok := strings.CutPrefix(w, "i"); ok {
			if next, _ := utf8.DecodeRuneInString(after); strings.ContainsRune("aeouáéóú", next) {
				return false
			}
		}
	}
	return strings.HasPrefix(w, "i") || strings.HasPrefix(w, "í")
}

// Error is an error whose words are the catalog's: Error() reads in English, for a log, and TextOf
// gives it to whoever shows it.
func Error(id ID, args map[string]any) error { return &textError{text: message{id: id, args: args}} }

type textError struct{ text Text }

func (e *textError) Error() string        { return e.text.In(English) }
func (e *textError) In(l Language) string { return e.text.In(l) }

// TextOf is the words of err: the catalog's when Error made it or wraps it, and otherwise err's own,
// which no catalog words.
func TextOf(err error) Text {
	if worded, ok := errors.AsType[*textError](err); ok {
		return worded
	}
	return raw(err.Error())
}

// The names of the arguments many messages share. Count is the number a plural message is worded
// for.
const (
	ArgCount  = "Count"
	ArgName   = "Name"
	ArgNumber = "Number"
	ArgStep   = "Step"
	ArgWhy    = "Why"
)
