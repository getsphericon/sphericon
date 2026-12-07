package site

import (
	"context"
	"slices"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
)

// SiteEventsList returns the workspace's events, most recent first, each with what its row names.
func (h *Handlers) SiteEventsList(ctx context.Context, params siteapi.SiteEventsListParams) (*siteapi.SiteEventsListOK, error) {
	f := events.LogFilter{Action: params.Action.Or(""), Email: params.Email.Or(""), IncludeMachine: params.IncludeMachine.Or(false)}
	f.ContactID = (*int64)(params.ContactId.Ptr())
	f.BroadcastID, f.AutomationID = (*int64)(params.BroadcastId.Ptr()), (*int64)(params.AutomationId.Ptr())
	page, err := h.eventLog.List(ctx, workspaceScope(ctx), f, pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.EventsListPage(page), nil
}

// SiteEventsActions returns the distinct event actions in the workspace, sorted, with how many days
// of analytical Events the Instance keeps, which an event test with no window counts back to, the
// actions whose filter may name what sent a message and the actions kept whatever their age —
// used to populate the segment builder's event-condition picker.
func (h *Handlers) SiteEventsActions(ctx context.Context, _ siteapi.SiteEventsActionsParams) (*siteapi.SiteEventActionsResult, error) {
	scoped := workspaceScope(ctx)

	actions, err := events.DistinctActions(ctx, scoped)
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteEventActionsResult{
		Actions: actions, EventsKeptDays: narrow.Int32(h.segments.EventsKeptDays()),
		MessageActions: slices.Clone(systemevent.MessageActions), KeptActions: slices.Clone(systemevent.KeptActions),
	}, nil
}

// SiteEventsPropertyKeys returns the property keys of the action's most recent events, distinct
// and sorted: the Enrollment key picker's suggestions (ADR 0165).
func (h *Handlers) SiteEventsPropertyKeys(ctx context.Context, params siteapi.SiteEventsPropertyKeysParams) (*siteapi.SiteEventPropertyKeysResult, error) {
	keys, err := events.PropertyKeys(ctx, workspaceScope(ctx), params.Action)
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteEventPropertyKeysResult{Keys: keys}, nil
}

func (h *Handlers) SiteEventsContactTimeline(ctx context.Context, params siteapi.SiteEventsContactTimelineParams) (*siteapi.SiteContactTimeline, error) {
	report, err := h.analytics.ContactTimeline(ctx, workspaceScope(ctx), int64(params.ContactId), params.IncludeMachine.Or(false))
	if err != nil {
		return nil, err
	}
	return mapper.ContactTimelineToResource(report), nil
}
