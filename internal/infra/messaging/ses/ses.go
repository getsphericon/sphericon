// Package ses implements the Amazon SES email provider. It builds and signs the
// message with the shared messaging.BuildSignedMessage (the same bytes the smtp
// provider sends) and hands them to the SES v2 SendEmail (Content.Raw), so the
// custom headers (List-Unsubscribe, DKIM-Signature) survive intact — the structured
// Simple content would strip them.
//
// The client is built directly on aws-sdk-go-v2's sesv2 client with an optional
// BaseEndpoint override so the same provider can target AWS SES or an
// SES-compatible service such as a self-hosted gateway.
package ses

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"time"

	"github.com/aws/smithy-go"
	"github.com/aws/smithy-go/metrics/smithyotelmetrics"
	smithyhttp "github.com/aws/smithy-go/transport/http"
	"github.com/samber/lo"
	"go.opentelemetry.io/contrib/instrumentation/github.com/aws/aws-sdk-go-v2/otelaws"
	"go.opentelemetry.io/otel"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/retry"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Config is the cleartext credential shape stored (encrypted) for an SES
// integration. SecretAccessKey is the only secret; it is never echoed back.
type Config struct {
	Region          string               `json:"region"`
	AccessKeyID     string               `json:"accessKeyId"`
	SecretAccessKey string               `json:"secretAccessKey,omitempty"`
	From            emailaddress.Address `json:"from"`
	FromName        string               `json:"fromName,omitempty"`
	// ReplyTo is the default Reply-To of a message that names none; empty sets no header.
	ReplyTo string `json:"replyTo,omitempty"`
	// Endpoint targets an SES-compatible API (e.g. a self-hosted gateway) instead
	// of AWS. Empty ⇒ AWS default endpoint for Region. Not a secret.
	Endpoint string `json:"endpoint,omitempty"`
	// ConfigurationSet is the SES configuration set every send through the Integration names
	// (ConfigurationSetName), how a customer routes it to a dedicated IP pool; empty names none,
	// and the account's default pool sends.
	ConfigurationSet string `json:"configurationSet,omitempty"`
	// ConfigurationSetMissing records that SES said, when the Integration was last saved, that it
	// has no configuration set of that name (ConfigurationSetMissing); sends name it anyway.
	ConfigurationSetMissing bool `json:"configurationSetMissing,omitempty"`
}

// requestTimeout bounds one SES API call made through the SSRF-hardened client.
const requestTimeout = 30 * time.Second

// Descriptor registers the SES provider with the messaging catalog. Its requests go through
// an SSRF-hardened client (the webhook one): the Endpoint is customer-supplied, so a
// private, loopback or metadata address is refused when dialled, on the resolved IP.
func Descriptor() messaging.ProviderDescriptor {
	return NewDescriptor(webhook.NewClient(requestTimeout))
}

// NewDescriptor is Descriptor with the HTTP client the SES API is reached through, so a
// test can point the provider at a local fake. Production uses Descriptor.
func NewDescriptor(client aws.HTTPClient) messaging.ProviderDescriptor {
	return messaging.ProviderDescriptor{
		Provider: providers.SES,
		Validate: validate,
		Build: func(raw []byte, _ messaging.Deps) (any, error) {
			return build(raw, client)
		},
	}
}

func validate(raw []byte) error {
	cfg, err := parse(raw)
	if err != nil {
		return err
	}
	switch {
	case cfg.Region == "":
		return errors.New("ses: region is required")
	case cfg.AccessKeyID == "":
		return errors.New("ses: accessKeyId is required")
	case cfg.From == "":
		return errors.New("ses: from is required")
	}
	return validEndpoint(cfg.Endpoint)
}

// validEndpoint accepts no endpoint (AWS) or an absolute https URL with a host. Which
// addresses it may reach is decided when the request dials, not here.
func validEndpoint(endpoint string) error {
	if endpoint == "" {
		return nil
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" {
		return errors.New("ses: endpoint must be an https URL")
	}
	return nil
}

func build(raw []byte, client aws.HTTPClient) (any, error) {
	cfg, err := parse(raw)
	if err != nil {
		return nil, err
	}
	return &sender{cfg: cfg, http: client}, nil
}

