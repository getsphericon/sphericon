// Package collect implements the /collect surface: tracking ingestion from customer sites,
// authenticated by the collect key.
package collect

import (
	"context"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/collect/collecterror"
	"github.com/getsphericon/sphericon/internal/api/collect/resources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/onsiteforms"
	"github.com/getsphericon/sphericon/internal/kernel/clientip"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/usecase/visitoridentification"
)

var (
	inputs    = &resources.InputsImpl{}
	converter = &resources.ConverterImpl{}
)

type Handlers struct {
	visitors     *visitors.Module
	identify     *visitoridentification.UseCase
	forms        *onsiteforms.Submissions
	linkIdentity *visitoridentification.LinkIdentity
	startLinks   *visitoridentification.StartLinks
}

// NewHandlers builds the collect handlers over the Visitors an Event is collected for and the
// Visitor identification. Payload size caps (batch, per event) are enforced before decoding, in
// internal/server.
func NewHandlers(visits *visitors.Module, identification *visitoridentification.UseCase, linkIdentity *visitoridentification.LinkIdentity, startLinks *visitoridentification.StartLinks, forms *onsiteforms.Submissions) *Handlers {
	return &Handlers{visitors: visits, identify: identification, linkIdentity: linkIdentity, startLinks: startLinks, forms: forms}
}

func (h *Handlers) CollectEventsCreate(ctx context.Context, req *collectapi.CollectEventsInput) error {
	return h.visitors.Collect(ctx, auth.CollectScoped(ctx), inputs.Events(req.Events))
}

func (h *Handlers) CollectIdentifyCreate(ctx context.Context, req *collectapi.CollectIdentifyInput) (*collectapi.CollectOkResponse, error) {
	if err := h.identify.Identify(ctx, auth.CollectScoped(ctx), inputs.Identify(req)); err != nil {
		return nil, err
	}
	return &collectapi.CollectOkResponse{Ok: collectapi.CollectOkResponseOkTrue}, nil
}

// CollectTelegramStartLinksCreate issues the start link on the default Telegram bot: the Visitor's,
// or the Contact's an Identity token proves (ADR 0171).
func (h *Handlers) CollectTelegramStartLinksCreate(ctx context.Context, req *collectapi.CollectTelegramStartLinkInput) (*collectapi.CollectTelegramStartLink, error) {
	link, err := h.startLinks.StartLink(ctx, auth.CollectScoped(ctx), inputs.StartLink(req))
	if err != nil {
		return nil, err
	}
	return converter.TelegramStartLink(link), nil
}

// CollectLinkIdentitiesCreate binds the Visitor to the Contact a Link identity token names (ADR
// 0160), answering alike whatever it binds.
func (h *Handlers) CollectLinkIdentitiesCreate(ctx context.Context, req *collectapi.CollectLinkIdentityInput) error {
	input := inputs.LinkIdentity(req)
	input.UserAgent = clientip.UserAgentFromContext(ctx)
	return h.linkIdentity.BindLinkIdentity(ctx, auth.CollectScoped(ctx), input)
}

var _ collectapi.Handler = (*Handlers)(nil)

// NewError answers a handler failure with this surface’s Problem Details.
func (*Handlers) NewError(ctx context.Context, err error) *collectapi.ProblemDetailsStatusCodeWithHeaders {
	return collecterror.NewError(ctx, err)
}

func (h *Handlers) CollectOnsiteFormObservationsCreate(ctx context.Context, req *collectapi.OnsiteFormObservationInput) error {
	return h.forms.Observe(ctx, auth.CollectScoped(ctx), onsiteforms.Observation{
		ID: convert.Key(req.FormID), Version: convert.Key(req.VersionID),
		VisitorID: req.VisitorID, ClientEventID: string(req.ClientEventID),
		Kind: converter.ObservationKind(req.Kind), Step: converter.ObservationStep(req.Step),
		Device: converter.ObservationDevice(req.Device), Context: converter.ResponseContext(req.Context.Value),
	})
}
