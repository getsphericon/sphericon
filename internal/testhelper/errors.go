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

// ErrOf is the error of a call that answers a body and an error, for a test that asks only whether
// the call failed.
func ErrOf[T any](_ T, err error) error {
	return err
}

// ResponseOf is the body of a call that answers it with the headers the server writes, for a test
// that reads only the body.
func ResponseOf[H interface{ GetResponse() T }, T any](res H, err error) (*T, error) {
	if err != nil {
		return nil, err
	}
	body := res.GetResponse()
	return &body, nil
}