func parse(raw []byte) (Config, error) {
	var cfg Config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return Config{}, fmt.Errorf("ses: invalid config: %w", err)
	}
	return cfg, nil
}

type sender struct {
	cfg  Config
	http aws.HTTPClient
}

// DefaultFrom reports the integration's configured From (see messaging.DefaultFromer).
func (s *sender) DefaultFrom() (address emailaddress.Address, name string) {
	return s.cfg.From, s.cfg.FromName
}

var _ messaging.DefaultFromer = (*sender)(nil)

func (s *sender) Send(ctx context.Context, msg messaging.EmailMessage) (messaging.Receipt, error) {
	msg.From = cmp.Or(msg.From, s.cfg.From)
	msg.FromName = cmp.Or(msg.FromName, s.cfg.FromName)
	msg.ReplyTo = cmp.Or(msg.ReplyTo, s.cfg.ReplyTo)

	wire, err := messaging.BuildSignedMessage(msg)
	if err != nil {
		return messaging.Receipt{}, err
	}

	client := s.client()
	input := &sesv2.SendEmailInput{
		// FromEmailAddress is the envelope sender; the MIME From header carries the
		// display name. It must match a verified SES identity.
		FromEmailAddress: aws.String(msg.From.String()),
		Destination:      &types.Destination{ToAddresses: []string{msg.To}},
		Content:          &types.EmailContent{Raw: &types.RawMessage{Data: wire.Bytes}},
		// A nil name sends through the account's default pool.
		ConfigurationSetName: lo.EmptyableToPtr(s.cfg.ConfigurationSet),
	}
	if msg.Origin != nil && msg.Origin.Surface == messaging.SurfaceTest {
		input.EmailTags = []types.MessageTag{{Name: new("sphericon-origin"), Value: new("test")}}
	}
	out, err := client.SendEmail(ctx, input)
	if err != nil {
		// Only the daily quota needs wording: SES uses the same code for it and
		// the per-second rate. Other capacity replies are identified by code.
		quota := messaging.ClassifyReply(err.Error())
		if errors.Is(quota, messaging.ErrQuotaExceeded) {
			return messaging.Receipt{}, fmt.Errorf("ses: send: %w: %w", quota, err)
		}
		throttled := throttles.IsErrorThrottle(err)
		if throttled == aws.TrueTernary {
			return messaging.Receipt{}, fmt.Errorf("ses: send: %w: %w", messaging.ErrBusy, err)
		}
		if refusal := refusalOf(err); refusal != nil {
			return messaging.Receipt{}, fmt.Errorf("ses: send: %w: %w", refusal, err)
		}
		if invalidCredentials(err) {
			return messaging.Receipt{}, fmt.Errorf("ses: send: %w: %w", messaging.ErrSenderConfiguration, err)
		}
		if transportFailed(err) {
			return messaging.Receipt{}, fmt.Errorf("ses: send: %w", messaging.Ambiguous(err))
		}
		return messaging.Receipt{}, fmt.Errorf("ses: send: %w", err)
	}
	return messaging.Receipt{MessageID: aws.ToString(out.MessageId)}, nil
}

// refusals are the error codes SES answers with when no retry changes the answer, by whom they
// concern (ADR 0079). The account's (messaging.ErrRefused): the credentials may not send as the
// identity (IAM's AccessDenied), the Mail-from domain is not verified, the identity does not exist.
// The message's own (messaging.ErrMessageRefused): MessageRejected, "the message can't be sent
// because it contains invalid content", which the sandbox also answers for a recipient it does not
// allow. An account that is paused or suspended is not among them: a person lifts that, often within
// the time a job queue keeps retrying.
var refusals = map[string]error{
	"AccessDeniedException":              messaging.ErrRefused,
	"MailFromDomainNotVerifiedException": messaging.ErrRefused,
	"NotFoundException":                  messaging.ErrRefused,
	"MessageRejected":                    messaging.ErrMessageRefused,
}

// refusalOf is the refusal err's code is among refusals, nil for any other error.
func refusalOf(err error) error {
	api, ok := errors.AsType[smithy.APIError](err)
	if !ok {
		return nil
	}
	return refusals[api.ErrorCode()]
}

