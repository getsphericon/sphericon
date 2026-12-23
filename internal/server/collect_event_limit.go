package server

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"

	"github.com/getsphericon/sphericon/internal/api/collect/collecterror"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

// collectEventLimit enforces the per-event cap inside a /collect/events batch
// before the ogen decoder runs (ADR 0025): each element of "events" may be at most
// limit bytes as sent. The body is already capped as a whole by bodyLimit and read by
// noNUL, so it is read again here and handed back to ogen. Size is the element's exact
// serialized length. A body that does not parse is passed through untouched: ogen
// answers the 400, there is nothing to cap. The batch cap and the cap of a single
// event (identify) stay with bodyLimit.
func collectEventLimit(limit int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost || r.URL.Path != paths.Collect+"/events" || r.Body == nil {
				next.ServeHTTP(w, r)
				return
			}
			// noNUL, which runs before, has read the body and refused one over the batch cap.
			raw, err := io.ReadAll(r.Body)
			if err != nil {
				collecterror.Write(r.Context(), w, response.Of(r.Context(), err))
				return
			}
			if eventOverLimit(raw, limit) {
				countRefusedRequest(r.Context(), r, raw)
				tooLarge := &http.MaxBytesError{Limit: limit}
				failure := response.Body(http.StatusRequestEntityTooLarge, tooLarge.Error())
				collecterror.Write(r.Context(), w, failure)
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(raw))
			next.ServeHTTP(w, r)
		})
	}
}

// eventOverLimit reports whether any element of the top-level "events" array is
// longer than limit bytes. Anything unparsable reports false.
func eventOverLimit(body []byte, limit int64) bool {
	dec := json.NewDecoder(bytes.NewReader(body))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return false
	}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return false
		}
		if key != "events" {
			var skip json.RawMessage
			if dec.Decode(&skip) != nil {
				return false
			}
			continue
		}
		if tok, err := dec.Token(); err != nil || tok != json.Delim('[') {
			return false
		}
		for dec.More() {
			var event json.RawMessage
			if dec.Decode(&event) != nil {
				return false
			}
			if int64(len(event)) > limit {
				return true
			}
		}
		return false
	}
	return false
}
