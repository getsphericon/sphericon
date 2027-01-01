package oauth_test

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The internal hosts an operator allows are for what is configured on the Instance. A client_id is
// the text of an anonymous request, so no metadata document is fetched from one, while a delivery to
// the same host still arrives.
func TestAnAllowlistedHostServesDeliveriesAndNoMetadataDocument(t *testing.T) {
	connected := make(chan struct{}, 10)
	received := make(chan string, 10)
	internal := httptest.NewUnstartedServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		received <- r.Method + " " + r.URL.Path
	}))
	internal.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			connected <- struct{}{}
		}
	}
	internal.Start()
	t.Cleanup(internal.Close)
	allow, err := webhook.ParseAllowlist(internal.Listener.Addr().String())
	require.NoError(t, err)
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.OutboundAllow = allow }))

	rec := metadataAuthorize(t, env, applink.At("", "client.json").On(origin.HTTPS(internal.Listener.Addr().String())), metadataRedirectURI)

	assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	assert.Empty(t, connected, "nothing connects to the host")

	delivery, err := http.NewRequestWithContext(t.Context(), http.MethodPost, applink.At("", "hook").On(origin.Origin(internal.URL)), http.NoBody)
	require.NoError(t, err)
	resp, err := testhelper.Module[app.DeliveryClient](env).Do(delivery)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	assert.Equal(t, "POST /hook", <-received)
}
