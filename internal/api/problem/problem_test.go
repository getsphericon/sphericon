package problem_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/ogen-go/ogen/ogenerrors"
	"github.com/ogen-go/ogen/validate"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ee/api/service/serviceerror"
	"github.com/getsphericon/sphericon/ee/api/staff/staffeeerror"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/collect/collecterror"
	"github.com/getsphericon/sphericon/internal/api/problem"
	externalproblem "github.com/getsphericon/sphericon/internal/api/problem/external"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/api/staff/stafferror"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/server/formresources/formerror"
)

var errMissing = validation.NotFound("thing not found", i18n.ErrorsContactNotFound)

var errForbidden = validation.Denied("not allowed", i18n.ErrorsContactNotFound).Coded(validation.CodePermissionRequired)

var errGone = validation.Gone("link expired", i18n.ErrorsContactNotFound)
var errUnlicensed = validation.Unlicensed("not licensed", i18n.ErrorsContactNotFound)

// errWait is a budget of a module spent for a minute.
var errWait = &ratelimit.WaitError{Policy: ratelimit.PolicyTestSend, Wait: time.Minute, Limit: 5, At: time.Now()}

// answer is what a surface's NewError answered: the status, the code and the detail.
type answer struct {
	status       int
	code, detail string
}

// surfaces are the NewError of every surface, each read as an answer.
var surfaces = map[string]func(context.Context, error) answer{
	"external": func(ctx context.Context, err error) answer {
		p := externalproblem.NewError(ctx, err)
		return answer{p.StatusCode, string(p.Response.Code), p.Response.Detail.Or("")}
	},
	"collect": func(ctx context.Context, err error) answer {
		p := collecterror.NewError(ctx, err)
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

// Every surface answers a refusal with its own copy of the one problem: the status, the detail and
// the code, which is the status's generic one where the refusal carries none. A refusal's detail is its message in the
// catalog.
func TestEverySurfaceAnswersARefusalAlike(t *testing.T) {
	for name, tc := range map[string]struct {
		err  error
		want answer
	}{
		"a refusal without a code":      {errMissing, answer{http.StatusNotFound, string(validation.CodeNotFound), "contact not found"}},
		"a refusal with a code":         {errForbidden, answer{http.StatusForbidden, string(validation.CodePermissionRequired), "contact not found"}},
		"a coded refusal on a field":    {errForbidden.On(fieldname.Name), answer{http.StatusForbidden, string(validation.CodePermissionRequired), "contact not found"}},
		"a coded refusal with args":     {errForbidden.Args(map[string]any{"Max": 1}), answer{http.StatusForbidden, string(validation.CodePermissionRequired), "contact not found"}},
		"a coded refusal with a detail": {errForbidden.With("why"), answer{http.StatusForbidden, string(validation.CodePermissionRequired), "contact not found: why"}},
		"a gone refusal":                {errGone, answer{http.StatusGone, string(validation.CodeGone), "contact not found"}},
		"an unlicensed refusal":         {errUnlicensed, answer{http.StatusPaymentRequired, string(validation.CodeLicenseRequired), "contact not found"}},
		"a refusal with a wait":         {errWait, answer{http.StatusTooManyRequests, string(validation.CodeRateLimited), "rate limit exceeded, retry later"}},
		"an answer of a handler":        {&problem.Error{Status: http.StatusGone, Detail: "expired"}, answer{http.StatusGone, string(validation.CodeGone), "expired"}},
		"a fault":                       {errors.New("boom"), answer{http.StatusInternalServerError, "internal_error", ""}},
	} {
		t.Run(name, func(t *testing.T) {
			for surface, of := range surfaces {
				assert.Equal(t, tc.want, of(t.Context(), tc.err), surface)
			}
		})
	}
}

// A body ogen does not decode for its media type is answered with the status ogen gives it: a 415,
// not the 400 of a body that does not decode.
func TestEverySurfaceAnswersAWrongMediaTypeWith415(t *testing.T) {
	err := &ogenerrors.DecodeRequestError{Err: validate.InvalidContentType("text/plain")}
	want := answer{http.StatusUnsupportedMediaType, string(problem.StatusCode(http.StatusUnsupportedMediaType)), err.Error()}
	for surface, of := range surfaces {
		assert.Equal(t, want, of(t.Context(), err), surface)
	}
}

// A refusal's code reaches the external surface as its own enum member.
func TestARefusalCodeIsTheSurfacesOwnMember(t *testing.T) {
	got := externalproblem.NewError(t.Context(), errForbidden)
	assert.Equal(t, externalapi.ProblemCodePermissionRequired, got.Response.Code)
}

// Every code a refusal may carry is a member of every surface's own enum, which the problem answers
// it with as it is.
func TestEveryRefusalCodeReachesEverySurface(t *testing.T) {
	for _, code := range validation.Codes {
		refused := validation.Conflict("coded", i18n.ErrorsContactNotFound).Coded(code)
		for surface, of := range surfaces {
			assert.Equal(t, answer{http.StatusConflict, string(code), "contact not found"}, of(t.Context(), refused), surface)
		}
	}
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
		assert.Contains(t, validation.Codes, problem.StatusCode(status), "status %d", status)
		assert.Equal(t, string(problem.StatusCode(status)), string(response.Body(status, "x").Code), "status %d", status)
	}
}
