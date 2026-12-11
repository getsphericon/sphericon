// Package collect implements the /collect surface: tracking ingestion from customer sites,
// authenticated by the collect key.
package collect

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent/contact"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/kernel/clientip"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/usecase/visitoridentification"
	"github.com/samber/lo"
)

type Handlers struct {
	visitors *visitors.Module
	identify *visitoridentification.UseCase
}

// NewHandlers builds the collect handlers over the Visitors an Event is collected for and the
// Visitor identification. Payload size caps (batch, per event) are enforced before decoding, in
// internal/server.
func NewHandlers(visits *visitors.Module, identification *visitoridentification.UseCase) *Handlers {
	return &Handlers{visitors: visits, identify: identification}
}

func (h *Handlers) CollectEventsCreate(ctx context.Context, req *collectapi.CollectEventsInput) error {
	evts := lo.Map(req.Events, func(e collectapi.CollectEventInput, _ int) visitors.CollectEventInput {
		evt := visitors.CollectEventInput{
			VisitorID:     e.VisitorId,
			Action:        e.Action,
			ClientEventID: string(e.ClientEventId.Or("")),
			Properties:    convert.NumberMap(e.Properties.Or(nil)),
		}
		if ts, ok := e.OccurredAt.Get(); ok {
			t := time.Time(ts)
			evt.OccurredAt = &t
		}
		return evt
	})

	return h.visitors.Collect(ctx, auth.CollectScoped(ctx), evts)
}

func (h *Handlers) CollectIdentifyCreate(ctx context.Context, req *collectapi.CollectIdentifyInput) (*collectapi.CollectOkResponse, error) {
	input := visitoridentification.Input{
		VisitorID:     req.VisitorId,
		Email:         (*string)(req.Email.Ptr()),
		Phone:         (*string)(req.Phone.Ptr()),
		SubjectID:     (*string)(req.SubjectId.Ptr()),
		IdentityToken: string(req.IdentityToken.Or("")),
		// The collect surface's door: a Contact it creates is the tracker's, and only a token proves.
		Source: contact.SourceTracker,
	}
	input.Traits = convert.RawMap(req.Traits.Or(nil))
	if browser, ok := req.Context.Get(); ok {
		input.TimeZone = (*string)(browser.TimeZone.Ptr())
		input.Locale = (*string)(browser.Locale.Ptr())
	}

	if err := h.identify.Identify(ctx, auth.CollectScoped(ctx), input); err != nil {
		return nil, err
	}
	return &collectapi.CollectOkResponse{Ok: collectapi.CollectOkResponseOkTrue}, nil
}

// CollectTelegramStartLinksCreate issues the start link on the default Telegram bot: the Visitor's,
// or the Contact's an Identity token proves (ADR 0171).
func (h *Handlers) CollectTelegramStartLinksCreate(ctx context.Context, req *collectapi.CollectTelegramStartLinkInput) (*collectapi.CollectTelegramStartLink, error) {
	link, err := h.identify.StartLink(ctx, auth.CollectScoped(ctx), visitoridentification.StartLinkInput{
		VisitorID: req.VisitorId, IdentityToken: string(req.IdentityToken.Or("")),
	})
	if err != nil {
		return nil, err
	}
	return &collectapi.CollectTelegramStartLink{URL: link.URL, ExpiresAt: collectapi.Timestamp(link.ExpiresAt)}, nil
}

// CollectLinkIdentitiesCreate binds the Visitor to the Contact a Link identity token names (ADR
// 0160), answering alike whatever it binds.
func (h *Handlers) CollectLinkIdentitiesCreate(ctx context.Context, req *collectapi.CollectLinkIdentityInput) error {
	return h.identify.BindLinkIdentity(ctx, auth.CollectScoped(ctx), visitoridentification.LinkIdentityInput{
		VisitorID: req.VisitorId, Token: req.Token, UserAgent: clientip.UserAgentFromContext(ctx),
	})
}

var _ collectapi.Handler = (*Handlers)(nil)

// NewError answers a refused or failed request with the contract's Problem: the status and
// the body are decided once for every surface (internal/api/problem).
func (*Handlers) NewError(ctx context.Context, err error) *collectapi.ProblemDetailsStatusCodeWithHeaders {
	return problem.Collect(ctx, err)
}
