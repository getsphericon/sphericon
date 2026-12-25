// Package api_test holds what every surface the Enterprise Edition serves keeps alike.
package api_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ogen-go/ogen/ogenerrors"
	"github.com/ogen-go/ogen/validate"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/api/service/serviceerror"
	"github.com/getsphericon/sphericon/ee/api/staff/staffeeerror"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/api/staff/stafferror"
	"github.com/getsphericon/sphericon/internal/goverterenum/enumcasts"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// The packages that map enums between ent, the modules and the contracts (see the test of the same
// name in internal/goverterenum).
func TestAPIConvertsNoEnumByCast(t *testing.T) {
	casts := enumcasts.In(t,
		"github.com/getsphericon/sphericon/ee/api/staff",
		"github.com/getsphericon/sphericon/ee/api/staff/resources",
		"github.com/getsphericon/sphericon/ee/api/staff/staffeeerror/mapping",
		"github.com/getsphericon/sphericon/ee/api/service",
		"github.com/getsphericon/sphericon/ee/api/service/resources",
		"github.com/getsphericon/sphericon/ee/api/service/serviceerror/mapping",
	)
	require.Empty(t, casts, "enums converted by a plain conversion")
}

// answer is what a surface's NewError answered: the status, the code and the detail.
type answer struct {
	status       int
	code, detail string
}

// The Edition's surfaces answer a refusal as the core's part of the Staff console does, whose
// answers internal/api/problem tests.
func TestTheEditionsSurfacesAnswerARefusalAsTheCoresDo(t *testing.T) {
	core := func(ctx context.Context, err error) answer {
		p := stafferror.NewError(ctx, err)
		return answer{p.StatusCode, string(p.Response.Code), p.Response.Detail.Or("")}
	}
	surfaces := map[string]func(context.Context, error) answer{
		"staffee": func(ctx context.Context, err error) answer {
			p := staffeeerror.NewError(ctx, err)
			return answer{p.StatusCode, string(p.Response.Code), p.Response.Detail.Or("")}
		},
		"service": func(ctx context.Context, err error) answer {
			p := serviceerror.NewError(ctx, err)
			return answer{p.StatusCode, string(p.Response.Code), p.Response.Detail.Or("")}
		},
	}
	denied := validation.Denied("not allowed", i18n.ErrorsContactNotFound).Coded(validation.CodePermissionRequired)
	for name, err := range map[string]error{
		"a refusal without a code":      validation.NotFound("thing not found", i18n.ErrorsContactNotFound),
		"a refusal with a code":         denied,
		"a coded refusal on a field":    denied.On(fieldname.Name),
		"a coded refusal with args":     denied.Args(map[string]any{"Max": 1}),
		"a coded refusal with a detail": denied.With(i18n.Raw("why")),
		"a gone refusal":                validation.Gone("link expired", i18n.ErrorsContactNotFound),
		"an unlicensed refusal":         validation.Unlicensed("not licensed", i18n.ErrorsContactNotFound),
		"a refusal with a wait":         &ratelimit.WaitError{Policy: ratelimit.PolicyTestSend, Wait: time.Minute, Limit: 5, At: time.Now()},
		"an answer of a handler":        &response.Error{Status: 410, Detail: "expired"},
		"a fault":                       errors.New("boom"),
		"no credential sent":            &ogenerrors.SecurityError{Err: ogenerrors.ErrSecurityRequirementIsNotSatisfied},
		"a refused credential":          &ogenerrors.SecurityError{Err: auth.ErrUnauthorized},
		"a credential check that fails": &ogenerrors.SecurityError{Err: errors.New("dial tcp 10.0.0.5:5432: refused")},
		"a body of another media type":  &ogenerrors.DecodeRequestError{Err: validate.InvalidContentType("text/plain")},
	} {
		t.Run(name, func(t *testing.T) {
			want := core(t.Context(), err)
			for surface, of := range surfaces {
				assert.Equal(t, want, of(t.Context(), err), surface)
			}
		})
	}
}
