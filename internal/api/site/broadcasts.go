package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// onChannel names the Broadcast id as the endpoints of one Channel read it: on that Channel.
func onChannel(ch channels.Channel, id siteapi.EntityID) broadcasts.OnChannel {
	return broadcasts.OnChannel{Channel: ch, ID: resources.EntityKey(id)}
}

func (h *Handlers) SiteBroadcastsList(ctx context.Context, params siteapi.SiteBroadcastsListParams) (*siteapi.SiteBroadcastsListOK, error) {
	ws := workspaceScope(ctx)

	page, err := h.BroadcastViews.List(ctx, ws, pagination.ParamsOf(params.Page, params.PageSize), inputs.BroadcastsListFilter(params))
	if err != nil {
		return nil, err
	}
	return mapper.BroadcastsListPage(page.Map(mapper.BroadcastToSummary)), nil
}

// SiteBroadcastsGet reads a Broadcast of any Channel as its summary.
func (h *Handlers) SiteBroadcastsGet(ctx context.Context, params siteapi.SiteBroadcastsGetParams) (*siteapi.SiteBroadcastSummary, error) {
	v, err := h.BroadcastViews.Get(ctx, workspaceScope(ctx), resources.EntityKey(params.BroadcastID))
	if err != nil {
		return nil, err
	}
	return new(mapper.BroadcastToSummary(v)), nil
}

// SiteBroadcastsArchive archives a draft, sent or failed broadcast (ADR 0100): it leaves the list
// but keeps its report, tracking and figures.
func (h *Handlers) SiteBroadcastsArchive(ctx context.Context, params siteapi.SiteBroadcastsArchiveParams) (*siteapi.SiteBroadcastSummary, error) {
	ws := workspaceScope(ctx)

	id := resources.EntityKey(params.BroadcastID)
	v, err := h.BroadcastViews.Archive(ctx, ws, id)
	if err != nil {
		return nil, err
	}
	return new(mapper.BroadcastToSummary(v)), nil
}

// SiteBroadcastsUnarchive brings an archived broadcast back to the list.
func (h *Handlers) SiteBroadcastsUnarchive(ctx context.Context, params siteapi.SiteBroadcastsUnarchiveParams) (*siteapi.SiteBroadcastSummary, error) {
	ws := workspaceScope(ctx)

	id := resources.EntityKey(params.BroadcastID)
	v, err := h.BroadcastViews.Unarchive(ctx, ws, id)
	if err != nil {
		return nil, err
	}
	return new(mapper.BroadcastToSummary(v)), nil
}

// SiteBroadcastsSend sends a draft or scheduled broadcast immediately. The state
// machine lives in the broadcasts module; this is the HTTP adapter.
func (h *Handlers) SiteBroadcastsSend(ctx context.Context, req *siteapi.RevisionInput, params siteapi.SiteBroadcastsSendParams) (*siteapi.SiteBroadcastSummary, error) {
	ws := workspaceScope(ctx)

	id := resources.EntityKey(params.BroadcastID)

	v, err := h.BroadcastViews.Send(ctx, ws, id, int64(req.Revision))
	if err != nil {
		return nil, err
	}
	return new(mapper.BroadcastToSummary(v)), nil
}

// SiteBroadcastsSchedule schedules a draft broadcast to send at a future time: a local date and time
// the frontend reads in the Workspace time zone (ADR 0206), or a local time in each Recipient's zone
// (ADR 0157).
func (h *Handlers) SiteBroadcastsSchedule(ctx context.Context, req *siteapi.SiteScheduleBroadcastInput, params siteapi.SiteBroadcastsScheduleParams) (*siteapi.SiteBroadcastSummary, error) {
	ws := workspaceScope(ctx)

	id := resources.EntityKey(params.BroadcastID)

	in := inputs.BroadcastSchedule(req)
	zone, err := workspaceZone(ctx)
	if err != nil {
		return nil, err
	}
	in.WorkspaceZone = zone
	v, err := h.BroadcastViews.Schedule(ctx, ws, id, in)
	if err != nil {
		return nil, err
	}
	return new(mapper.BroadcastToSummary(v)), nil
}

