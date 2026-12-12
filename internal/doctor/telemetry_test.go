package doctor_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/trace"

	"github.com/getsphericon/sphericon/internal/doctor"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestDefaultDoctorClientTracesItsHealthCheck(t *testing.T) {
	recorder := testhelper.RecordSpans(t)
	ctx, parent := testhelper.TracedParent(t, "doctor")

	received := make(chan trace.SpanContext, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received <- testhelper.RemoteSpan(r)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/healthz", http.NoBody)
	require.NoError(t, err)
	resp, err := doctor.DefaultSeams().HTTP.Do(req)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())

	remote := testhelper.Receive(t, received, "the health check reached the server")
	testhelper.RequireClientSpan(t, recorder, remote, parent.SpanContext())
}
