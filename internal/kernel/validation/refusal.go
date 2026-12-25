package validation

import (
	"errors"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
)

// Kind is the class of answer a refusal is, in the domain's words: one per status, which the
// server's error handler gives it on every surface (review rule 15); the core knows nothing of HTTP.
// What the client tells apart within a class is the refusal's Code, not a kind of its own.
type Kind int

const (
	// KindRefused is a rule of the module that said no to the input.
	KindRefused Kind = iota
	// KindNotFound is a subject that does not exist in this Workspace.
	KindNotFound
	// KindConflict is a subject whose state does not allow the request now: in use, in the wrong
	// state, its key taken, a revision someone wrote since the client read it (CodeRevisionChanged),
	// or a Workspace setting the request needs left unset (CodePostalAddressRequired,
	// CodeConfirmationEmailRequired).
	KindConflict
	// KindDenied is a caller with a valid credential that does not get the step: a Role without the
	// Permission it needs (CodePermissionRequired, ADR 0061), a proof that does not hold (a wrong
	// current password, no fresh identity proof, no Passkey of their own; a blank password is a
	// refused field, KindRefused), an address not proven yet
	// (CodeEmailVerificationRequired, ADR 0030), a User the Two-factor requirement withholds
	// (CodeSecondFactorRequired, ADR 0020), or not the one the subject is for.
	KindDenied
	// KindUnauthorized is a sign-in that does not hold: a wrong address or password, a
	// sign-in step that expired, a wrong code or a Passkey that does not verify at sign-in.
	KindUnauthorized
	// KindInvalidReference is a reference the request carries that does not stand: a mailed link
	// that is forged, expired, spent or no longer fits its subject, a pending sign-up that is gone,
	// a cursor the feed never handed out.
	KindInvalidReference
	// KindIncomplete is a request that lacks an input this case alone needs, which the client
	// asks for only once it is refused (a password for a link opened in another browser).
	KindIncomplete
	// KindUnlicensed is a capability of the Enterprise Edition that the Instance's License does not
	// include (ADR 0014): the Audit log without the `audit` feature.
	KindUnlicensed
	// KindUnprocessable is a request that is well formed and still cannot be taken as it stands:
	// an Idempotency-Key kept for another request (CodeIdempotencyKeyReused, ADR 0222). It is the
	// only 422 of the external API.
	KindUnprocessable
	// KindUnavailable is a step that cannot be taken now because a service it needs did not answer
	// (the bot check's vendor, ADR 0237). The request is refused, not let through, and may be sent
	// again; the answer carries Retry-After.
	KindUnavailable
	// KindGone is a resource that existed and is no longer usable: a mailed link past its
	// lifetime, which its person can replace with a new one. A link is not a credential: an expired
	// credential on an authenticated request stays KindUnauthorized (ADR 0061).
	KindGone
)

// RefusalError is a sentinel domain error that carries its kind and the text to show a user.
// Error() is for logs and carries the package prefix ("templates: …"), so it is never shown;
// Message is the i18n text, looked up when it is asked for because the locale is only set once
// the process boots. Callers still match with errors.Is. A handler returns it as it is: the
// server's error handler answers it by its kind, with its code.
type RefusalError struct {
	kind  Kind
	code  Code
	field string
	text  string
	key   i18n.ID
	// args fill the message's placeholders; parent is the refusal this one was derived from by
	// Args, On or Coded, which errors.Is still matches.
	args   map[string]any
	parent *RefusalError
}

// Args is the refusal with its message's placeholders filled by args ("at most {{.Max}}"):
// errors.Is still matches r.
func (r *RefusalError) Args(args map[string]any) *RefusalError {
	derived := *r
	derived.args, derived.parent = args, r
	return &derived
}

// On is the refusal reported against the request field named field (its json name), for a rule
// several fields share (an address under `email` or `newEmail`): errors.Is still matches r.
func (r *RefusalError) On(field string) *RefusalError {
	derived := *r
	derived.field, derived.parent = field, r
	return &derived
}

// Coded is the refusal marked with code, by which the client tells it from the other refusals of
// its kind (a changed revision among the conflicts): errors.Is still matches r. A sentinel takes
// its code where it is declared.
func (r *RefusalError) Coded(code Code) *RefusalError {
	derived := *r
	derived.code, derived.parent = code, r
	return &derived
}

// Is reports whether target is a refusal r was derived from by Args, On or Coded.
func (r *RefusalError) Is(target error) bool {
	for p := r.parent; p != nil; p = p.parent {
		if p == target {
			return true
		}
	}
	return false
}

