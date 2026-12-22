package providerexecutor

import (
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/backoff"
	_ "google.golang.org/grpc/health" // the client side of healthCheckConfig
)

// remoteServiceConfig spreads calls over the addresses the target resolves to and leaves out a
// copy whose standard health check does not say SERVING (ADR 0351). An executor without the
// health service counts as serving.
const remoteServiceConfig = `{"loadBalancingConfig":[{"round_robin":{}}],"healthCheckConfig":{"serviceName":""}}`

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
	return grpc.NewClient(target, append(opts,
		grpc.WithDisableServiceConfig(), grpc.WithDisableRetry(), grpc.WithDefaultServiceConfig(remoteServiceConfig),
		grpc.WithConnectParams(grpc.ConnectParams{Backoff: reconnect, MinConnectTimeout: 20 * time.Second}))...)
}
