package site

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/ent/customfield"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// SiteCustomFieldsList returns the workspace's Custom field definitions — the typed,
// named attribute catalogue (ADR 0006) that feeds the segment builder. Definitions
// are auto-created on first sight at ingest. The full set is returned in a single page
// (the catalogue is small and unpaginated).
func (h *Handlers) SiteCustomFieldsList(ctx context.Context, _ siteapi.SiteCustomFieldsListParams) (*siteapi.SiteCustomFieldsListOK, error) {
	scoped := workspaceScope(ctx)

	items, err := h.Contacts.CustomFields(ctx, scoped)
	if err != nil {
		return nil, err
	}

	return mapper.CustomFieldsListPage(pagination.Whole(items)), nil
}

// SiteCustomFieldsGet returns one Custom field of the Workspace; an unknown id is a 404.
func (h *Handlers) SiteCustomFieldsGet(ctx context.Context, params siteapi.SiteCustomFieldsGetParams) (*siteapi.SiteCustomFieldResource, error) {
	field, err := h.Contacts.CustomField(ctx, workspaceScope(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	return new(mapper.CustomFieldToResource(field)), nil
}

// SiteCustomFieldsUpdate renames a Custom field or changes its type through the Custom field
// retyping use case (owners and admins: the operation's Permission).
func (h *Handlers) SiteCustomFieldsUpdate(ctx context.Context, req *siteapi.SiteUpdateCustomFieldInput, params siteapi.SiteCustomFieldsUpdateParams) (*siteapi.SiteCustomFieldResource, error) {
	field, err := h.CustomFieldRetyping.Update(ctx, workspaceScope(ctx), resources.EntityKey(params.ID), inputs.CustomFieldUpdate(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.CustomFieldToResource(field)), nil
}

// SiteCustomFieldsUnreadCount counts the Contacts whose stored value for a Custom field a candidate
// type does not read: what the retype screen shows under the type select (ADR 0247).
func (h *Handlers) SiteCustomFieldsUnreadCount(ctx context.Context, params siteapi.SiteCustomFieldsUnreadCountParams) (*siteapi.CustomFieldUnreadCount, error) {
	count, err := h.Contacts.UnreadCount(ctx, workspaceScope(ctx), resources.EntityKey(params.ID), customfield.Type(params.Type))
	if err != nil {
		return nil, err
	}
	return new(mapper.CustomFieldUnreadCountToResource(count)), nil
}
