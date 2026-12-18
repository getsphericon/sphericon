package inbound

import (
	"context"
	"crypto/x509"
	_ "embed"
	"encoding/pem"
	"errors"

	shared "github.com/getsphericon/integrations/providers/ses"
)

// Certificates supplies an SNS signing certificate in controlled hook tests.
type Certificates = shared.Certificates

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
