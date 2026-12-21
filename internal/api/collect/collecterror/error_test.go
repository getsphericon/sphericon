package collecterror_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/api/collect/collecterror"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

func TestCollectRendersOnlyIngestionReasons(t *testing.T) {
	for name, tc := range map[string]struct {
		status int
		reason validation.Code
		want   string
	}{
		"a refusal of another surface":  {http.StatusConflict, validation.CodeTopicFixed, "invalid_state"},
		"a development schema guard":    {http.StatusServiceUnavailable, validation.CodeMigrationsPending, "migrations_pending"},
		"a request too large to decode": {http.StatusRequestEntityTooLarge, validation.CodePayloadTooLarge, "payload_too_large"},
	} {
		t.Run(name, func(t *testing.T) {
			failure := response.Body(tc.status, "refused")
			failure.Code = tc.reason
			w := httptest.NewRecorder()
			collecterror.Write(t.Context(), w, failure)
			require.Equal(t, tc.status, w.Code)
			require.Equal(t, "application/problem+json", w.Header().Get("Content-Type"))
			var body struct {
				Status int    `json:"status"`
				Code   string `json:"code"`
			}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
			require.Equal(t, tc.status, body.Status)
			require.Equal(t, tc.want, body.Code)
		})
	}
}

func TestCollectKeepsTheRetryDelayForANewLimit(t *testing.T) {
	failure := response.Body(http.StatusTooManyRequests, "try later")
	failure.Code = "future_limit"
	failure.RetryAfter = new(int32(7))
	w := httptest.NewRecorder()
	collecterror.Write(t.Context(), w, failure)
	require.Equal(t, http.StatusTooManyRequests, w.Code)
	require.Equal(t, "7", w.Header().Get("Retry-After"))
	require.JSONEq(t, `{"code":"rate_limited","detail":"try later","title":"Too Many Requests","status":429,"retryAfter":7}`, w.Body.String())
}

func TestCollectRetainsFieldDetailsWhenTheReasonIsPrivate(t *testing.T) {
	failure := response.Body(http.StatusBadRequest, "invalid body")
	failure.Fields = []response.FieldFailure{
		{Code: "future_rule", Detail: "invalid event"},
		{Code: validation.CodeRequired, Detail: "missing action"},
	}
	w := httptest.NewRecorder()
	collecterror.Write(t.Context(), w, failure)
	require.JSONEq(t, `{
        "code":"invalid_request","status":400,"title":"Bad Request","detail":"invalid body",
        "errors":[
            {"pointer":"","code":"invalid_value","detail":"invalid event"},
            {"pointer":"","code":"required","detail":"missing action"}
        ]
    }`, w.Body.String())
}
