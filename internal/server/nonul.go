package server

import (
	"bytes"
	"io"
	"net/http"
	"strings"

	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/jsonvalue"
)

// maxJSONDepth is how deep the objects and arrays of a request body nest at most. The contract bounds
// no depth of a Condition, whose decoding and refusal cost grows with it; a Condition a person
// builds stays far under it.
const maxJSONDepth = 200

// noNUL refuses a request that carries a NUL character, in its path, its query or a JSON body
// (as the raw byte or as the escape \u0000). PostgreSQL stores no NUL in text and cannot parse
// the escape into jsonb, so such a value would otherwise reach a query and fail it as a 500, or
// sit in a stored document until a later cast over it (an erasure's jsonb lookup) fails.
// The body of an upload (Uploads) is not read: it is large, this runs before the request is
// authenticated, and a picture holds NUL bytes as data. The module that reads an uploaded text file
// refuses a NUL in it. A JSON body nested deeper than maxJSONDepth is refused here too, before a
// decoder reads it. Run it after bodyLimit: the body it reads is already capped.
func (failures requestFailures) noNUL(files Uploads) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.ContainsRune(r.URL.Path, 0) || strings.Contains(r.URL.RawQuery, "%00") {
				countRefusedRequest(r.Context(), r, nil)
				failures.write(r.Context(), w, r, response.Body(http.StatusBadRequest, i18n.TIn(i18n.Of(r.Context()), i18n.ProblemNul, nil)))
				return
			}
			_, isUpload := files.of(r)
			// ContentLength 0 is a request without a body (a GET): there is nothing to read.
			if !isUpload && r.ContentLength != 0 && r.Body != nil && r.Body != http.NoBody {
				body, err := io.ReadAll(r.Body)
				if err != nil {
					countRefusedRequest(r.Context(), r, nil)
					failures.write(r.Context(), w, r, response.Of(r.Context(), err))
					return
				}
				if jsonvalue.HoldsNUL(body) {
					countRefusedRequest(r.Context(), r, body)
					failures.write(r.Context(), w, r, response.Body(http.StatusBadRequest, i18n.TIn(i18n.Of(r.Context()), i18n.ProblemNul, nil)))
					return
				}
				if jsonvalue.DeeperThan(body, maxJSONDepth) {
					countRefusedRequest(r.Context(), r, nil)
					failures.write(r.Context(), w, r, response.Body(http.StatusBadRequest, i18n.TIn(i18n.Of(r.Context()), i18n.ProblemTooDeep, nil)))
					return
				}
				r.Body = io.NopCloser(bytes.NewReader(body))
				r = r.WithContext(withEventsOf(r.Context(), r, body))
			}
			next.ServeHTTP(w, r)
		})
	}
}
