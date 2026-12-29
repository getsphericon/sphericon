package site

import (
	"context"
	"slices"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/infra/events/eventlogpage"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// SiteEventsList returns the workspace's events, the newest first by when they happened, each with what its
// row names.
func (h *Handlers) SiteEventsList(ctx context.Context, params siteapi.SiteEventsListParams) (*siteapi.SiteEventsListOK, error) {
	page, err := h.EventLog.List(ctx, workspaceScope(ctx), inputs.EventsLogFilter(params), pagination.ParamsOf(params.Page, params.PageSize))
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

	actions, err := eventlogpage.DistinctActions(ctx, scoped)
	if err != nil {
		return nil, err
	}
	return new(mapper.EventActionsToResult(resources.EventActions{Actions: actions, MessageActions: slices.Clone(systemevent.MessageActions)})), nil
}

// SiteEventsPropertyKeys returns the property keys of the action's most recent events, distinct
// and sorted: the Enrollment key picker's suggestions (ADR 0165).
func (h *Handlers) SiteEventsPropertyKeys(ctx context.Context, params siteapi.SiteEventsPropertyKeysParams) (*siteapi.SiteEventPropertyKeysResult, error) {
	properties, err := eventlogpage.PropertiesOf(ctx, workspaceScope(ctx), params.Action)
	if err != nil {
		return nil, err
	}
	keys := lo.Map(properties.Items, func(p eventlogpage.Property, _ int) string { return p.Key })
	slices.Sort(keys)
	return new(mapper.EventPropertyKeysToResult(resources.EventPropertyKeys{Keys: keys})), nil
}

func (h *Handlers) SiteContactTimelinesGet(ctx context.Context, params siteapi.SiteContactTimelinesGetParams) (*siteapi.SiteContactTimeline, error) {
	report, err := h.Analytics.ContactTimeline(ctx, workspaceScope(ctx), resources.EntityKey(params.ContactID), params.IncludeMachine.Or(false))
	if err != nil {
		return nil, err
	}
	return mapper.ContactTimelineToResource(report), nil
}