// Refuse makes the sentinel for a refused input (KindRefused): text is its Error() and key the
// i18n message a user is shown.
func Refuse(text string, key i18n.ID) *RefusalError {
	return &RefusalError{kind: KindRefused, text: text, key: key}
}

// RefuseField is Refuse for a refusal of one request field, named by its json name: the answer
// lists the message under that field.
func RefuseField(field, text string, key i18n.ID) *RefusalError {
	return &RefusalError{kind: KindRefused, field: field, text: text, key: key}
}

// ConflictField is Conflict for a subject whose state refuses one request field, named by its json
// name: the answer lists the message under that field (an address another Contact already has).
func ConflictField(field, text string, key i18n.ID) *RefusalError {
	return &RefusalError{kind: KindConflict, code: CodeAlreadyExists, field: field, text: text, key: key}
}

// NotFound makes the sentinel for a subject that does not exist in this Workspace (KindNotFound).
func NotFound(text string, key i18n.ID) *RefusalError {
	return &RefusalError{kind: KindNotFound, text: text, key: key}
}

// Conflict makes the sentinel for a subject whose state does not allow the request now
// (KindConflict).
func Conflict(text string, key i18n.ID) *RefusalError {
	return &RefusalError{kind: KindConflict, text: text, key: key}
}

// Denied makes the sentinel for a caller whose valid credential does not get the step (KindDenied).
func Denied(text string, key i18n.ID) *RefusalError {
	return &RefusalError{kind: KindDenied, text: text, key: key}
}

// Unauthorized makes the sentinel for a sign-in that does not hold (KindUnauthorized).
func Unauthorized(text string, key i18n.ID) *RefusalError {
	return &RefusalError{kind: KindUnauthorized, text: text, key: key}
}

// InvalidReference makes the sentinel for a reference the request carries that does not stand
// (KindInvalidReference).
func InvalidReference(text string, key i18n.ID) *RefusalError {
	return &RefusalError{kind: KindInvalidReference, text: text, key: key}
}

// Gone makes the sentinel for a resource that existed and is no longer usable (KindGone).
func Gone(text string, key i18n.ID) *RefusalError {
	return &RefusalError{kind: KindGone, text: text, key: key}
}

// Incomplete makes the sentinel for a request that lacks an input this case alone needs
// (KindIncomplete).
func Incomplete(text string, key i18n.ID) *RefusalError {
	return &RefusalError{kind: KindIncomplete, text: text, key: key}
}

// Unprocessable makes the sentinel for a request the server understands and will not take as it
// stands (KindUnprocessable).
func Unprocessable(text string, key i18n.ID) *RefusalError {
	return &RefusalError{kind: KindUnprocessable, text: text, key: key}
}

// Unavailable makes the sentinel for a step a service outside the Instance could not answer
// (KindUnavailable).
func Unavailable(text string, key i18n.ID) *RefusalError {
	return &RefusalError{kind: KindUnavailable, text: text, key: key}
}

// Unlicensed makes the sentinel for a capability the Instance's License does not include
// (KindUnlicensed).
func Unlicensed(text string, key i18n.ID) *RefusalError {
	return &RefusalError{kind: KindUnlicensed, text: text, key: key}
}

func (r *RefusalError) Error() string { return r.text }

// Kind is the class of answer the refusal is.
func (r *RefusalError) Kind() Kind { return r.kind }

// Code is why the refusal was made beyond its kind, "" when its kind says it all.
func (r *RefusalError) Code() Code { return r.code }

// Field is the json name of the request field the refusal is about, "" when it is about no one
// field. A refusal of any kind may name one.
func (r *RefusalError) Field() string { return r.field }

// Message is the refusal's text in the Instance's language.
func (r *RefusalError) Message() string { return r.MessageIn(i18n.Instance()) }

// MessageIn is the refusal's text in l.
func (r *RefusalError) MessageIn(l i18n.Language) string { return r.words().In(l) }

// With is the refusal for one input: the sentinel's message followed by detail, which says what
// is wrong with it. errors.Is still matches the sentinel, and errors.As finds it for its kind.
func (r *RefusalError) With(detail i18n.Text) error { return &detailedError{base: r, detail: detail} }

// words is the refusal's message as a text.
func (r *RefusalError) words() i18n.Text { return i18n.Msg(r.key, r.args) }

// Parts is the refusal's message as the text Store keeps (i18n.Composite).
func (r *RefusalError) Parts() i18n.Text { return r.words() }

