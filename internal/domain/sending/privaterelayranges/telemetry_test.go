package privaterelayranges_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/trace"

	"github.com/getsphericon/sphericon/internal/domain/sending/privaterelayranges"
	"github.com/getsphericon/sphericon/internal/infra/httptelemetry"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestHTTPSourceTracesThePrivateRelayFetch(t *testing.T) {
	recorder := testhelper.RecordSpans(t)
	ctx, parent := testhelper.TracedParent(t, "refresh Private Relay ranges")

	received := make(chan trace.SpanContext, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received <- testhelper.RemoteSpan(r)
		_, _ = w.Write([]byte("172.224.224.0/31,GB,GB-LND,London,\n"))
	}))
	t.Cleanup(srv.Close)

	source := privaterelayranges.NewHTTPSource(srv.URL, httptelemetry.New(httptelemetry.WithTimeout(time.Minute)))
	body, err := source.Fetch(ctx)
	require.NoError(t, err)
	require.NoError(t, body.Close())

	remote := testhelper.Receive(t, received, "the Private Relay source reached the server")
	testhelper.RequireClientSpan(t, recorder, remote, parent.SpanContext())
}
