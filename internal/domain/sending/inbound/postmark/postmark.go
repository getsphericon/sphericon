// Package postmark forwards Postmark callbacks to the selected executor.
package postmark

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
	return Routed(smtp.NewPostmark(smtp.Connection{}, false))
}

func Routed(executor providerexec.CallbackExecutor) *Adapter {
	return &Adapter{executor: executor}
}

func (*Adapter) Reporting(inbound.PostmarkSettings) inbound.Reporting {
	return inbound.Reporting{Deliveries: true, Complaints: true}
}

func (a *Adapter) Handle(ctx context.Context, in inbound.Input, s inbound.PostmarkSettings) (inboundfacts.Result, error) {
	if len(in.Request.Body) > inboundfacts.MaxBodyBytes {
		return inboundfacts.Result{}, inboundfacts.ErrMalformed
	}
	req := &v1.VerifyCallbackRequest{
		ProviderId: smtp.PostmarkID, Method: in.Request.Method, Body: in.Request.Body,
		Credentials: map[string]string{"user": s.User, "password": s.Secret.Current, "previousPassword": s.Secret.Retiring},
	}
	for _, value := range in.Request.Header.Values("Authorization") {
		req.Headers = append(req.Headers, &v1.CallbackHeader{Name: "Authorization", Values: [][]byte{[]byte(value)}})
	}
	out, err := emailcallback.New(a.executor).Verify(ctx, req)
	if err != nil {
		return inboundfacts.Result{}, err
	}
	return emailcallback.Notices(out)
}
