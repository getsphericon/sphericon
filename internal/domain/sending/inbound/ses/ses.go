// Package ses translates verified SES callbacks into app delivery notices.
package ses

import (
	"context"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	shared "github.com/getsphericon/integrations/providers/ses"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/emailcallback"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
)

type Adapter struct {
	executor providerexec.CallbackExecutor
}

func New(certs inbound.Certificates) *Adapter {
	return Routed(shared.New(nil).WithCertificates(certs))
}

func Routed(executor providerexec.CallbackExecutor) *Adapter {
	return &Adapter{executor: executor}
}

func (*Adapter) Reporting(inbound.SESSettings) inbound.Reporting {
	return inbound.Reporting{Deliveries: true, Complaints: true}
}

func (a *Adapter) Handle(ctx context.Context, in inbound.Input, s inbound.SESSettings) (inboundfacts.Result, error) {
	req := &v1.VerifyCallbackRequest{
		ProviderId: shared.ID, Url: in.Request.URL, Method: in.Request.Method, Body: in.Request.Body,
	}
	switch form := s.Form.(type) {
	case inbound.SESSNSForm:
		req.Settings = map[string]string{"form": "sns", "topic": form.Topic}
	case inbound.SESEventPublishingForm:
		req.Settings = map[string]string{"form": "eventPublishing"}
		req.Credentials = map[string]string{
			"user": form.User, "password": form.Secret.Current, "previousPassword": form.Secret.Retiring,
		}
		for _, authorization := range in.Request.Header.Values("Authorization") {
			req.Headers = append(req.Headers, &v1.CallbackHeader{Name: "Authorization", Values: [][]byte{[]byte(authorization)}})
		}
	}
	out, err := emailcallback.New(a.executor).Verify(ctx, req)
	if err != nil {
		return inboundfacts.Result{}, err
	}
	// An SES callback is acknowledged by its status code alone.
	if out.GetAcknowledgement() != nil {
		return inboundfacts.Result{}, inboundfacts.ErrUnreadable
	}
	if confirmation, ok := out.GetResult().(*v1.VerifyCallbackResponse_ConfirmationUrl); ok {
		if shared.CheckAWSURL(confirmation.ConfirmationUrl) != nil {
			return inboundfacts.Result{}, inboundfacts.ErrUnreadable
		}
		return inboundfacts.Result{Action: &inboundfacts.Action{Kind: inboundfacts.ActionConfirm, URL: confirmation.ConfirmationUrl}}, nil
	}
	return emailcallback.Notices(out)
}
