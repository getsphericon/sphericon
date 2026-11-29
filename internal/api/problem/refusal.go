package problem

import (
	"errors"
	"net/http"

	"github.com/samber/lo"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// The refusals every surface answers alike (review rule 15): a handler returns the module's error
// and refusal turns it into the problem, so no handler maps them itself. The core error types know
// nothing of HTTP; this is where they meet a status. A module's sentinel refusal
// (validation.RefusalError) carries its kind, which decides the status (not found 404, refused 422,
// conflict 409, denied 403, unauthorized 401, an invalid reference 400, incomplete 428, a capability
// the License does not include 402), and the code it was marked with, which the problem carries as
// it is (refusalBody).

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
		p := Body(http.StatusUnprocessableEntity, form.Detail())
		p.Errors = siteapi.NewOptProblemDetailsErrors(siteapi.ProblemDetailsErrors(form.Messages()))
		return http.StatusUnprocessableEntity, p, true
	}

	// A module's sentinel refusal. The detail is the message of the outermost refusal in the chain,
	// so a refusal made With a detail shows it.
	if refused, ok := errors.AsType[*validation.RefusalError](err); ok {
		status, p := refusalBody(refused, validation.Message(err))
		return status, p, true
	}
	// Content that cannot render is the author's to fix; the error carries the reason.
	if errors.Is(err, emailrender.ErrInvalidContent) {
		return http.StatusUnprocessableEntity, Body(http.StatusUnprocessableEntity, err.Error()), true
	}
	return 0, nil, false
}

// refusalBody is the status and the problem of the refusal r worded by detail: its kind decides the
// status, its code is the problem's code, and the field it names lists detail.
func refusalBody(r *validation.RefusalError, detail string) (int, *siteapi.ProblemDetails) {
	status := kindStatus(r.Kind())
	p := fieldBody(status, r.Field(), detail)
	if code := r.Code(); code != "" {
		p.Code = siteapi.NewOptProblemCode(siteapi.ProblemCode(code))
	}
	return status, p
}

// kindStatus is the status every surface answers a refusal of kind with.
func kindStatus(kind validation.Kind) int {
	switch kind {
	case validation.KindRefused:
		return http.StatusUnprocessableEntity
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
	}
	return http.StatusUnprocessableEntity
}

// fieldBody is the problem of a refusal that names the request field it is about, or the plain
// problem when field is "".
func fieldBody(status int, field, detail string) *siteapi.ProblemDetails {
	p := Body(status, detail)
	if field != "" {
		p.Errors = siteapi.NewOptProblemDetailsErrors(siteapi.ProblemDetailsErrors{field: {detail}})
	}
	return p
}

// inUseBody is the problem of a removal refused because live work uses the row (ADR 0049):
// `usedBy` names the users, with a count only for an entry that stands for several rows.
func inUseBody(e *liveuse.Error) *siteapi.ProblemDetails {
	p := Body(http.StatusConflict, e.Error())
	p.UsedBy = lo.Map(e.Users, func(u liveuse.User, _ int) siteapi.UsedBy {
		by := siteapi.UsedBy{Kind: mapper.UsedByKind(u.Kind), ID: siteapi.EntityId(u.ID), Name: u.Name}
		if u.Count > 0 {
			by.Count = siteapi.NewOptInt32(narrow.Int32(u.Count))
		}
		return by
	})
	return p
}
