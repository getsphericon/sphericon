// Package collect implements the /collect surface: tracking ingestion from customer sites,
// authenticated by the collect key.
package collect

import (
	"context"
	"strconv"
	"time"

	"github.com/samber/lo"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/collect/collecterror"
	"github.com/getsphericon/sphericon/internal/api/collect/resources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/onsiteforms"
	"github.com/getsphericon/sphericon/internal/kernel/batch"
	"github.com/getsphericon/sphericon/internal/kernel/clientip"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/usecase/visitoridentification"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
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
	// maxEventBytes is the most one Event of a batch may measure.
	maxEventBytes int64
}

// NewHandlers builds the collect handlers over the Visitors an Event is collected for and the
// Visitor identification. The size cap of a request is enforced before decoding, in internal/server;
// maxEventBytes caps each Event of a batch, which is refused alone (ADR 0356).
func NewHandlers(visits *visitors.Module, identification *visitoridentification.UseCase, linkIdentity *visitoridentification.LinkIdentity, startLinks *visitoridentification.StartLinks, forms *onsiteforms.Submissions, maxEventBytes int64) *Handlers {
	return &Handlers{visitors: visits, identify: identification, linkIdentity: linkIdentity, startLinks: startLinks, forms: forms, maxEventBytes: maxEventBytes}
}

// CollectEventsCreate records each Event on its own and answers a result per Event (ADR 0356).
func (h *Handlers) CollectEventsCreate(ctx context.Context, req *collectapi.CollectEventsInput) (*collectapi.CollectEventsResult, error) {
	recorded, err := h.visitors.Collect(ctx, auth.CollectScoped(ctx), visitors.CollectInput{
		Events: inputs.Events(req.Events), SentAt: time.Time(req.SentAt), MaxEventBytes: h.maxEventBytes,
	})
	if err != nil {
		return nil, err
	}
	return &collectapi.CollectEventsResult{Results: eventResults(ctx, recorded.Items)}, nil
}

// eventResults is the answer per Event of a batch, in the order of the request.
func eventResults(ctx context.Context, items []batch.Item[struct{}]) []collectapi.CollectEventResult {
	return lo.Map(items, func(item batch.Item[struct{}], i int) collectapi.CollectEventResult {
		if item.Err != nil {
			return collectapi.CollectEventResult{
				Index: narrow.Int32(i), Status: collectapi.CollectEventStatusFailed,
				Error: collectapi.NewNilProblemDetails(collecterror.Item(ctx, item.Err, "/events/"+strconv.Itoa(i))),
			}
		}
		return collectapi.CollectEventResult{
			Index: narrow.Int32(i), Status: collectapi.CollectEventStatusAccepted, Error: collectapi.NilProblemDetails{Null: true},
		}
	})
}

func (h *Handlers) CollectIdentifyCreate(ctx context.Context, req *collectapi.CollectIdentifyInput) error {
	return h.identify.Identify(ctx, auth.CollectScoped(ctx), inputs.Identify(req))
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
		Kind: converter.ObservationKind(req.Kind), Step: onsiteformdef.Step(req.Step),
		Device: converter.ObservationDevice(req.Device), Context: converter.ResponseContext(req.Context.Value),
		SentAt: time.Time(req.SentAt), OccurredAt: time.Time(req.OccurredAt),
	})
}
