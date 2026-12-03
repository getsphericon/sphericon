package messaging

import "strings"

// Redact is err with every occurrence of secret in its text replaced by placeholder, its chain kept
// for errors.Is and errors.As: an adapter's error that may quote a credential (a URL with a bot
// token, a request with an auth secret) reaches the user and the logs through it.
func Redact(err error, secret, placeholder string) error {
	return redacted{msg: strings.ReplaceAll(err.Error(), secret, placeholder), cause: err}
}

// redacted is an error whose text has a secret removed and whose cause is kept for Is and As.
type redacted struct {
	msg   string
	cause error
}

func (e redacted) Error() string { return e.msg }
func (e redacted) Unwrap() error { return e.cause }
