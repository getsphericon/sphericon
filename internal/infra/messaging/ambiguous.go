package messaging

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"syscall"
)

// Ambiguous is err marked ErrAmbiguous when it is a transport failure after the request may have
// reached the provider: a timeout, a deadline, a connection reset or closed, an answer cut short.
// An error that says the request was never written (a refused or timed-out dial, a name that does
// not resolve, a TLS handshake that never finished) and any other error are returned as they are,
// so an adapter calls it on the error of its send and wraps nothing it has classified itself.
// The chain of err is kept.
func Ambiguous(err error) error {
	if err == nil || !unanswered(err) {
		return err
	}
	return fmt.Errorf("%w: %w", ErrAmbiguous, err)
}

func unanswered(err error) bool {
	if opErr, ok := errors.AsType[*net.OpError](err); ok && opErr.Op == "dial" {
		return false
	}
	if _, ok := errors.AsType[*net.DNSError](err); ok {
		return false
	}
	if strings.Contains(err.Error(), "TLS handshake timeout") {
		return false
	}
	if netErr, ok := errors.AsType[net.Error](err); ok && netErr.Timeout() {
		return true
	}
	return errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) ||
		errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.EPIPE) || errors.Is(err, net.ErrClosed)
}
