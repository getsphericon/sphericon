package app

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"

	providerexec "github.com/getsphericon/integrations"
	"github.com/getsphericon/integrations/providers/rudderstack"
	"github.com/getsphericon/integrations/providers/segment"
	"github.com/getsphericon/integrations/providers/ses"
	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/getsphericon/integrations/providers/smtp"
	"github.com/getsphericon/integrations/providers/twilio"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/getsphericon/integrations/providers/workflows"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/otel/propagation"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/infra/httptelemetry"
	"github.com/getsphericon/sphericon/internal/infra/messaging/inbox"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

type remoteOperations interface {
	providerexec.Executor
	providerexec.CallbackExecutor
	providerexec.TelegramExecutor
	providerexec.EmailExecutor
	providerexec.EventSourceNormalizer
	providerexec.OptionLister
	providerexec.ConnectionChecker
	providerexec.OAuthExecutor
	providerexec.CustomerReader
	providerexec.SettingsMigrator
	providerexec.OrderReader
	providerexec.OrderSubscriber
	providerexec.SMSCallbackConfigurer
	providerexec.HookConfigurer
}

// remoteProviderExecutor keeps every operation on the same authenticated connection.
type remoteProviderExecutor struct {
	remoteOperations

	conn *grpc.ClientConn
}

func (r remoteProviderExecutor) Close() error {
	return r.conn.Close()
}

type providerExecutionConfig struct {
	Services     map[string]config.VonageExecutor `json:"services"`
	Routes       map[string]string                `json:"routes"`
	Allowed      []string                         `json:"allowed"`
	Experimental []string                         `json:"experimental"`
}

func newProviderExecutor(cfg *config.Config, check providerexecutor.CompatibilityCheck, embeddedProviders EmbeddedProviders) (providerexec.Executor, error) {
	embedded := providerexec.NewRegistry()
	if err := embedded.Register(twilio.New(httptelemetry.New(), cfg.TwilioAPIURL)); err != nil {
		return nil, err
	}
	if err := embedded.Register(vonage.New(nil, "")); err != nil {
		return nil, err
	}
	if err := embedded.Register(telegram.Embedded(cfg.TelegramBotAPIURL, nil)); err != nil {
		return nil, err
	}
	if err := embedded.Register(shopify.New(nil)); err != nil {
		return nil, err
	}
	if err := embedded.Register(ses.New(nil)); err != nil {
		return nil, err
	}
	for _, provider := range []*smtp.Adapter{
		smtp.New(smtp.Connection{}, cfg.SMTPAllowPrivateHosts),
		smtp.NewMailgun(smtp.Connection{}, cfg.SMTPAllowPrivateHosts),
		smtp.NewPostmark(smtp.Connection{}, cfg.SMTPAllowPrivateHosts),
	} {
		if err := embedded.Register(provider); err != nil {
			return nil, err
		}
	}
	if err := embedded.Register(inbox.Adapter()); err != nil {
		return nil, err
	}
	if err := embedded.Register(segment.New()); err != nil {
		return nil, err
	}
	if err := embedded.Register(rudderstack.New()); err != nil {
		return nil, err
	}
	for _, provider := range workflows.Providers() {
		if err := embedded.Register(provider); err != nil {
			return nil, err
		}
	}
	var policy providerExecutionConfig
	if cfg.ProviderExecution != "" {
		decoder := json.NewDecoder(strings.NewReader(cfg.ProviderExecution))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&policy); err != nil || decoder.Decode(new(any)) != io.EOF {
			return nil, errors.New("SPHERICON_PROVIDER_EXECUTION must be a valid Provider execution object")
		}
		if len(policy.Services) != 0 && cfg.ProviderCatalogCache == "" {
			return nil, errors.New("remote Provider services require SPHERICON_PROVIDER_CATALOG_CACHE")
		}
	}
	if cfg.VonageExecutor != (config.VonageExecutor{}) {
		if cfg.ProviderExecution != "" {
			return nil, errors.New("configure Vonage in SPHERICON_PROVIDER_EXECUTION or through SPHERICON_VONAGE_EXECUTOR_ADDRESS")
		}
		policy.Services = map[string]config.VonageExecutor{"vonage": cfg.VonageExecutor}
		policy.Routes = map[string]string{"vonage": "vonage"}
	}

	remote := make(map[string]providerexec.Executor, len(policy.Services))
	for name, service := range policy.Services {
		if !providerexecutor.ValidName(name) {
			return nil, errors.Join(errors.New("invalid remote Provider executor name"), closeExecutors(remote))
		}
		executor, err := newRemoteProviderExecutor(service)
		if err != nil {
			return nil, errors.Join(fmt.Errorf("configure Provider executor %q: %w", name, err), closeExecutors(remote))
		}
		remote[name] = executor
	}
	router, err := providerexecutor.New(embeddedProviders(embedded), remote, providerexecutor.Policy{
		Routes: policy.Routes, Allowed: policy.Allowed, Experimental: policy.Experimental, CachePath: cfg.ProviderCatalogCache, CheckCompatibility: check,
	})
	if err != nil {
		return nil, errors.Join(err, closeExecutors(remote))
	}
	return router, nil
}

func closeExecutors(executors map[string]providerexec.Executor) error {
	var errs []error
	for _, executor := range executors {
		if closer, ok := executor.(io.Closer); ok {
			errs = append(errs, closer.Close())
		}
	}
	return errors.Join(errs...)
}

func newRemoteProviderExecutor(cfg config.VonageExecutor) (remoteProviderExecutor, error) {
	host, port, err := net.SplitHostPort(cfg.Address)
	portNumber, portErr := strconv.ParseUint(port, 10, 16)
	if err != nil || host == "" || portErr != nil || portNumber == 0 {
		return remoteProviderExecutor{}, errors.New("address must be a host and port")
	}
	if cfg.CAFile == "" || cfg.CertFile == "" || cfg.KeyFile == "" {
		return remoteProviderExecutor{}, errors.New("the executor requires a CA file, client certificate and private key")
	}
	ca, err := os.ReadFile(cfg.CAFile)
	if err != nil {
		return remoteProviderExecutor{}, fmt.Errorf("read executor CA file: %w", err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(ca) {
		return remoteProviderExecutor{}, errors.New("executor CA file contains no PEM certificates")
	}
	cert, err := tls.LoadX509KeyPair(cfg.CertFile, cfg.KeyFile)
	if err != nil {
		return remoteProviderExecutor{}, fmt.Errorf("load executor client certificate and private key: %w", err)
	}
	transport := credentials.NewTLS(&tls.Config{
		ServerName:   host,
		RootCAs:      roots,
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	})
	// The caller owns send disposition. Ignore DNS service config and disable
	// configured RPC retries so it cannot replay an ambiguously completed send.
	conn, err := grpc.NewClient("dns:///"+cfg.Address,
		grpc.WithTransportCredentials(transport), grpc.WithDisableServiceConfig(), grpc.WithDisableRetry(),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler(otelgrpc.WithPropagators(propagation.TraceContext{}))))
	if err != nil {
		return remoteProviderExecutor{}, fmt.Errorf("configure gRPC client: %w", err)
	}
	executor, ok := providerexec.NewRemote(conn).(remoteOperations)
	if !ok {
		return remoteProviderExecutor{}, errors.Join(errors.New("incomplete provider RPC client"), conn.Close())
	}
	return remoteProviderExecutor{remoteOperations: executor, conn: conn}, nil
}
