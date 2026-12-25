package inbound

import (
	"context"
	"log/slog"
	"net/http"
	"slices"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
)

// Verifier has the provider executor verify the callbacks of any Channel.
type Verifier struct {
	executor providerexec.CallbackExecutor
}

// NewVerifier returns the verifier over the executor; with none, every callback is unavailable.
func NewVerifier(executor providerexec.CallbackExecutor) *Verifier {
	return &Verifier{executor: executor}
}

// Verify returns the executor's reply to a verified callback. A callback the adapter does not support is
// acknowledged, as a Data source's is: its reply holds nothing to record. Every other outcome is the refusal it
// stands for.
func (v *Verifier) Verify(ctx context.Context, req *v1.VerifyCallbackRequest) (*v1.VerifyCallbackResponse, error) {
	if v.executor == nil {
		return nil, inboundfacts.ErrUnavailable
	}
	out, err := v.executor.VerifyCallback(ctx, req)
	if err != nil {
		return nil, inboundfacts.ErrUnavailable
	}
	switch out.GetOutcome() {
	case v1.CallbackOutcome_CALLBACK_OUTCOME_UNAUTHENTIC:
		return nil, inboundfacts.ErrUnauthentic
	case v1.CallbackOutcome_CALLBACK_OUTCOME_MALFORMED:
		return nil, inboundfacts.ErrMalformed
	case v1.CallbackOutcome_CALLBACK_OUTCOME_UNREADABLE:
		return nil, inboundfacts.ErrUnreadable
	case v1.CallbackOutcome_CALLBACK_OUTCOME_VERIFIED:
		return out, nil
	case v1.CallbackOutcome_CALLBACK_OUTCOME_UNSUPPORTED:
		// The Provider does not send it again, and it can be our own setup that the adapter does not know.
		slog.WarnContext(ctx, "inbound: the adapter does not support a callback", "provider_id", req.GetProviderId())
		return &v1.VerifyCallbackResponse{Outcome: out.GetOutcome()}, nil
	default:
		return nil, inboundfacts.ErrUnavailable
	}
}

// Headers are the headers of a callback that cross the executor boundary: those the Provider's manifest declares in
// request_headers, and the media type. Registration refuses a manifest that declares a browser's or a proxy's
// credentials, so the app keeps no filter of its own.
func Headers(from http.Header, declared []string) []*v1.CallbackHeader {
	names := lo.UniqBy(append(slices.Clone(declared), "Content-Type"), http.CanonicalHeaderKey)
	var headers []*v1.CallbackHeader
	for _, name := range names {
		if values := from.Values(name); len(values) != 0 {
			header := &v1.CallbackHeader{Name: name}
			for _, value := range values {
				header.Values = append(header.Values, []byte(value))
			}
			headers = append(headers, header)
		}
	}
	return headers
}