// transportFailed is whether err left SES's answer to the request unknown: a transport failure
// (messaging.Ambiguous) with no HTTP answer behind it. Any answer, a server error too, says what SES
// did with the request.
func transportFailed(err error) bool {
	if _, ok := errors.AsType[smithy.APIError](err); ok {
		return false
	}
	if res, ok := errors.AsType[*smithyhttp.ResponseError](err); ok && res.HTTPStatusCode() > 0 {
		return false
	}
	return errors.Is(messaging.Ambiguous(err), messaging.ErrAmbiguous)
}

// noRetryOnTransportFailure refuses a retry of a request SES may have taken: the SDK's own retry of a
// timeout or a broken connection would send the message again, and the error reaches the Outbound
// send, which ends the message Unconfirmed (ADR 0245). Any other error is left to the SDK.
func noRetryOnTransportFailure(err error) aws.Ternary {
	if transportFailed(err) {
		return aws.FalseTernary
	}
	return aws.UnknownTernary
}

// invalidCredentials recognizes the API errors for invalid static credentials without changing
// how the Workspace Integration classifies account standing.
func invalidCredentials(err error) bool {
	api, ok := errors.AsType[smithy.APIError](err)
	if !ok {
		return false
	}
	switch api.ErrorCode() {
	case "UnrecognizedClientException", "InvalidClientTokenId", "InvalidAccessKeyId",
		"InvalidSignatureException", "SignatureDoesNotMatch", "ExpiredTokenException":
		return true
	default:
		return false
	}
}

// SendQuota reads the account's send quota and standing (GetAccount): MaxSendRate messages
// per second and Max24HourSend per rolling 24 hours, EnforcementStatus and production access.
// The API reports whole numbers as floats; a rate below one rounds up to one message per
// second, and a non-positive value (SES reports -1 for an unbounded account) is no ceiling.
//
// The sandbox is AWS's own: an SES-compatible service (an Endpoint of its own) is never in it,
// as an answer that leaves ProductionAccessEnabled out reads as false.
func (s *sender) SendQuota(ctx context.Context) (messaging.Quota, error) {
	client := s.client()
	out, err := client.GetAccount(ctx, &sesv2.GetAccountInput{})
	if err != nil {
		return messaging.Quota{}, fmt.Errorf("ses: get send quota: %w", err)
	}
	quota := messaging.Quota{
		Enforcement: enforcement(aws.ToString(out.EnforcementStatus)),
		Sandbox:     s.cfg.Endpoint == "" && !out.ProductionAccessEnabled,
	}
	if out.SendQuota != nil {
		quota.PerSecond = quotaValue(out.SendQuota.MaxSendRate)
		quota.PerDay = quotaValue(out.SendQuota.Max24HourSend)
	}
	return quota, nil
}

// ConfigurationSetMissing asks SES for the configuration set the Integration names
// (GetConfigurationSet): only SES's NotFoundException is a missing set (see
// messaging.ConfigurationSetChecker). An Integration that names none asks nothing.
func (s *sender) ConfigurationSetMissing(ctx context.Context) (bool, error) {
	if s.cfg.ConfigurationSet == "" {
		return false, nil
	}
	_, err := s.client().GetConfigurationSet(ctx, &sesv2.GetConfigurationSetInput{
		ConfigurationSetName: aws.String(s.cfg.ConfigurationSet),
	})
	if _, ok := errors.AsType[*types.NotFoundException](err); ok {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("ses: get configuration set: %w", err)
	}
	return false, nil
}

// MailFromPermission is the permission an SES Integration's credentials need for MailFrom to read a
// Sending domain's identity.
const MailFromPermission = "ses:GetEmailIdentity"

