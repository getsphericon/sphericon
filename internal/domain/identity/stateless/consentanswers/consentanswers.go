// Package consentanswers holds the decision a sign-up form's answers make over the Sign-up items in
// effect (ADR 0062): which Consent records they record, or why the form is refused. It is a
// stateless package (ADR 0312): Decide is a pure function of the items and the answers the
// consentrecords module gathers, which writes the entries.
package consentanswers

import (
	"slices"

	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/consentdecision"
	"github.com/getsphericon/sphericon/internal/vocabulary/fieldpath"
	"github.com/getsphericon/sphericon/internal/vocabulary/signupitemkind"
)

// Field is the json name of the form field that carries the answers: a refusal of the answers as a
// whole is reported against it, and a required acceptance answered unticked against the box of its
// answer (AcceptedField).
const Field = fieldname.SignupItems

// AcceptedField is the field of the box of the i-th answer, as the form names it
// (`signupItems[0].accepted`, ADR 0206): a required acceptance answered unticked is refused there.
func AcceptedField(i int) string { return validation.Nested(fieldpath.Index(Field, i), "accepted") }

// itemLabels words the answers for a person: a refusal of several items names them once.
var itemLabels = validation.Labels{Field: i18n.FieldsSignupItems}

// Document is a Sign-up item in effect at its current version: what the form asked.
type Document struct {
	// VersionID is the id of the current version, the one a decision is recorded on.
	VersionID int64
	Key       string
	Title     string
	Kind      signupitemkind.Kind
	// Label is the label of the current version.
	Label string
}

// Answer is a person's answer to one Sign-up item the form showed: the item's key, the label of
// the version shown and whether its box was ticked (a notice has none).
type Answer struct {
	Key      string
	Version  string
	Accepted bool
}

// Entry is one record a form's answers make: the decision on a version.
type Entry struct {
	VersionID int64
	Decision  consentdecision.Decision
}

// The refusals of a Sign-up form's answers.
var (
	// ErrItemsStale is an answer that names an item not in effect, a version not its current one or
	// an item twice.
	ErrItemsStale = validation.RefuseField(Field, "consentanswers: the answers do not fit the Sign-up items in effect",
		i18n.ErrorsSignupItemsStale)
	// ErrItemRequired is a required acceptance not answered ticked, on the item's own field.
	ErrItemRequired = validation.Refuse("consentanswers: a required acceptance is not given", i18n.ErrorsSignupItemRequired)
)

// DeclineUnanswered is answers with an unticked answer added for every optional consent in effect
// they leave out, for a form whose answers replace ones given before: an optional consent left
// unanswered there is declined, not left as it was recorded. The answers given keep their places,
// which a refusal names.
func DeclineUnanswered(inEffect []Document, answers []Answer) []Answer {
	answered := make(map[string]bool, len(answers))
	for _, a := range answers {
		answered[a.Key] = true
	}
	all := slices.Clone(answers)
	for _, d := range inEffect {
		if d.Kind == signupitemkind.OptionalConsent && !answered[d.Key] {
			all = append(all, Answer{Key: d.Key, Version: d.Label})
		}
	}
	return all
}

// Decide answers a form against the Sign-up items in effect, in their order. Each answered item
// is recorded accepted or declined, and each notice in effect shown at its current version; an
// optional consent left out is not recorded. The form is refused, as a *validation.FieldsError,
// when an answer names an item not in effect, a version not its current one or an item twice
// (Field), or when a required acceptance is not answered ticked: on the box of its answer
// (AcceptedField), or on Field when it is not answered at all. A refused form records nothing.
func Decide(inEffect []Document, answers []Answer) ([]Entry, error) {
	byKey := make(map[string]Document, len(inEffect))
	for _, d := range inEffect {
		byKey[d.Key] = d
	}
	// The position of each item's answer in the form, which names the box a refusal is shown under.
	given := make(map[string]int, len(answers))
	for i, a := range answers {
		d, known := byKey[a.Key]
		_, twice := given[a.Key]
		if !known || twice || d.Label != a.Version {
			return nil, itemLabels.Fields(ErrItemsStale)
		}
		given[a.Key] = i
	}

	var refusals []error
	var entries []Entry
	for _, d := range inEffect {
		i, answered := given[d.Key]
		var a Answer
		if answered {
			a = answers[i]
		}
		switch {
		case d.Kind == signupitemkind.Notice:
			entries = append(entries, Entry{VersionID: d.VersionID, Decision: consentdecision.Shown})
		case d.Kind == signupitemkind.RequiredAcceptance && !a.Accepted:
			field := Field
			if answered {
				field = AcceptedField(i)
			}
			refusals = append(refusals, ErrItemRequired.On(field).Args(map[string]any{"Title": d.Title}))
		case answered:
			entries = append(entries, Entry{VersionID: d.VersionID, Decision: decision(a.Accepted)})
		}
	}
	if err := itemLabels.Fields(refusals...); err != nil {
		return nil, err
	}
	return entries, nil
}

func decision(accepted bool) consentdecision.Decision {
	if accepted {
		return consentdecision.Accepted
	}
	return consentdecision.Declined
}
