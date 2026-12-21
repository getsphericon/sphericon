package problem

import (
	"errors"
	"net/http"

	"github.com/samber/lo"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/apiversion"
)

// The refusals every surface answers alike (review rule 15): a handler returns the module's error
// and refusal turns it into the problem, so no handler maps them itself. The core error types know
// nothing of HTTP; this is where they meet a status. A module's sentinel refusal
// (validation.RefusalError) carries its kind, which decides the status (not found 404, refused 400,
// conflict 409, denied 403, unauthorized 401, an invalid reference 400, incomplete 428, a capability
// the License does not include 402, an Idempotency-Key kept for another request 422, a resource no longer usable 410), and the code it was marked with,
// which the problem carries as it is (refusalBody).

// refusal is the status and the problem err is answered with, or false when err is not one of the
// refusals a module decides.
func refusal(err error) (int, *siteapi.ProblemDetails, bool) {
	if errors.Is(err, workspaces.ErrNotFound) {
		// An unknown Workspace and one the caller is not a member of read the same.
		return http.StatusNotFound, Body(http.StatusNotFound, "workspace not found"), true
	}
	if used, ok := errors.AsType[*liveuse.Error](err); ok {
		return http.StatusConflict, inUseBody(used), true
	}
	// A refused User deletion: its answer always lists the Workspaces the User solely owns.
	if refused, ok := errors.AsType[*users.DeletionRefusedError](err); ok {
		status, p := refusalBody(refused.Reason, refused.Reason.Message())
		p.Workspaces = mapper.SoleOwnedWorkspaces(refused.Workspaces)
		return status, p, true
	}
	if form, ok := errors.AsType[*validation.FieldsError](err); ok {
		status := kindStatus(validation.KindRefused)
		p := Body(status, form.Detail())
		p.Errors = fieldProblems(fieldsOf(form))
		return status, p, true
	}

	// A module's sentinel refusal. The detail is the message of the outermost refusal in the chain,
	// so a refusal made With a detail shows it.
	if refused, ok := errors.AsType[*validation.RefusalError](err); ok {
		status, p := refusalBody(refused, validation.Message(err))
		// A refused lift of an opt-out names how the person stopped (ADR 0270).
		if notLiftable, ok := errors.AsType[*unsubscribes.NotLiftableError](err); ok && notLiftable.Via != "" {
			p.Via = siteapi.NewOptString(string(notLiftable.Via))
		}
		// A refused version lists the versions the instance serves (ADR 0222).
		if refused.Code() == validation.CodeUnknownAPIVersion {
			p.ServedVersions = lo.Map(apiversion.Versions, func(v apiversion.Version, _ int) siteapi.APIVersion {
				return siteapi.APIVersion(v)
			})
		}
		return status, p, true
	}
	return 0, nil, false
}

// refusalBody is the status and the problem of the refusal r worded by detail: its kind decides the
// status, its code is the problem's code, and the field it names lists detail.
func refusalBody(r *validation.RefusalError, detail string) (int, *siteapi.ProblemDetails) {
	status := kindStatus(r.Kind())
	code := r.Code()
	p := fieldBody(status, r.Field(), code, detail)
	if code == "" {
		code = kindCode(r.Kind(), status)
	}
	p.Code = mapper.Code(code)
	return status, p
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
func fieldBody(status int, field string, code validation.Code, detail string) *siteapi.ProblemDetails {
	p := Body(status, detail)
	if field != "" {
		p.Errors = fieldProblems([]fieldFailure{{pointer: namePointer(field), code: fieldCode(status, code), detail: detail}})
	}
	return p
}

// fieldsOf is the entries of a refused form's `errors`: one per failure, in the order the module
// reported the fields.
func fieldsOf(form *validation.FieldsError) []fieldFailure {
	var out []fieldFailure
	for _, f := range form.Fields {
		for _, message := range f.Messages {
			out = append(out, fieldFailure{pointer: namePointer(f.Name), code: fieldCode(http.StatusBadRequest, f.Code), detail: message})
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

// inUseBody is the problem of a removal refused because live work uses the row (ADR 0049):
// `usedBy` names the users, with a count only for an entry that stands for several rows.
func inUseBody(e *liveuse.Error) *siteapi.ProblemDetails {
	p := Body(http.StatusConflict, e.Error())
	p.Code = mapper.Code(validation.CodeInUse)
	p.UsedBy = lo.Map(e.Users, func(u liveuse.User, _ int) siteapi.UsedBy {
		by := siteapi.UsedBy{Kind: mapper.UsedByKind(u.Kind), ID: convert.ID[siteapi.EntityID](u.ID), Name: u.Name}
		if u.Count > 0 {
			by.Count = siteapi.NewOptInt32(narrow.Int32(u.Count))
		}
		return by
	})
	return p
}

// ReviewRefusal is the refusal err as a Broadcast's review lists it (ADR 0272): the code, the
// message and the JSON Pointer of the field at fault ("" for none) that Schedule would answer it
// with, read the same way, though nothing is answered or logged here. err is a refusal of a domain
// module.
func ReviewRefusal(err error) siteapi.ReviewRefusal {
	_, p, _ := refusal(err)
	out := siteapi.ReviewRefusal{Code: p.Code, Message: p.Detail.Or("")}
	if len(p.Errors) > 0 {
		out.Field = siteapi.NewOptString(p.Errors[0].Pointer)
	}
	return out
}

// ExternalReviewRefusal is ReviewRefusal on /api.
func ExternalReviewRefusal(err error) externalapi.ReviewRefusal {
	r := ReviewRefusal(err)
	return externalapi.ReviewRefusal{Code: mapper.ExternalCode(r.Code), Message: r.Message, Field: externalapi.OptString(r.Field)}
}
