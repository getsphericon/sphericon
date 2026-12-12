package site

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"slices"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
)

// SiteEventsList returns the workspace's events, most recent first, each with what its row names.
func (h *Handlers) SiteEventsList(ctx context.Context, params siteapi.SiteEventsListParams) (*siteapi.SiteEventsListOK, error) {
	f := events.LogFilter{Action: params.Action.Or(""), Email: params.Email.Or(""), IncludeMachine: params.IncludeMachine.Or(false)}
	f.ContactID = convert.KeyPtr[siteapi.EntityId](params.ContactId)
	f.BroadcastID, f.AutomationID = convert.KeyPtr[siteapi.EntityId](params.BroadcastId), convert.KeyPtr[siteapi.EntityId](params.AutomationId)
	page, err := h.EventLog.List(ctx, workspaceScope(ctx), f, pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.EventsListPage(page), nil
}

// SiteEventsActions returns the distinct event actions in the workspace, sorted, and the actions
// whose filter may name what sent a message — used to populate the segment builder's
// event-condition picker.
func (h *Handlers) SiteEventsActions(ctx context.Context, _ siteapi.SiteEventsActionsParams) (*siteapi.SiteEventActionsResult, error) {
	scoped := workspaceScope(ctx)

	actions, err := events.DistinctActions(ctx, scoped)
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteEventActionsResult{Actions: actions, MessageActions: slices.Clone(systemevent.MessageActions)}, nil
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
	report, err := h.Analytics.ContactTimeline(ctx, workspaceScope(ctx), resources.EntityKey(params.ContactId), params.IncludeMachine.Or(false))
	if err != nil {
		return nil, err
	}
	return mapper.ContactTimelineToResource(report), nil
}
