package validation

import (
	"cmp"
	"errors"
	"slices"
	"strings"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
)

// FieldsError is a form a domain module refused: every refused field in the order the module
// reported them, each with its failures, worded when they are shown; Fields makes
// it. A handler returns it as it is: the server's error handler answers it with a 400 that lists
// every field (review rule 15).
type FieldsError struct {
	Fields []FieldRefusal
	// Summary is what the refusal says as a whole, where no field shows it (a problem's detail, a
	// toast), when that says more than its fields' messages: nil for Detail's own wording.
	Summary i18n.Text
}

// FieldRefusal is one refused field of a form: its json name, the label the form words it with for
// a person (zero when the form gives none), its failures and the Code its refusal was marked with
// ("" when it has none: the answer then says the value is invalid).
type FieldRefusal struct {
	Name     string
	Label    i18n.ID
	Messages []i18n.Text
	Code     Code
}

func (e *FieldsError) Error() string {
	names := make([]string, len(e.Fields))
	for i, f := range e.Fields {
		names[i] = f.Name
	}
	return "validation: refused fields " + strings.Join(names, ", ")
}

// Messages is the failures by the json name of the field, in the Instance's language.
func (e *FieldsError) Messages() map[string][]string {
	byName := make(map[string][]string, len(e.Fields))
	for _, f := range e.Fields {
		byName[f.Name] = f.MessagesIn(i18n.Instance())
	}
	return byName
}

// MessagesIn is the field's failures in l.
func (f FieldRefusal) MessagesIn(l i18n.Language) []string {
	words := make([]string, len(f.Messages))
	for i, message := range f.Messages {
		words[i] = message.In(l)
	}
	return words
}

// Detail is DetailIn in the Instance's language.
func (e *FieldsError) Detail() string { return e.DetailIn(i18n.Instance()) }

// DetailIn is what a person is shown of the refusal: the one failure when there is one, and
// otherwise the failed fields, each once, in the order the module reported them, each by its label
// or, for a field its form gives no label, by its json name.
func (e *FieldsError) DetailIn(l i18n.Language) string { return e.detail().In(l) }

func (e *FieldsError) detail() i18n.Text {
	if e.Summary != nil {
		return e.Summary
	}
	if len(e.Fields) == 1 && len(e.Fields[0].Messages) == 1 {
		return e.Fields[0].Messages[0]
	}
	var words []i18n.Text
	var seen []string
	for _, f := range e.Fields {
		word, said := i18n.Raw(f.Name), f.Name
		if f.Label.Key() != "" {
			word = i18n.Msg(f.Label, nil)
			said = word.In(i18n.English)
		}
		if !slices.Contains(seen, said) {
			seen = append(seen, said)
			words = append(words, word)
		}
	}
	return i18n.Msg(i18n.ErrorsCheckFields, map[string]any{"Fields": i18n.List(words...)})
}

// Reasons is every refused field on a line of its own, in the order the module reported them, as
// its json name and its failures ("doc[0].props.level: Must be one of 1, 2, 3, got 4."): what a
// report shows a person who has no form the fields could be pointed at in (a lint).
func (e *FieldsError) Reasons() i18n.Text {
	lines := make([]i18n.Text, len(e.Fields))
	for i, f := range e.Fields {
		lines[i] = i18n.Concat(i18n.Raw(f.Name+": "), i18n.Joined("; ", f.Messages...))
	}
	return i18n.Joined("\n", lines...)
}

// Labels words the fields of one form for a person, by their json names: the module that owns the
// form declares them, and a refusal naming several of its fields names them by these (Detail). A
// refusal of a Nested name is worded by its parent's label, so the parent is named once.
type Labels map[string]i18n.ID

// Fields gathers the refusals of a form's fields into one *FieldsError naming every refused field
// in the order given, or nil when none is refused. An argument is nil (the field passed), a refusal
// of one field (KindRefused, with a Field) or a *FieldsError, whose fields keep their own labels;
// any other error is returned as it is, so a check that could not run is never mistaken for a
// refused form. A field l gives no label is named by its json name.
func (l Labels) Fields(refusals ...error) error {
	var form FieldsError
	for _, err := range refusals {
		if err == nil {
			continue
		}
		if inner, ok := errors.AsType[*FieldsError](err); ok {
			for _, f := range inner.Fields {
				form.add(f.Name, cmp.Or(f.Label, l.of(f.Name)), f.Code, f.Messages)
			}
			continue
		}
		refused, ok := errors.AsType[*RefusalError](err)
		if !ok || refused.Kind() != KindRefused || refused.Field() == "" {
			return err
		}
		form.add(refused.Field(), l.of(refused.Field()), refused.Code(), []i18n.Text{TextOf(err)})
	}
	if len(form.Fields) == 0 {
		return nil
	}
	return &form
}

// Fields is Labels.Fields for a form that words none of its fields: a refusal naming several of
// them names them by their json names.
func Fields(refusals ...error) error { return Labels(nil).Fields(refusals...) }

// Add records messages against the field named name, worded by label (zero for none), after its
// earlier ones when it was refused already: a field is listed once, in the place of its first
// refusal.
func (e *FieldsError) Add(name string, label i18n.ID, messages ...i18n.Text) {
	e.add(name, label, "", messages)
}

// add is Add for a refusal marked with code, which the field keeps from its first refusal that has
// one.
func (e *FieldsError) add(name string, label i18n.ID, code Code, messages []i18n.Text) {
	if i := slices.IndexFunc(e.Fields, func(f FieldRefusal) bool { return f.Name == name }); i >= 0 {
		e.Fields[i].Messages = append(e.Fields[i].Messages, messages...)
		if e.Fields[i].Code == "" {
			e.Fields[i].Code = code
		}
		return
	}
	e.Fields = append(e.Fields, FieldRefusal{Name: name, Label: label, Messages: slices.Clone(messages), Code: code})
}

// Under is the refusal with every field reported under the request field parent (Nested), each
// keeping its label, its failures and its place: a form a part of a write refused, placed where the
// write holds that part. A field with no name is a refusal of the part as a whole and is reported
// at parent itself. e is left as it is.
func (e *FieldsError) Under(parent string) *FieldsError {
	nested := &FieldsError{Fields: make([]FieldRefusal, len(e.Fields)), Summary: e.Summary}
	for i, f := range e.Fields {
		if f.Name == "" {
			f.Name = parent
		} else {
			f.Name = Nested(parent, f.Name)
		}
		nested.Fields[i] = f
	}
	return nested
}

// of is the label of the field named name: its own, or its parent's for a Nested name; zero when l
// words neither.
func (l Labels) of(name string) i18n.ID {
	if label, ok := l[name]; ok {
		return label
	}
	return l[parentOf(name)]
}

// Nested is the name a refusal of the entry key of the request field parent is reported under
// ("signupItems.terms"): the answer lists it as a field of its own, and a person is shown the
// parent's label.
func Nested(parent, key string) string { return parent + "." + key }

// parentOf is the request field a refusal reported under name belongs to: name itself, or the
// parent of a Nested or an Index name.
func parentOf(name string) string {
	if end := strings.IndexAny(name, ".["); end >= 0 {
		return name[:end]
	}
	return name
}