// SiteBroadcastsUnschedule returns a scheduled broadcast to draft.
func (h *Handlers) SiteBroadcastsUnschedule(ctx context.Context, params siteapi.SiteBroadcastsUnscheduleParams) (*siteapi.SiteBroadcastSummary, error) {
	v, err := h.BroadcastViews.Unschedule(ctx, workspaceScope(ctx), resources.EntityKey(params.BroadcastID))
	if err != nil {
		return nil, err
	}
	return new(mapper.BroadcastToSummary(v)), nil
}

// SiteBroadcastsCancel ends a sending broadcast (ADR 0150) and answers it with the recipients it
// left unsent.
func (h *Handlers) SiteBroadcastsCancel(ctx context.Context, params siteapi.SiteBroadcastsCancelParams) (*siteapi.SiteBroadcastSummary, error) {
	v, err := h.BroadcastViews.Cancel(ctx, workspaceScope(ctx), resources.EntityKey(params.BroadcastID))
	if err != nil {
		return nil, err
	}
	return new(mapper.BroadcastToSummary(v)), nil
}

// SiteBroadcastsPickWinner picks the Winner of a Split test by hand (ADR 0152) and answers the
// broadcast with the rest of its audience released.
func (h *Handlers) SiteBroadcastsPickWinner(ctx context.Context, req *siteapi.PickBroadcastWinnerInput, params siteapi.SiteBroadcastsPickWinnerParams) (*siteapi.SiteBroadcastSummary, error) {
	v, err := h.BroadcastViews.PickWinner(ctx, workspaceScope(ctx), resources.EntityKey(params.BroadcastID), resources.EntityKey(req.VariantID))
	if err != nil {
		return nil, err
	}
	return new(mapper.BroadcastToSummary(v)), nil
}

// SiteBroadcastsContinue lifts a Broadcast's review Hold with the revision its Member saw.
func (h *Handlers) SiteBroadcastsContinue(ctx context.Context, req *siteapi.RevisionInput, params siteapi.SiteBroadcastsContinueParams) (*siteapi.SiteBroadcastSummary, error) {
	v, err := h.BroadcastViews.Continue(ctx, workspaceScope(ctx), resources.EntityKey(params.BroadcastID), int64(req.Revision))
	if err != nil {
		return nil, err
	}
	return new(mapper.BroadcastToSummary(v)), nil
}

// SiteSendingWindowForecastsCreate answers how many of a Broadcast's recipients its Sending window would
// hold at the moment the editor would schedule it, read as Schedule reads it, or now, and when the
// last of them is reached (ADR 0134).
func (h *Handlers) SiteSendingWindowForecastsCreate(ctx context.Context, req *siteapi.SiteSendingWindowForecastInput, _ siteapi.SiteSendingWindowForecastsCreateParams) (*siteapi.SiteSendingWindowForecast, error) {
	in, err := inputs.BroadcastOutsideWindow(req)
	if err != nil {
		return nil, err
	}
	if in.WorkspaceZone, err = workspaceZone(ctx); err != nil {
		return nil, err
	}
	held, err := h.Broadcasts.OutsideWindow(ctx, workspaceScope(ctx), in)
	if err != nil {
		return nil, err
	}
	return new(mapper.OutsideWindowToResource(held)), nil
}

// SiteBroadcastsReview reads what sending or scheduling the Broadcast would approve (ADR 0132): its
// authors since it was last scheduled or sent, its Segment's last author and the hosts its message
// reaches. Its warnings of the maximums per 24 hours are judged at the planned start the request
// names, read as Schedule reads it (ADR 0272).
func (h *Handlers) SiteBroadcastsReview(ctx context.Context, params siteapi.SiteBroadcastsReviewParams) (*siteapi.SiteBroadcastReview, error) {
	in, err := inputs.BroadcastReview(params)
	if err != nil {
		return nil, err
	}
	if in.WorkspaceZone, err = workspaceZone(ctx); err != nil {
		return nil, err
	}
	r, err := h.Broadcasts.ReviewLocal(ctx, workspaceScope(ctx), resources.EntityKey(params.BroadcastID), in)
	if err != nil {
		return nil, err
	}
	return new(mapper.BroadcastReviewToResource(r)), nil
}

// workspaceZone is the time zone of the operation's Workspace (ADR 0057), nil while none is set:
// Access loaded the Workspace with the caller's Membership, so the module reads a frontend's local
// date and time on its clock (ADR 0206) without reading the Workspace again.
func workspaceZone(ctx context.Context) (*string, error) {
	ws, err := callerWorkspace(ctx)
	if err != nil {
		return nil, err
	}
	return ws.Timezone, nil
}
