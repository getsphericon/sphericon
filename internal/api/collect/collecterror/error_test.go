package collecterror_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/api/collect/collecterror"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

func TestCollectFallsBackToTheStatusForUnknownReasons(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		reason := rapid.String().Draw(rt, "reason")
		failure := response.Body(http.StatusConflict, "refused")
		failure.Code = validation.Code("future_" + reason)
		w := httptest.NewRecorder()
		collecterror.Write(rt.Context(), w, failure)
		var body struct {
			Code string `json:"code"`
		}
		require.NoError(rt, json.Unmarshal(w.Body.Bytes(), &body))
		require.Equal(rt, "invalid_state", body.Code)
	})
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
		{Code: validation.CodeTopicFixed, Detail: "invalid event"},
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
