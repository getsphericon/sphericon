package inbound

import (
	"bytes"
	"context"
	"crypto/x509"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sync"
	"time"

	"github.com/maypok86/otter/v2"

	"github.com/getsphericon/sphericon/internal/infra/webhook"
)

// The SNS helper: the signature of an Amazon SNS message (both signature versions), the host the
// signing certificate is fetched from, and the one topic the Integration names. A valid signature
// proves AWS sent the message, not whose topic it came from, so the topic is what binds a hook to
// its Integration: anyone holding the hook URL could otherwise post a bounce through a topic of
// their own.

// snsHost is the only host a signing certificate or a SubscribeURL may live on.
var snsHost = regexp.MustCompile(`^sns\.[a-zA-Z0-9-]{3,}\.amazonaws\.com(\.cn)?$`)

// Certificates returns the signing certificate of an SNS message at an already host-checked URL.
type Certificates interface {
	Certificate(ctx context.Context, certURL string) (*x509.Certificate, error)
}

// SNSCertificates fetches a signing certificate with an HTTPS request through the SSRF-guarded
// client, once per certificate (certCache): the Certificates of an Instance.
type SNSCertificates struct{}

// NewSNSCertificates builds the Certificates the wiring hands the adapters.
func NewSNSCertificates() *SNSCertificates { return &SNSCertificates{} }

// Certificate is the certificate at certURL, fetched once for every waiter of its URL.
func (*SNSCertificates) Certificate(ctx context.Context, certURL string) (*x509.Certificate, error) {
	return fetchSNSCertificate(ctx, certURL)
}

// testSNSCertPEM is a certificate made for tests only: its private key was discarded after it
// signed the sample notifications of the tests. They run against it (see TestCertificates), so they
// verify offline.
//
//go:embed snstest.pem
var testSNSCertPEM []byte

//go:embed snstest-bounces.pem
var testSNSBounceCertPEM []byte

//go:embed snstest-run.pem
var testSNSRunCertPEM []byte

// TestCertificates serves the offline certificates for the signed fixture notifications.
type TestCertificates struct{}

// NewTestCertificates builds the Certificates of the test suite.
func NewTestCertificates() *TestCertificates { return &TestCertificates{} }

// Certificate selects the fixture certificate used to sign the notification.
func (*TestCertificates) Certificate(_ context.Context, certURL string) (*x509.Certificate, error) {
	switch certURL {
	case "https://sns.eu-west-1.amazonaws.com/SimpleNotificationService-sphericon-bounces.pem":
		return parseCertificate(testSNSBounceCertPEM)
	case "https://sns.eu-west-1.amazonaws.com/SimpleNotificationService-sphericon-run.pem":
		return parseCertificate(testSNSRunCertPEM)
	default:
		return parseCertificate(testSNSCertPEM)
	}
}

func parseCertificate(data []byte) (*x509.Certificate, error) {
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, errors.New("the certificate is not PEM")
	}
	return x509.ParseCertificate(block.Bytes)
}

// certCache keeps the certificates fetched so far, so a flood of notifications costs one fetch per
// certificate, not one each: concurrent misses of a URL share a single download. It is bounded: the
// URL is checked against the SNS host pattern, but a caller still picks which of its many hosts to
// name. A cache with an expiry runs a clean-up goroutine from its creation, so it is made on the
// first fetch: a process that never fetches (a test binary checked by goleak) starts none.
var certCache = sync.OnceValue(func() *otter.Cache[string, *x509.Certificate] {
	c, err := otter.New(&otter.Options[string, *x509.Certificate]{
		MaximumSize:      16,
		ExpiryCalculator: otter.ExpiryWriting[string, *x509.Certificate](6 * time.Hour),
	})
	if err != nil {
		panic(err)
	}
	return c
})

// fetchSNSCertificate downloads a certificate once for every waiter of its URL, so the download
// must not end with the request that happened to start it: the client timeout bounds it instead.
func fetchSNSCertificate(ctx context.Context, certURL string) (*x509.Certificate, error) {
	return certCache().Get(ctx, certURL, otter.LoaderFunc[string, *x509.Certificate](
		func(ctx context.Context, certURL string) (*x509.Certificate, error) {
			return downloadSNSCertificate(context.WithoutCancel(ctx), certURL)
		}))
}

func downloadSNSCertificate(ctx context.Context, certURL string) (*x509.Certificate, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, certURL, http.NoBody)
	if err != nil {
		return nil, err
	}
	resp, err := webhook.NewClient(10 * time.Second).Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("signing certificate: status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		return nil, err
	}
	return parseCertificate(data)
}

// CheckAWSURL accepts an https URL on an SNS host.
func CheckAWSURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	if u.Scheme != "https" || !snsHost.MatchString(u.Host) {
		return fmt.Errorf("%q is not an https URL on an SNS host", raw)
	}
	return nil
}

// SNSMessage is the JSON body SNS posts to an HTTP endpoint.
type SNSMessage struct {
	Message          string `json:"Message"`
	MessageID        string `json:"MessageId"`
	Signature        string `json:"Signature"`
	SignatureVersion string `json:"SignatureVersion"`
	SigningCertURL   string `json:"SigningCertURL"`
	SubscribeURL     string `json:"SubscribeURL"`
	Subject          string `json:"Subject"`
	Timestamp        string `json:"Timestamp"`
	Token            string `json:"Token"`
	TopicArn         string `json:"TopicArn"`
	Type             string `json:"Type"`
}

