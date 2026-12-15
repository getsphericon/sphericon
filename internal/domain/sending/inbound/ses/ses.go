// Package ses is the Inbound adapter of Amazon SES (ADR 0254): the bounces, complaints, deliveries,
// delays and rejections of the mail an SES Integration sent, as the facts the core reads. It reads
// two forms, each with its own settings: SNS (a signed SNS notification of one configured topic,
// which carries the SES event as its Message) and event publishing (the Amazon EventBridge
// event whose detail is the SES event, verified by HTTP basic auth). The event itself is read by readEvent, so both forms take the same
// mapping.
package ses

import (
	"context"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
)

// Adapter reads SES's callbacks, in the Form its settings name.
type Adapter struct {
	verifier *inbound.SNSVerifier
}

// New builds the adapter over the certificates an SNS signature is checked against
// (inbound.NewSNSCertificates; inbound.NewTestCertificates in a test).
func New(certs inbound.Certificates) *Adapter {
	return &Adapter{verifier: inbound.NewSNSVerifier(certs)}
}

// Reporting says SES reports deliveries and complaints beside bounces, in either Form.
func (*Adapter) Reporting(inbound.SESSettings) inbound.Reporting {
	return inbound.Reporting{Deliveries: true, Complaints: true}
}

// Handle verifies the request as its Form is verified and reads the SES event.
func (a *Adapter) Handle(ctx context.Context, in inbound.Input, s inbound.SESSettings) (inbound.Result, error) {
	switch form := s.Form.(type) {
	case inbound.SESSNSForm:
		return a.handleSNS(ctx, in, form)
	case inbound.SESEventPublishingForm:
		return handleEventPublishing(in, form)
	}
	panic("ses: gochecksumtype names every Form")
}
