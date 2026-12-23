package inbound

import (
	"context"
	"maps"
	"net/http"
	"slices"
	"strings"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"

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

// Verify returns the executor's reply to a verified callback; every other outcome is the refusal it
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
	default:
		return nil, inboundfacts.ErrUnavailable
	}
}

// Headers are the headers of a callback the adapter can read: the named ones and the media type,
// but only of those that carry a signature or a secret token, never a browser's or a proxy's credentials.
func Headers(from http.Header, names []string) []*v1.CallbackHeader {
	var headers []*v1.CallbackHeader
	for _, name := range append(slices.Clone(names), "Content-Type") {
		if !allowedHeader(name) {
			continue
		}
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

// SignedHeaders are every header of a callback that carries a signature, a secret token or the
// sender's authorization, and the media type: what an adapter that names no headers can read.
func SignedHeaders(from http.Header) []*v1.CallbackHeader {
	names := slices.DeleteFunc(slices.Sorted(maps.Keys(from)), func(name string) bool { return strings.EqualFold(name, "Content-Type") })
	return Headers(from, names)
}

// Only signature headers, a secret token and the media type cross the executor boundary.
func allowedHeader(name string) bool {
	name = strings.ToLower(name)
	return name == "authorization" || name == "content-type" ||
		(strings.HasPrefix(name, "x-") && (strings.Contains(name, "signature") || strings.HasSuffix(name, "-nonce") || strings.HasSuffix(name, "-secret-token")))
}
