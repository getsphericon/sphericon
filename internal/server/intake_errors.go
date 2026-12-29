package server

import (
	"context"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/intakerecord"
)

// collectErrors and externalErrors are the intake surfaces' Handlers whose NewError also hands the
// failure to the intake record, which keeps a request ogen could not decode (intakerecord).
type collectErrors struct {
	collectapi.Handler

	record intakerecord.Recorder
}

func (h collectErrors) NewError(ctx context.Context, err error) *collectapi.ProblemDetailsStatusCodeWithHeaders {
	res := h.Handler.NewError(ctx, err)
	h.record.Undecoded(ctx, err, res.Response.Detail.Or(""))
	return res
}

type externalErrors struct {
	externalapi.Handler

	record intakerecord.Recorder
}

func (h externalErrors) NewError(ctx context.Context, err error) *externalapi.ProblemDetailsStatusCodeWithHeaders {
	res := h.Handler.NewError(ctx, err)
	h.record.Undecoded(ctx, err, res.Response.Detail.Or(""))
	return res
}
