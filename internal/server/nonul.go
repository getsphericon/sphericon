package server

import (
	"bytes"
	"io"
	"net/http"
	"strings"

	"github.com/getsphericon/sphericon/internal/api/problem/response"
)

// noNUL refuses a request that carries a NUL character, in its path, its query or a JSON body
// (as the raw byte or as the escape \u0000). PostgreSQL stores no NUL in text and cannot parse
// the escape into jsonb, so such a value would otherwise reach a query and fail it as a 500, or
// sit in a stored document until a later cast over it (an erasure's jsonb lookup) fails.
// The body of a binary upload (a picture, Uploads) is not read: it holds NUL bytes as data and
// never reaches a text column. Run it after bodyLimit: the body it reads is already capped.
func (failures requestFailures) noNUL(files Uploads) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.ContainsRune(r.URL.Path, 0) || strings.Contains(r.URL.RawQuery, "%00") {
				countRefusedRequest(r.Context(), r, nil)
				failures.write(r.Context(), w, r, response.Body(http.StatusBadRequest, "NUL characters are not allowed"))
				return
			}
			upload, isUpload := files.of(r)
			binary := isUpload && upload.binary
			// ContentLength 0 is a request without a body (a GET): there is nothing to read.
			if !binary && r.ContentLength != 0 && r.Body != nil && r.Body != http.NoBody {
				body, err := io.ReadAll(r.Body)
				if err != nil {
					countRefusedRequest(r.Context(), r, nil)
					failures.write(r.Context(), w, r, response.Of(r.Context(), err))
					return
				}
				if containsNUL(body) {
					countRefusedRequest(r.Context(), r, body)
					failures.write(r.Context(), w, r, response.Body(http.StatusBadRequest, "NUL characters are not allowed"))
					return
				}
				r.Body = io.NopCloser(bytes.NewReader(body))
				r = r.WithContext(withEventsOf(r.Context(), r, body))
			}
			next.ServeHTTP(w, r)
		})
	}
}

// containsNUL reports whether a JSON document holds a NUL byte or the escape \u0000. A backslash
// pairs with the character after it, so the text \\u0000 (an escaped backslash, then u0000) is not
// an escape.
func containsNUL(body []byte) bool {
	for i := 0; i < len(body); i++ {
		switch body[i] {
		case 0:
			return true
		case '\\':
			if bytes.HasPrefix(body[i+1:], []byte("u0000")) {
				return true
			}
			i++ // the escaped character, so a pair of backslashes is skipped as one
		}
	}
	return false
}