// ParseSNS reads an SNS message from a body: ErrMalformed when the body is no JSON object of one.
func ParseSNS(body []byte) (SNSMessage, error) {
	if len(body) > MaxBodyBytes {
		return SNSMessage{}, fmt.Errorf("%w: body is over %d bytes", ErrMalformed, MaxBodyBytes)
	}
	var m SNSMessage
	if err := json.Unmarshal(body, &m); err != nil {
		return SNSMessage{}, fmt.Errorf("%w: body is not an SNS message: %w", ErrMalformed, err)
	}
	return m, nil
}

// stringToSign is what AWS signs: the fields its message type carries, each as its name and its
// value on lines of their own, in alphabetical order (a Notification's Subject only when it has
// one). https://docs.aws.amazon.com/sns/latest/dg/sns-verify-signature-of-message.html
func (m *SNSMessage) stringToSign() ([]byte, error) {
	var fields []struct{ name, value string }
	add := func(name, value string) { fields = append(fields, struct{ name, value string }{name, value}) }
	switch m.Type {
	case "Notification":
		add("Message", m.Message)
		add("MessageId", m.MessageID)
		if m.Subject != "" {
			add("Subject", m.Subject)
		}
		add("Timestamp", m.Timestamp)
		add("TopicArn", m.TopicArn)
		add("Type", m.Type)
	case "SubscriptionConfirmation", "UnsubscribeConfirmation":
		add("Message", m.Message)
		add("MessageId", m.MessageID)
		add("SubscribeURL", m.SubscribeURL)
		add("Timestamp", m.Timestamp)
		add("Token", m.Token)
		add("TopicArn", m.TopicArn)
		add("Type", m.Type)
	default:
		return nil, fmt.Errorf("message type %q is unknown", m.Type)
	}
	var b bytes.Buffer
	for _, f := range fields {
		b.WriteString(f.name + "\n" + f.value + "\n")
	}
	return b.Bytes(), nil
}

// algorithm is the signature algorithm of the message's signature version: 1 is SHA-1, 2 is
// SHA-256, both over RSA.
func (m *SNSMessage) algorithm() x509.SignatureAlgorithm {
	if m.SignatureVersion == "2" {
		return x509.SHA256WithRSA
	}
	return x509.SHA1WithRSA
}

// SNSVerifier checks SNS messages against the certificates AWS signs them with.
type SNSVerifier struct{ certs Certificates }

// NewSNSVerifier is a verifier that fetches signing certificates through certs.
func NewSNSVerifier(certs Certificates) *SNSVerifier { return &SNSVerifier{certs: certs} }

// Verify checks that m is a message AWS signed for the one topic: nothing of m is read before it
// passes. The topic is checked first (it costs nothing, and a message for another topic never makes
// us fetch a certificate). A failure is ErrUnauthentic, except a certificate we cannot get, which
// says nothing about the request and is ErrUnavailable.
func (v *SNSVerifier) Verify(ctx context.Context, m *SNSMessage, topic string) error {
	if err := verifySNS(ctx, v.certs, m, topic); err != nil {
		if errors.Is(err, ErrUnavailable) {
			return err
		}
		return fmt.Errorf("%w: %w", ErrUnauthentic, err)
	}
	return nil
}

func verifySNS(ctx context.Context, certs Certificates, m *SNSMessage, topic string) error {
	if m.SignatureVersion != "1" && m.SignatureVersion != "2" {
		return fmt.Errorf("signature version %q is unknown", m.SignatureVersion)
	}
	signature, err := base64.StdEncoding.DecodeString(m.Signature)
	if err != nil {
		return fmt.Errorf("signature is not base64: %w", err)
	}
	if topic == "" {
		return errors.New("the Integration names no SNS topic")
	}
	if m.TopicArn != topic {
		return errors.New("the message is from another SNS topic")
	}
	if err := CheckAWSURL(m.SigningCertURL); err != nil {
		return fmt.Errorf("signing certificate: %w", err)
	}
	cert, err := certs.Certificate(ctx, m.SigningCertURL)
	if err != nil {
		return fmt.Errorf("%w: signing certificate: %w", ErrUnavailable, err)
	}
	signed, err := m.stringToSign()
	if err != nil {
		return err
	}
	if err := cert.CheckSignature(m.algorithm(), signed, signature); err != nil {
		return fmt.Errorf("signature does not match: %w", err)
	}
	if m.Type == "SubscriptionConfirmation" {
		if err := CheckAWSURL(m.SubscribeURL); err != nil {
			return fmt.Errorf("SubscribeURL: %w", err)
		}
	}
	return nil
}

// ConfirmationOf is the action a verified SubscriptionConfirmation asks of the caller: nil for any
// other message.
func (m *SNSMessage) ConfirmationOf() *Action {
	if m.Type != "SubscriptionConfirmation" {
		return nil
	}
	return &Action{Kind: ActionConfirm, URL: m.SubscribeURL}
}
