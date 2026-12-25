package i18n

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"

	goi18n "github.com/nicksnyder/go-i18n/v2/i18n"
)

// Stored is a Text as the database keeps it, for a text that several surfaces word each for their
// own reader (ADR 0381): the message's id and arguments, not the words. It is itself a Text.
type Stored struct {
	// Key names a message of the catalog, filled by Args and, where an argument is a Text, Texts.
	Key   string            `json:"key,omitempty"`
	Args  map[string]any    `json:"args,omitempty"`
	Texts map[string]Stored `json:"texts,omitempty"`
	// Raw is a text no catalog words, when the Stored is no message and has no Parts.
	Raw string `json:"raw,omitempty"`
	// Parts are texts one after the other with Separator between them, listed the way the
	// language lists them when List is set.
	Parts     []Stored `json:"parts,omitempty"`
	Separator string   `json:"separator,omitempty"`
	List      bool     `json:"list,omitempty"`
}

// Composite is a Text made of other texts, which says which, so that Store keeps them.
type Composite interface {
	Text
	Parts() Text
}

// Store is t as it is kept. A Text that is none of this package's and no Composite is kept as its
// English words.
func Store(t Text) Stored {
	switch t := t.(type) {
	case Stored:
		return t
	case message:
		return storeMessage(t)
	case raw:
		return Stored{Raw: string(t)}
	case *textError:
		return Store(t.text)
	case joined:
		return Stored{Parts: storeAll(t.texts), Separator: t.separator}
	case list:
		return Stored{Parts: storeAll(t), List: true}
	case Composite:
		return Store(t.Parts())
	}
	return Stored{Raw: t.In(English)}
}

func storeAll(texts []Text) []Stored {
	stored := make([]Stored, len(texts))
	for i, t := range texts {
		stored[i] = Store(t)
	}
	return stored
}

// storeMessage keeps a number as a number, which picks a plural form, a Text as a Stored of its
// own, and any other argument as the words the catalog would write it in.
func storeMessage(m message) Stored {
	out := Stored{Key: m.id.key}
	for _, name := range slices.Sorted(maps.Keys(m.args)) {
		value := m.args[name]
		if text, ok := value.(Text); ok {
			if out.Texts == nil {
				out.Texts = map[string]Stored{}
			}
			out.Texts[name] = Store(text)
			continue
		}
		if !reflect.ValueOf(value).CanInt() && !reflect.ValueOf(value).CanUint() {
			value = fmt.Sprint(value)
		}
		if out.Args == nil {
			out.Args = map[string]any{}
		}
		out.Args[name] = value
	}
	return out
}

// UnmarshalJSON reads a whole number back as an int64: a plural form is picked by an integer, and
// a float64 would be written "1e+06".
func (s *Stored) UnmarshalJSON(data []byte) error {
	type plain Stored
	var out plain
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&out); err != nil {
		return err
	}
	for name, value := range out.Args {
		if number, ok := value.(json.Number); ok {
			whole, err := number.Int64()
			if err != nil {
				return fmt.Errorf("i18n: the stored argument %s: %w", name, err)
			}
			out.Args[name] = whole
		}
	}
	*s = Stored(out)
	return nil
}

// KnownIn reports whether the catalog of l has every message s names: a stored text outlives the
// release that wrote it.
func (s Stored) KnownIn(l Language) bool {
	if s.Key != "" {
		localizer, ok := localizers[l]
		if !ok {
			return false
		}
		_, err := localizer.Localize(&goi18n.LocalizeConfig{MessageID: s.Key})
		if _, missing := errors.AsType[*goi18n.MessageNotFoundErr](err); missing {
			return false
		}
	}
	for _, text := range s.Texts {
		if !text.KnownIn(l) {
			return false
		}
	}
	return !slices.ContainsFunc(s.Parts, func(part Stored) bool { return !part.KnownIn(l) })
}

// In words the stored text in l.
func (s Stored) In(l Language) string { return s.text().In(l) }

func (s Stored) text() Text {
	switch {
	case s.Key != "":
		args := maps.Clone(s.Args)
		if args == nil && len(s.Texts) > 0 {
			args = map[string]any{}
		}
		for name, text := range s.Texts {
			args[name] = text.text()
		}
		return message{id: ID{key: s.Key}, args: args}
	case s.List:
		return list(texts(s.Parts))
	case len(s.Parts) > 0:
		return joined{separator: s.Separator, texts: texts(s.Parts)}
	}
	return raw(s.Raw)
}

func texts(stored []Stored) []Text {
	out := make([]Text, len(stored))
	for i, s := range stored {
		out[i] = s.text()
	}
	return out
}
