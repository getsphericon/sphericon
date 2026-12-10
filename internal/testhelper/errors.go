package testhelper

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// ErrorContainsOrNone is the assertion of a table row whose expected error is a text: a row with
// none expects no error, any other expects an error that contains it.
func ErrorContainsOrNone(tb testing.TB, err error, want string) {
	tb.Helper()
	if want == "" {
		assert.NoError(tb, err)
		return
	}
	assert.ErrorContains(tb, err, want)
}

// ErrOf is the error of a call of the external client that answers a body or an empty success with
// its headers: a test of a delete or an erasure asks only whether it failed, as the call read before
// the rate limit headers were declared (ADR 0222).
func ErrOf[T any](_ T, err error) error {
	return err
}

// ResponseOf is the body of a call of the external client that answers it with its headers (ADR
// 0222), for a test that reads only the body.
func ResponseOf[H interface{ GetResponse() T }, T any](res H, err error) (*T, error) {
	if err != nil {
		return nil, err
	}
	body := res.GetResponse()
	return &body, nil
}
