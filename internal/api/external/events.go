package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"

	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"github.com/getsphericon/sphericon/internal/infra/events/eventlogpage"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// EventsList returns the Workspace's Events, the latest to happen first.
func (h *Handlers) EventsList(ctx context.Context, params externalapi.EventsListParams) (*externalapi.EventPage, error) {
	page, err := eventlogpage.ListLog(ctx, auth.TokenScoped(ctx), inputs.EventsLogFilter(params), pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.EventPage(page), nil
}

// EventsGet reads an Event with its properties; an Event of another Workspace is not found.
func (h *Handlers) EventsGet(ctx context.Context, params externalapi.EventsGetParams) (*externalapi.EventResource, error) {
	event, err := eventlogpage.Read(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.EventID))
	if err != nil {
		return nil, err
	}
	return new(mapper.EventToResource(event)), nil
}

// EventsCreate records each Event independently and answers a result per Event: a failed one
// carries the problem it alone would have been answered with.
func (h *Handlers) EventsCreate(ctx context.Context, req *externalapi.RecordEventsInput, _ externalapi.EventsCreateParams) (*externalapi.RecordEventsResult, error) {
	batch, err := inputs.Events(req.Events, req.Backfill.Or(false))
	if err != nil {
		return nil, err
	}
	// The module resolves identity and publishes each Event on its own; rows land
	// asynchronously (accept-then-process).
	recorded, err := h.EventRecording.RecordEach(ctx, auth.TokenScoped(ctx), batch)
	if err != nil {
		return nil, err
	}
	return new(mapper.EventsRecordedToResult(recorded, ctx)), nil
}

func (h *Handlers) EventActionsList(ctx context.Context) (*externalapi.EventActionList, error) {
	actions, err := eventlogpage.DistinctActions(ctx, auth.TokenScoped(ctx))
	if err != nil {
		return nil, err
	}
	return mapper.EventActionList(pagination.Whole(actions)), nil
}

// EventPropertiesList returns the properties the last Events of an action carried.
func (h *Handlers) EventPropertiesList(ctx context.Context, params externalapi.EventPropertiesListParams) (*externalapi.EventPropertyList, error) {
	properties, err := eventlogpage.PropertiesOf(ctx, auth.TokenScoped(ctx), params.Action)
	if err != nil {
		return nil, err
	}
	return new(mapper.EventPropertiesToList(properties)), nil
}
