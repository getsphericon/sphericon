package webhook

import (
	"errors"
	"net/url"
	"strings"
)

// WithoutURL is err, of a request to a URL that is a secret, with a text that says what failed and holds
// no part of the URL's path or query. The *url.Error, which names the URL, is left out; errors.Is and
// errors.As find the cause beneath it.
//
// The cause may name a part of the URL as well: a parse error quotes what it could not read, and an
// answer that is not HTTP may repeat the request. net/url, net/http and net/textproto put such words in
// quotation marks, so the text ends at the first one.
func WithoutURL(err error) error {
	if wrapped, ok := errors.AsType[*url.Error](err); ok {
		err = wrapped.Err
	}
	return unquotedError{cause: err}
}

type unquotedError struct{ cause error }

func (e unquotedError) Error() string {
	text, _, _ := strings.Cut(e.cause.Error(), `"`)
	return strings.TrimSpace(text)
}

func (e unquotedError) Unwrap() error { return e.cause }
