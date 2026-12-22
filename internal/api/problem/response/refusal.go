package response

import (
	"errors"
	"net/http"

	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// The refusals every surface answers alike (review rule 15): a handler returns the module's error
// and refusal turns it into the problem, so no handler maps them itself. The core error types know
// nothing of HTTP; this is where they meet a status. A module's sentinel refusal
// (validation.RefusalError) carries its kind, which decides the status (not found 404, refused 400,
// conflict 409, denied 403, unauthorized 401, an invalid reference 400, incomplete 428, a capability
// the License does not include 402, an Idempotency-Key kept for another request 422, a resource no longer usable 410), and the code it was marked with,
// which the problem carries as it is (refusalBody).

// Refusal is the failure err is answered with, or false when err is not one of the
// refusals a module decides.
func Refusal(err error) (Failure, bool) {
	if errors.Is(err, workspaces.ErrNotFound) {
		// An unknown Workspace and one the caller is not a member of read the same.
		return Body(http.StatusNotFound, "workspace not found"), true
	}
	if used, ok := errors.AsType[*liveuse.Error](err); ok {
		p := Body(http.StatusConflict, used.Error())
		p.Code = validation.CodeInUse
		p.UsedBy = used.Users
		return p, true
	}
	// A refused User deletion: its answer always lists the Workspaces the User solely owns.
	if refused, ok := errors.AsType[*users.DeletionRefusedError](err); ok {
		p := refusalBody(refused.Reason, refused.Reason.Message())
		p.Workspaces = refused.Workspaces
		return p, true
	}
	if form, ok := errors.AsType[*validation.FieldsError](err); ok {
		status := kindStatus(validation.KindRefused)
		p := Body(status, form.Detail())
		p.Fields = fieldsOf(form)
		return p, true
	}

	// A module's sentinel refusal. The detail is the message of the outermost refusal in the chain,
	// so a refusal made With a detail shows it.
	if refused, ok := errors.AsType[*validation.RefusalError](err); ok {
		p := refusalBody(refused, validation.Message(err))
		// A refused lift of an opt-out names how the person stopped (ADR 0270).
		if notLiftable, ok := errors.AsType[*unsubscribes.NotLiftableError](err); ok && notLiftable.Via != "" {
			p.Via = string(notLiftable.Via)
		}
		// A refused Key rotation names the one whose overlap still runs (ADR 0344).
		if overlap, ok := errors.AsType[*validation.OverlapError](err); ok {
			p.KeyRotation = &KeyRotation{StartedAt: overlap.StartedAt, PreviousKeyExpiresAt: overlap.PreviousKeyExpiresAt}
		}
		return p, true
	}
	return Failure{}, false
}

// refusalBody is the status and the problem of the refusal r worded by detail: its kind decides the
// status, its code is the problem's code, and the field it names lists detail.
func refusalBody(r *validation.RefusalError, detail string) Failure {
	status := kindStatus(r.Kind())
	code := r.Code()
	p := fieldBody(status, r.Field(), code, detail)
	if code == "" {
		code = kindCode(r.Kind(), status)
	}
	p.Code = code
	return p
}

// kindStatus is the status every surface answers a refusal of kind with.
func kindStatus(kind validation.Kind) int {
	switch kind {
	case validation.KindRefused:
		return http.StatusBadRequest
	case validation.KindNotFound:
		return http.StatusNotFound
	case validation.KindConflict:
		return http.StatusConflict
	case validation.KindDenied:
		return http.StatusForbidden
	case validation.KindUnauthorized:
		return http.StatusUnauthorized
	case validation.KindInvalidReference:
		return http.StatusBadRequest
	case validation.KindIncomplete:
		return http.StatusPreconditionRequired
	case validation.KindUnlicensed:
		return http.StatusPaymentRequired
	case validation.KindUnprocessable:
		return http.StatusUnprocessableEntity
	case validation.KindUnavailable:
		return http.StatusServiceUnavailable
	case validation.KindGone:
		return http.StatusGone
	}
	return http.StatusBadRequest
}

// kindCode is the code a refusal of kind answers with when its module names none: its status's
// generic code, except for an invalid reference, which shares its status with a refused input and
// has a code of its own.
func kindCode(kind validation.Kind, status int) validation.Code {
	if kind == validation.KindInvalidReference {
		return validation.CodeInvalidReference
	}
	return StatusCode(status)
}

// fieldBody is the problem of a refusal that names the request field it is about, or the plain
// problem when field is "".
func fieldBody(status int, field string, code validation.Code, detail string) Failure {
	p := Body(status, detail)
	if field != "" {
		p.Fields = []FieldFailure{{Path: namePath(field), Code: fieldCode(status, code), Detail: detail}}
	}
	return p
}

// fieldsOf is the entries of a refused form's `errors`: one per failure, in the order the module
// reported the fields.
func fieldsOf(form *validation.FieldsError) []FieldFailure {
	var out []FieldFailure
	for _, f := range form.Fields {
		for _, message := range f.Messages {
			out = append(out, FieldFailure{Path: namePath(f.Name), Code: fieldCode(http.StatusBadRequest, f.Code), Detail: message})
		}
	}
	return out
}

// fieldCode is the code of a refused field: the refusal's own, otherwise `invalid_value` for an
// input the rule refused and the status's generic code for a state that refuses it.
func fieldCode(status int, code validation.Code) validation.Code {
	switch {
	case code != "":
		return code
	case status == http.StatusBadRequest:
		return validation.CodeInvalidValue
	}
	return StatusCode(status)
}
