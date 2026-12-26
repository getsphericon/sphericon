package privaterelayranges_test

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/privaterelayranges"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The next fetch is a day away, so a read list leaves no connection open: an app that stopped would
// keep it, with its goroutine, until the server gives up.
func TestAReadListLeavesNoConnectionOpen(t *testing.T) {
	const list = "172.224.224.0/31,GB,GB-LND,London,\n"
	closed := make(chan struct{}, 1)
	apple := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, err := io.WriteString(w, list)
		assert.NoError(t, err)
	}))
	apple.EnableHTTP2 = true // as Apple's server does
	apple.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateClosed {
			closed <- struct{}{}
		}
	}
	apple.StartTLS()
	t.Cleanup(apple.Close)

	body, err := privaterelayranges.NewHTTPSource(apple.URL, apple.Client()).Fetch(t.Context())
	require.NoError(t, err)
	got, err := io.ReadAll(body)
	require.NoError(t, err)
	require.NoError(t, body.Close())

	assert.Equal(t, list, string(got))
	testhelper.Receive(t, closed, "the connection stayed open after the list was read")
}
