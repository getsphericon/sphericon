package external

import (
	"context"
	"strconv"

	externalapi "github.com/getsphericon/sphericon/gen/external"

	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// EventsCreate records each Event independently and answers a result per Event: a failed one
// carries the problem it alone would have been answered with.
func (h *Handlers) EventsCreate(ctx context.Context, req *externalapi.RecordEventsInput, _ externalapi.EventsCreateParams) (*externalapi.RecordEventsResultHeaders, error) {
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
	results := make([]externalapi.EventResult, len(recorded.Items))
	for i, o := range recorded.Items {
		results[i] = externalapi.EventResult{Index: int32(i), Status: externalapi.EventResultStatusAccepted, Error: externalapi.NilProblemDetails{Null: true}}
		if o.Err != nil {
			results[i].Status = externalapi.EventResultStatusFailed
			results[i].Error = externalapi.NewNilProblemDetails(problem.ExternalItem(ctx, o.Err, "/events/"+strconv.Itoa(i)))
		}
	}
	return &externalapi.RecordEventsResultHeaders{Response: externalapi.RecordEventsResult{Results: results}}, nil
}

func (h *Handlers) EventActionsList(ctx context.Context, params externalapi.EventActionsListParams) (*externalapi.EventActionListHeaders, error) {
	page, err := events.ActionsPage(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit))
	if err != nil {
		return nil, err
	}
	return &externalapi.EventActionListHeaders{Response: *mapper.EventActionList(page)}, nil
}
