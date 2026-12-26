package testhelper

import (
	"context"
	"errors"
	"net"
)

// RefuseOutboundNames makes every lookup of a name the hosts file does not hold fail, so a test
// reaches no host outside the machine. A package whose tests start a whole app.App calls it from
// TestMain: the jobs a start queues call Apple and the fixtures' Providers, and the HTTP/2
// connection such a call leaves idle outlives the test and fails a goroutine leak check. The
// resolver is the one place every client passes, a Provider's own transport included.
func RefuseOutboundNames() {
	net.DefaultResolver.PreferGo = true
	net.DefaultResolver.Dial = func(context.Context, string, string) (net.Conn, error) {
		return nil, errors.New("testhelper: a test reaches no host outside the machine")
	}
}
