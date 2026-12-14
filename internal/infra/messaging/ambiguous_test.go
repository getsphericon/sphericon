package messaging_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
)

type timeoutError struct{}

func (timeoutError) Error() string   { return "i/o timeout" }
func (timeoutError) Timeout() bool   { return true }
func (timeoutError) Temporary() bool { return true }

// A transport error is ambiguous when the request may have reached the provider, and not when it
// failed before it was written (ADR 0245).
func TestAmbiguousMarksATransportErrorAfterTheRequestWasWritten(t *testing.T) {
	for name, tc := range map[string]struct {
		err       error
		ambiguous bool
	}{
		"a timeout reading the answer": {&net.OpError{Op: "read", Err: timeoutError{}}, true},
		"a deadline":                   {fmt.Errorf("send: %w", context.DeadlineExceeded), true},
		"a connection reset":           {&net.OpError{Op: "read", Err: syscall.ECONNRESET}, true},
		"a broken pipe":                {&net.OpError{Op: "write", Err: syscall.EPIPE}, true},
		"the connection closed":        {&url.Error{Op: "Post", URL: "https://x", Err: io.EOF}, true},
		"an answer cut short":          {io.ErrUnexpectedEOF, true},
		"a refused connection":         {&net.OpError{Op: "dial", Err: syscall.ECONNREFUSED}, false},
		"a dial timeout":               {&net.OpError{Op: "dial", Err: timeoutError{}}, false},
		"a name that does not resolve": {&net.DNSError{Err: "no such host", Name: "x"}, false},
		"a TLS handshake timeout":      {errors.New("net/http: TLS handshake timeout"), false},
		"an error of the app's own":    {errors.New("invalid to address"), false},
	} {
		t.Run(name, func(t *testing.T) {
			got := messaging.Ambiguous(tc.err)
			assert.Equal(t, tc.ambiguous, errors.Is(got, messaging.ErrAmbiguous))
			assert.ErrorIs(t, got, tc.err, "the transport's own error stays in the chain")
		})
	}
	assert.NoError(t, messaging.Ambiguous(nil))
}