type detailedError struct {
	base   *RefusalError
	detail i18n.Text
}

func (e *detailedError) Error() string { return e.base.text + ": " + e.detail.In(i18n.English) }
func (e *detailedError) MessageIn(l i18n.Language) string {
	return e.Parts().In(l)
}
func (e *detailedError) Parts() i18n.Text {
	return i18n.Concat(e.base.words(), i18n.Raw(": "), e.detail)
}
func (e *detailedError) Unwrap() error { return e.base }

// Reason is the refusal of the request field named field for reason, worded under the field by
// reason alone: the field a client shows it under already says what was refused and where, so
// neither the sentinel's message nor the place ("action 2", "step 01J… (tag)") is said again there.
// whole is what the refusal says where no field shows it (the problem's detail, a log): nil for the
// sentinel's message followed by reason, as With words it. It is a *FieldsError of that one field,
// and errors.Is still matches r.
func (r *RefusalError) Reason(field string, reason, whole i18n.Text) error {
	if whole == nil {
		whole = i18n.Concat(r.words(), i18n.Raw(": "), reason)
	}
	form := &FieldsError{Summary: whole}
	form.add(field, i18n.ID{}, r.code, []i18n.Text{reason})
	return &reasonError{form: form, base: r}
}

type reasonError struct {
	form *FieldsError
	base *RefusalError
}

func (e *reasonError) Error() string                    { return e.base.text + ": " + e.form.Summary.In(i18n.English) }
func (e *reasonError) MessageIn(l i18n.Language) string { return e.form.Summary.In(l) }
func (e *reasonError) Parts() i18n.Text                 { return e.form.Summary }
func (e *reasonError) Unwrap() []error                  { return []error{e.form, e.base} }

type messaged interface {
	error
	MessageIn(l i18n.Language) string
}

// IsRefusal reports whether err is a refusal of a domain module: a RefusalError or a FieldsError in
// its chain. A refusal is the same answer to the same input every time, so a job that gets one
// ends with it instead of retrying (ADR 0107).
func IsRefusal(err error) bool {
	if _, ok := errors.AsType[*RefusalError](err); ok {
		return true
	}
	_, ok := errors.AsType[*FieldsError](err)
	return ok
}

// Shown is the text a user is shown for err, in the Instance's language, when it is a refusal of a
// domain module (a RefusalError or a FieldsError in its chain), and false for any other error,
// whose text is not written for a user. A result that reports several items at once (a batch) words
// each failed item with it.
func Shown(err error) (string, bool) {
	words, ok := WordsOf(err)
	if !ok {
		return "", false
	}
	return words.In(i18n.Instance()), true
}

// WordsOf is Shown worded in the reader's language.
func WordsOf(err error) (i18n.Text, bool) {
	if form, ok := errors.AsType[*FieldsError](err); ok {
		return formDetail{form}, true
	}
	if _, ok := errors.AsType[*RefusalError](err); ok {
		return TextOf(err), true
	}
	return nil, false
}

// Message is the text to show a user for a domain error: the message of the refusal in its
// chain, otherwise the error's own text, which is all there is to show of an error that is not a
// refusal.
func Message(err error) string { return MessageIn(i18n.Instance(), err) }

// MessageIn is Message in l.
func MessageIn(l i18n.Language, err error) string {
	if m, ok := errors.AsType[messaged](err); ok {
		return m.MessageIn(l)
	}
	return i18n.TextOf(err).In(l)
}

// TextOf is Message worded in the reader's language, for a refusal that another one quotes.
func TextOf(err error) i18n.Text { return errorText{err} }

type errorText struct{ err error }

func (t errorText) In(l i18n.Language) string { return MessageIn(l, t.err) }

// Parts is the error's words as a text of the catalog's, when it is one that says what it is made
// of, and otherwise its own.
func (t errorText) Parts() i18n.Text {
	if m, ok := errors.AsType[messaged](t.err); ok {
		if made, ok := m.(interface{ Parts() i18n.Text }); ok {
			return made.Parts()
		}
		return i18n.Raw(m.MessageIn(i18n.English))
	}
	return i18n.TextOf(t.err)
}

// FormDetail is the form's DetailIn as a text, for a refusal that quotes it.
func FormDetail(form *FieldsError) i18n.Text { return formDetail{form} }

type formDetail struct{ form *FieldsError }

func (t formDetail) In(l i18n.Language) string { return t.form.DetailIn(l) }

// Parts is the form's detail as the texts it is made of.
func (t formDetail) Parts() i18n.Text { return t.form.detail() }
