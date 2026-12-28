// Package external renders the external API's Problem Details.
package external

import (
	"context"
	"net/http"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/problem/external/mapping"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/retryable"
)

var mapper mapping.Converter = &mapping.ConverterImpl{}

// NewError is the ogen error response for /api.
func NewError(ctx context.Context, err error) *externalapi.ProblemDetailsStatusCodeWithHeaders {
	f := response.Of(ctx, err)
	return &externalapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: f.Status, Response: mapper.Problem(f)}
}

// Item renders a failed batch item and locates its field errors within the request. An item that
// failed with a 5xx may succeed when sent again, so the answer is not kept under an Idempotency-Key
// (ADR 0222).
func Item(ctx context.Context, err error, at string) externalapi.ProblemDetails {
	f := response.Of(ctx, err)
	if f.Status >= http.StatusInternalServerError {
		retryable.Note(ctx, retryable.Mark(err))
	}
	p := mapper.Problem(f)
	for i := range p.Errors {
		p.Errors[i].Pointer = at + p.Errors[i].Pointer
	}
	return p
}

// ReviewRefusal is the refusal as a Broadcast review lists it (ADR 0272).
func ReviewRefusal(err error) externalapi.ReviewRefusal {
	f, _ := response.Refusal(i18n.English, err)
	out := externalapi.ReviewRefusal{Code: mapper.Code(f.Code), Message: *f.Detail}
	if len(f.Fields) > 0 {
		out.Field = externalapi.NewOptString(f.Fields[0].Path.Pointer())
	}
	return out
}

// ErrorHandler renders errors from middleware or from ogen outside its NewError path.
func ErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	Write(ctx, w, response.Of(ctx, err))
}

// Write renders a classified failure directly to the response writer.
func Write(ctx context.Context, w http.ResponseWriter, f response.Failure) {
	p := mapper.Problem(f)
	response.Write(ctx, w, f, &p)
}