// MailFrom reads the custom MAIL FROM of the domain's identity at SES (GetEmailIdentity, permission
// ses:GetEmailIdentity; see messaging.MailFromReader). An identity without one is the zero
// MailFrom; an identity SES does not have, a denied read and a status or behaviour this build does
// not know are errors, no answer.
func (s *sender) MailFrom(ctx context.Context, domain string) (messaging.MailFrom, error) {
	out, err := s.client().GetEmailIdentity(ctx, &sesv2.GetEmailIdentityInput{EmailIdentity: aws.String(domain)})
	if err != nil {
		return messaging.MailFrom{}, fmt.Errorf("ses: get email identity: %w", err)
	}
	attrs := out.MailFromAttributes
	if attrs == nil || aws.ToString(attrs.MailFromDomain) == "" {
		return messaging.MailFrom{Region: s.cfg.Region}, nil
	}
	status, ok := mailFromStatuses[attrs.MailFromDomainStatus]
	if !ok {
		return messaging.MailFrom{}, fmt.Errorf("ses: get email identity: unknown MAIL FROM status %q", attrs.MailFromDomainStatus)
	}
	behavior, ok := mxFailureBehaviors[attrs.BehaviorOnMxFailure]
	if !ok {
		return messaging.MailFrom{}, fmt.Errorf("ses: get email identity: unknown MX failure behaviour %q", attrs.BehaviorOnMxFailure)
	}
	return messaging.MailFrom{Region: s.cfg.Region, Domain: aws.ToString(attrs.MailFromDomain), Status: status, OnMXFailure: behavior}, nil
}

// mailFromStatuses maps SES's MailFromDomainStatus.
var mailFromStatuses = map[types.MailFromDomainStatus]providers.MailFromStatus{
	types.MailFromDomainStatusPending:          providers.MailFromPending,
	types.MailFromDomainStatusSuccess:          providers.MailFromSuccess,
	types.MailFromDomainStatusFailed:           providers.MailFromFailed,
	types.MailFromDomainStatusTemporaryFailure: providers.MailFromTemporaryFailure,
}

// mxFailureBehaviors maps SES's BehaviorOnMxFailure.
var mxFailureBehaviors = map[types.BehaviorOnMxFailure]providers.MXFailureBehavior{
	types.BehaviorOnMxFailureUseDefaultValue: providers.MXFailureFallBack,
	types.BehaviorOnMxFailureRejectMessage:   providers.MXFailureReject,
}

// enforcement maps SES's EnforcementStatus; HEALTHY, a missing status and one SES may add
// later are no enforcement, so an unknown answer never stops sending.
func enforcement(status string) providers.Enforcement {
	switch status {
	case "PROBATION":
		return providers.EnforcementProbation
	case "SHUTDOWN":
		return providers.EnforcementShutdown
	default:
		return providers.EnforcementNone
	}
}

func quotaValue(v float64) *int {
	if v <= 0 {
		return nil
	}
	n := max(1, int(v))
	return &n
}

// throttles is every error the SDK counts as throttling, its error codes and an unmodeled 429
// alike: the one definition both of what is never retried and of what is Busy.
var throttles = retry.IsErrorThrottles(retry.DefaultThrottles)

// noRetryOnThrottle refuses a retry of any throttle, ahead of the SDK's own retryables, which
// retry some of them each in its own way, and leaves every other error to them.
func noRetryOnThrottle(err error) aws.Ternary {
	throttled := throttles.IsErrorThrottle(err)
	if throttled == aws.TrueTernary {
		return aws.FalseTernary
	}
	return aws.UnknownTernary
}

func (s *sender) client() *sesv2.Client {
	retryer := retry.NewStandard(func(o *retry.StandardOptions) {
		// Transient transport and server failures stay with the SDK; capacity
		// errors reach our Deferral path immediately (ADR 0023).
		o.Retryables = slices.Insert(o.Retryables, 0,
			retry.IsErrorRetryable(retry.IsErrorRetryableFunc(noRetryOnThrottle)),
			retry.IsErrorRetryable(retry.IsErrorRetryableFunc(noRetryOnTransportFailure)))
	})
	opts := sesv2.Options{
		Region:        s.cfg.Region,
		Credentials:   credentials.NewStaticCredentialsProvider(s.cfg.AccessKeyID, s.cfg.SecretAccessKey, ""),
		HTTPClient:    s.http,
		Retryer:       retryer,
		MeterProvider: smithyotelmetrics.Adapt(otel.GetMeterProvider()),
	}
	if s.cfg.Endpoint != "" {
		opts.BaseEndpoint = aws.String(s.cfg.Endpoint)
	}
	otelaws.AppendMiddlewares(&opts.APIOptions)
	return sesv2.New(opts)
}
