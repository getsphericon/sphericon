package providerexecutor

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/backoff"
	_ "google.golang.org/grpc/health" // the client side of healthCheckConfig
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/stats"
)

// remoteServiceConfig spreads calls over the addresses the target resolves to and leaves out a
// copy whose standard health check does not say SERVING (ADR 0351). An executor without the
// health service counts as serving.
const remoteServiceConfig = `{"loadBalancingConfig":[{"round_robin":{}}],"healthCheckConfig":{"serviceName":""}}`

// remoteReceiveLimit is the largest answer of a remote executor that is read: a Messaging account's
// WhatsApp templates come in one answer, far past gRPC's default of 4 MiB.
const remoteReceiveLimit = 32 << 20

// NewConn is the client connection to a remote executor at target.
//
// The caller owns send disposition. The service config of the name is ignored and retries are
// disabled, so that no configured policy replays a send that may have been accepted. gRPC still
// retries transparently a call it knows the server did not process.
func NewConn(target string, opts ...grpc.DialOption) (*grpc.ClientConn, error) {
	// gRPC waits up to two minutes between attempts to reach an address by default, which would
	// leave a restarted copy out for that long, and the other copy may be restarted meanwhile.
	reconnect := backoff.DefaultConfig
	reconnect.MaxDelay = 5 * time.Second
	// A copy whose machine vanished closes nothing. The pings find that out in 15 seconds, and the
	// calls go to the other copies; TCP alone takes about 15 minutes. 10 seconds is the shortest
	// interval gRPC allows, and the executor has to allow it too, as cmd/integrationsd does.
	pings := keepalive.ClientParameters{Time: 10 * time.Second, Timeout: 5 * time.Second}
	return grpc.NewClient(target, append(opts, grpc.WithKeepaliveParams(pings),
		grpc.WithDisableServiceConfig(), grpc.WithDisableRetry(), grpc.WithDefaultServiceConfig(remoteServiceConfig),
		grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(remoteReceiveLimit)),
		grpc.WithConnectParams(grpc.ConnectParams{Backoff: reconnect, MinConnectTimeout: 20 * time.Second}),
		grpc.WithChainUnaryInterceptor(noteCall), grpc.WithChainStreamInterceptor(noteStream), grpc.WithStatsHandler(headerWatch{}))...)
}

// errNeverSent marks a call of a remote executor of which nothing was written to any connection, so
// that no copy of the executor can have run it.
var errNeverSent = errors.New("provider executor was never reached")

// handover is what became of one operation's call of a remote executor.
type handover struct {
	// called is set once the connection was asked to make the call, headers once the headers of
	// any attempt of it were written.
	called, headers atomic.Bool
}

type handoverKey struct{}

// neverSent is whether the call failed with nothing of it sent. An operation that made no call of a
// connection of NewConn, the embedded executor's among them, is never known to be unsent.
func (h *handover) neverSent() bool { return h.called.Load() && !h.headers.Load() }

//nolint:revive // the signature is grpc.UnaryClientInterceptor's
func noteCall(ctx context.Context, method string, req, reply any, conn *grpc.ClientConn, invoke grpc.UnaryInvoker, opts ...grpc.CallOption) error {
	markCalled(ctx)
	return invoke(ctx, method, req, reply, conn, opts...)
}

// noteStream is noteCall for a call that streams.
func noteStream(ctx context.Context, desc *grpc.StreamDesc, conn *grpc.ClientConn, method string, open grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
	markCalled(ctx)
	return open(ctx, desc, conn, method, opts...)
}

func markCalled(ctx context.Context) {
	if h, ok := ctx.Value(handoverKey{}).(*handover); ok {
		h.called.Store(true)
	}
}

// headerWatch tells whether anything of a call reached a connection, which a status code does not:
// UNAVAILABLE and DEADLINE_EXCEEDED answer both a call no copy was there to take and one whose copy
// was lost after it took it.
//
// What this rests on, in the grpc-go of go.mod: headers are the first thing sent on a stream
// (stats.OutHeader), and the transport reports OutHeader as soon as it has queued them for a
// connection, before anything else of the call. A stream it could not create put nothing on the wire
// (transport.NewStreamError), and reports none. So a call that ends with no OutHeader was not seen
// by any server. One with an OutHeader may or may not have been, and stays unknown.
type headerWatch struct{}

func (headerWatch) TagRPC(ctx context.Context, _ *stats.RPCTagInfo) context.Context   { return ctx }
func (headerWatch) TagConn(ctx context.Context, _ *stats.ConnTagInfo) context.Context { return ctx }
func (headerWatch) HandleConn(context.Context, stats.ConnStats)                       {}

func (headerWatch) HandleRPC(ctx context.Context, s stats.RPCStats) {
	if _, sent := s.(*stats.OutHeader); !sent {
		return
	}
	if h, ok := ctx.Value(handoverKey{}).(*handover); ok {
		h.headers.Store(true)
	}
}
