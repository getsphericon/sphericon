package condition

import (
	"errors"
	"slices"

	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/fieldpath"
)

// ErrInvalid marks a Condition that does not compile (one that does not decode, or names what the
// Workspace has not, by a test its type does not take): its caller refuses it or fails what reads
// it, and a retry changes nothing. Such an error is a *RefusalError. Any other error of the module is a
// failure to read, which a retry may fix.
var ErrInvalid = errors.New("condition: invalid")

// errStorage marks, inside the module, a failure to read what compiling needs, which is no refusal.
var errStorage = errors.New("condition: storage")

// RefusalError is why a Condition or an Event matcher's filter is refused: what is wrong with it and the
// test it is wrong in. The module that holds the Condition answers it in its own words (In, ADR
// 0107). It is ErrInvalid, and its message is safe to show to the Condition's author.
type RefusalError struct {
	// Why is the reason alone, which a client shows beside the test.
	Why i18n.Text
	// UnknownReference says that the test names a Broadcast, an Automation or an On-site form the
	// Workspace does not have.
	UnknownReference bool
	at               position
	cause            error
}

// position is where a part of a tree stands below its root: the path of its request field
// (`entries[0].filter.entries[1]`) and the same path in words ("entry 0", "filter", "entry 1").
type position struct {
	field string
	words []i18n.Text
}

// The parts of a leaf that hold a tree of their own.
var (
	inFilter    = position{field: fieldname.Filter, words: []i18n.Text{i18n.Msg(i18n.ConditionsFilter, nil)}}
	inList      = position{field: validation.Nested(fieldname.Test, fieldname.Filter), words: inFilter.words}
	inLine      = position{field: validation.Nested(fieldname.Test, fieldname.Line), words: []i18n.Text{i18n.Msg(i18n.ConditionsLine, nil)}}
	inOrderLast = position{field: validation.Nested(fieldname.Test, fieldname.When), words: []i18n.Text{i18n.Msg(i18n.ConditionsOrderLast, nil)}}
)

// atEntry is the i-th entry of a group.
func atEntry(i int) position {
	return position{
		field: fieldpath.Index(fieldname.Entries, i),
		words: []i18n.Text{i18n.Msg(i18n.ConditionsEntry, map[string]any{i18n.ArgNumber: i})},
	}
}

// then is the position of below, which is told from p.
func (p position) then(below position) position {
	return position{field: joined(p.field, below.field), words: slices.Concat(p.words, below.words)}
}

// refuse is the refusal of the test at p.
func (p position) refuse(why i18n.Text) *RefusalError { return &RefusalError{Why: why, at: p} }

// RefuseField is the refusal of the request field at (`selection.action`) of a matcher, for a rule of
// the matcher that is not its filter's.
func RefuseField(at string, why i18n.Text) *RefusalError { return position{field: at}.refuse(why) }

// joined is the path of the field below at, either of them "" for the whole.
func joined(at, below string) string {
	if at == "" || below == "" {
		return at + below
	}
	return validation.Nested(at, below)
}

// under is err as the error of the part at of a tree: a refusal told from the tree that holds the
// part, and a failure to read as it is.
func under(err error, at position) error {
	if err == nil || errors.Is(err, errStorage) {
		return err
	}
	return refusalOf(err).under(at)
}

func (r *RefusalError) under(at position) *RefusalError {
	placed := *r
	placed.at = at.then(r.at)
	return &placed
}

// refusalOf is err, which is no failure to read, as a refusal.
func refusalOf(err error) *RefusalError {
	if refused, ok := errors.AsType[*RefusalError](err); ok {
		return refused
	}
	return &RefusalError{Why: validation.TextOf(err), cause: err}
}

// invalid is err as a refusal, unless it is a failure to read (errStorage).
func invalid(err error) error {
	if err == nil || errors.Is(err, errStorage) || errors.Is(err, ErrInvalid) {
		return err
	}
	return refusalOf(err)
}

// refused tells the refusal in err, nil for none, from a failure to read.
func refused(err error) (*RefusalError, error) {
	if err == nil || errors.Is(err, errStorage) {
		return nil, err
	}
	return refusalOf(err), nil
}

// At is the path of the refused test's request field below the Condition or the matcher
// (`entries[0].filter.entries[1]`), "" for the whole of it.
func (r *RefusalError) At() string { return r.at.field }

// Detail is the reason after the place of the test in words ("entry 0: filter: entry 1: …"), for
// where no field shows it.
func (r *RefusalError) Detail() i18n.Text {
	return i18n.Joined(": ", append(slices.Clone(r.at.words), r.Why)...)
}

func (r *RefusalError) Error() string                    { return r.Detail().In(i18n.English) }
func (r *RefusalError) MessageIn(l i18n.Language) string { return r.Detail().In(l) }

// Parts is the refusal's message as the text it is made of (i18n.Composite).
func (r *RefusalError) Parts() i18n.Text { return r.Detail() }

// Is reports that every refusal is ErrInvalid.
func (r *RefusalError) Is(target error) bool { return target == ErrInvalid }

// Unwrap is the error the refusal words, nil for one the module made itself.
func (r *RefusalError) Unwrap() error { return r.cause }

// Words are the refusals of the module that holds a Condition or an Event matcher.
type Words struct {
	Invalid *validation.RefusalError
	// UnknownReference refuses a test that names what the Workspace does not have
	// (RefusalError.UnknownReference).
	UnknownReference *validation.RefusalError
}

// Of is the one of w that answers r.
func (w Words) Of(r *RefusalError) *validation.RefusalError {
	if r.UnknownReference {
		return w.UnknownReference
	}
	return w.Invalid
}

// In is r in the words w, reported at the test it is about below the request field at, which holds
// the Condition or the matcher.
func (r *RefusalError) In(w Words, at string) error {
	base := w.Of(r)
	return base.Reason(joined(at, r.At()), r.Why, validation.TextOf(base.With(r.Detail())))
}
