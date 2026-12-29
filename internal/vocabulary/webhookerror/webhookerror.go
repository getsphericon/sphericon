// Package webhookerror names why an outbound HTTP delivery failed (ADR 0039): the closed list of
// kinds an owner, the API and an agent read; prose never carries it. It is a leaf, so an ent schema
// can type a column with it without making ent recompile whenever the webhook client changes.
package webhookerror

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Kind is why a delivery failed.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new kind is added by adding
// its constant, then following the lint errors, which name order below among the tables and
// switches that do not list it.
type Kind string

const (
	// Timeout: the receiver did not answer within the delivery timeout.
	Timeout Kind = "timeout"
	// BlockedAddress: the URL names an address the Instance does not permit (private, loopback,
	// link-local, or a scheme or port the client refuses).
	BlockedAddress Kind = "blocked_address"
	// HTTPStatus: the receiver answered with a non-2xx status.
	HTTPStatus Kind = "http_status"
	// DNS: the host name of the URL did not resolve.
	DNS Kind = "dns"
	// ConnectionRefused: nothing accepts connections on the port.
	ConnectionRefused Kind = "connection_refused"
	// ConnectionReset: the connection was reset or closed before an answer.
	ConnectionReset Kind = "connection_reset"
	// TLS: the TLS handshake failed, or the receiver's certificate was not accepted.
	TLS Kind = "tls"
	// Protocol: the receiver answered with something that is not the HTTP the client speaks.
	Protocol Kind = "protocol"
	// Network: any transport failure that is none of the other kinds.
	Network Kind = "network"
	// Expired: no request was made. The delivery had waited for the whole retry horizon, and was given up
	// (ADR 0418).
	Expired Kind = "expired"
)

// order is every kind, in the order of the closed list.
var order = closedset.Order[Kind]{
	Timeout: 0, BlockedAddress: 1, HTTPStatus: 2, DNS: 3, ConnectionRefused: 4, ConnectionReset: 5, TLS: 6, Protocol: 7, Network: 8, Expired: 9,
}

// Values is every kind, as an ent enum column takes them.
func (Kind) Values() []string { return order.Values() }
