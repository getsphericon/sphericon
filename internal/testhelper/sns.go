package testhelper

import (
	"context"
	"crypto/x509"
	_ "embed"
	"encoding/pem"
	"errors"
)

// testSNSCertPEM is a certificate made for tests only: its private key was discarded after it
// signed the sample notifications of the tests. The test harness uses it to verify those notifications offline.
//
//go:embed testdata/sns/snstest.pem
var testSNSCertPEM []byte

//go:embed testdata/sns/snstest-bounces.pem
var testSNSBounceCertPEM []byte

//go:embed testdata/sns/snstest-run.pem
var testSNSRunCertPEM []byte

// testCertificates serves the offline certificates for the signed fixture notifications.
type testCertificates struct{}

// Certificate selects the fixture certificate used to sign the notification.
func (*testCertificates) Certificate(_ context.Context, certURL string) (*x509.Certificate, error) {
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
