package problem_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/ogen-go/ogen/ogenerrors"
	"github.com/ogen-go/ogen/validate"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ee/api/service/serviceerror"
	"github.com/getsphericon/sphericon/ee/api/staff/staffeeerror"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/forms/formerror"
	externalproblem "github.com/getsphericon/sphericon/internal/api/problem/external"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/api/staff/stafferror"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

var errMissing = validation.NotFound("thing not found", i18n.ErrorsContactNotFound)

var errForbidden = validation.Denied("not allowed", i18n.ErrorsContactNotFound).Coded(validation.CodePermissionRequired)

var errGone = validation.Gone("link expired", i18n.ErrorsContactNotFound)

// errWrongMediaType is ogen's refusal of a body sent as text/plain.
var errWrongMediaType = &ogenerrors.DecodeRequestError{Err: validate.InvalidContentType("text/plain")}

var errUnlicensed = validation.Unlicensed("not licensed", i18n.ErrorsContactNotFound)

// errWait is a budget of a module spent for a minute.
var errWait = &ratelimit.WaitError{Policy: ratelimit.PolicyTestSend, Wait: time.Minute, Limit: 5, At: time.Now()}

// answer is what a surface's NewError answered: the status, the code and the detail.
type answer struct {
	status       int
	code, detail string
}

// These surfaces expose the full refusal vocabulary. Collect and Site test their own projections.
var surfaces = map[string]func(context.Context, error) answer{
	"external": func(ctx context.Context, err error) answer {
		p := externalproblem.NewError(ctx, err)
		return answer{p.StatusCode, string(p.Response.Code), p.Response.Detail.Or("")}
	},
	"forms": func(ctx context.Context, err error) answer {
		p := formerror.NewError(ctx, err)
		return answer{p.StatusCode, string(p.Response.Code), p.Response.Detail.Or("")}
	},
	"staff": func(ctx context.Context, err error) answer {
		p := stafferror.NewError(ctx, err)
		return answer{p.StatusCode, string(p.Response.Code), p.Response.Detail.Or("")}
	},
	"staffee": func(ctx context.Context, err error) answer {
		p := staffeeerror.NewError(ctx, err)
		return answer{p.StatusCode, string(p.Response.Code), p.Response.Detail.Or("")}
	},
	"service": func(ctx context.Context, err error) answer {
		p := serviceerror.NewError(ctx, err)
		return answer{p.StatusCode, string(p.Response.Code), p.Response.Detail.Or("")}
	},
}

// Each of these surfaces answers a refusal with its own copy of the one problem: the status, the detail and
// the code, which is the status's generic one where the refusal carries none. A refusal's detail is its message in the
// catalog.
func TestFullCataloguesAnswerARefusalAlike(t *testing.T) {
	for name, tc := range map[string]struct {
		err  error
		want answer
	}{
		"a refusal without a code":      {errMissing, answer{http.StatusNotFound, string(validation.CodeNotFound), "contact not found"}},
		"a refusal with a code":         {errForbidden, answer{http.StatusForbidden, string(validation.CodePermissionRequired), "contact not found"}},
		"a coded refusal on a field":    {errForbidden.On(fieldname.Name), answer{http.StatusForbidden, string(validation.CodePermissionRequired), "contact not found"}},
		"a coded refusal with args":     {errForbidden.Args(map[string]any{"Max": 1}), answer{http.StatusForbidden, string(validation.CodePermissionRequired), "contact not found"}},
		"a coded refusal with a detail": {errForbidden.With(i18n.Raw("why")), answer{http.StatusForbidden, string(validation.CodePermissionRequired), "contact not found: why"}},
		"a gone refusal":                {errGone, answer{http.StatusGone, string(validation.CodeGone), "contact not found"}},
		"an unlicensed refusal":         {errUnlicensed, answer{http.StatusPaymentRequired, string(validation.CodeLicenseRequired), "contact not found"}},
		"a refusal with a wait":         {errWait, answer{http.StatusTooManyRequests, string(validation.CodeRateLimited), "rate limit exceeded, retry later"}},
		"an answer of a handler":        {&response.Error{Status: http.StatusGone, Detail: "expired"}, answer{http.StatusGone, string(validation.CodeGone), "expired"}},
		"a fault":                       {errors.New("boom"), answer{http.StatusInternalServerError, "internal_error", ""}},
		"no credential sent":            {&ogenerrors.SecurityError{Err: ogenerrors.ErrSecurityRequirementIsNotSatisfied}, answer{http.StatusUnauthorized, string(validation.CodeUnauthorized), "authentication is required"}},
		"a credential check that fails": {&ogenerrors.SecurityError{Err: errors.New("dial tcp 10.0.0.5:5432: refused")}, answer{http.StatusInternalServerError, "internal_error", ""}},
		// ogen's own status for a body of a media type the operation does not take, not the 400 of a
		// body that does not decode.
		"a body of another media type": {errWrongMediaType, answer{http.StatusUnsupportedMediaType, string(validation.CodeInvalidRequest), errWrongMediaType.Error()}},
	} {
		t.Run(name, func(t *testing.T) {
			for surface, of := range surfaces {
				assert.Equal(t, tc.want, of(t.Context(), tc.err), surface)
			}
		})
	}
}

// A refused credential is a 401, but on the public forms, which do not tell an unknown key from an unknown form.
func TestARefusedCredentialIsUnauthorizedOutsideTheForms(t *testing.T) {
	refused := &ogenerrors.SecurityError{Err: auth.ErrUnauthorized}
	unauthorized := answer{http.StatusUnauthorized, string(validation.CodeUnauthorized), "authentication is required"}
	want := lo.MapValues(surfaces, func(func(context.Context, error) answer, string) answer { return unauthorized })
	want["forms"] = answer{http.StatusNotFound, string(validation.CodeNotFound), http.StatusText(http.StatusNotFound)}

	got := lo.MapValues(surfaces, func(of func(context.Context, error) answer, _ string) answer { return of(t.Context(), refused) })

	assert.Equal(t, want, got)
}

// A refusal's code reaches the external surface as its own enum member.
func TestARefusalCodeIsTheSurfacesOwnMember(t *testing.T) {
	got := externalproblem.NewError(t.Context(), errForbidden)
	assert.Equal(t, externalapi.ProblemCodePermissionRequired, got.Response.Code)
}

// No answer leaves without a code (ADR 0222): every status a problem can have gets one, the
// generic code of its status or of its class.
func TestEveryStatusHasACode(t *testing.T) {
	for _, status := range []int{
		http.StatusBadRequest, http.StatusUnauthorized, http.StatusPaymentRequired, http.StatusForbidden,
		http.StatusNotFound, http.StatusMethodNotAllowed, http.StatusConflict, http.StatusGone,
		http.StatusRequestEntityTooLarge, http.StatusUnsupportedMediaType, http.StatusPreconditionRequired,
		http.StatusTooManyRequests, http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable,
	} {
		assert.Contains(t, validation.Codes, response.StatusCode(status), "status %d", status)
		assert.Equal(t, string(response.StatusCode(status)), string(response.Body(status, "x").Code), "status %d", status)
	}
}
