// Package mailgun forwards Mailgun callbacks to the selected executor.
package mailgun

import (
	"context"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/smtp"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/emailcallback"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
)

type Adapter struct {
	executor providerexec.CallbackExecutor
}

func New() *Adapter {
	return Routed(smtp.NewMailgun(smtp.Connection{}, false))
}

func Routed(executor providerexec.CallbackExecutor) *Adapter {
	return &Adapter{executor: executor}
}

func (*Adapter) Reporting(inbound.MailgunSettings) inbound.Reporting {
	return inbound.Reporting{Deliveries: true, Complaints: true}
}

func (a *Adapter) Handle(ctx context.Context, in inbound.Input, s inbound.MailgunSettings) (inboundfacts.Result, error) {
	if len(in.Request.Body) > inboundfacts.MaxBodyBytes {
		return inboundfacts.Result{}, inboundfacts.ErrMalformed
	}
	req := &v1.VerifyCallbackRequest{
		ProviderId: smtp.MailgunID, Method: in.Request.Method, Body: in.Request.Body,
		Credentials: map[string]string{"signingKey": s.SigningKey.Current, "previousSigningKey": s.SigningKey.Retiring},
	}
	out, err := emailcallback.New(a.executor).Verify(ctx, req)
	if err != nil {
		return inboundfacts.Result{}, err
	}
	return emailcallback.Notices(out)
}
