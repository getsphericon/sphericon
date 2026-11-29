package staff

import (
	"context"

	"github.com/getsphericon/sphericon/ee/domain/insights/workspaceoversight"
	serviceapi "github.com/getsphericon/sphericon/gen/service"
)

// ServiceUserFeedList is the Users created, changed or deleted since a cursor, each with their
// current consent to the operator's mailings (needs users:read).
func (h *ServiceHandlers) ServiceUserFeedList(ctx context.Context, params serviceapi.ServiceUserFeedListParams) (*serviceapi.ServiceUserFeedPage, error) {
	page, err := h.module.UserFeed(ctx, params.Cursor.Or(""), int(params.Limit.Value))
	if err != nil {
		return nil, err
	}
	return serviceMapper.UserFeedPage(page.Map(userFeedItem)), nil
}

// userFeedItem is a feed entry as a resource: a tombstone, or the User with the mailings consent
// the entry carries.
func userFeedItem(e workspaceoversight.UserFeedEntry) serviceapi.ServiceUserResource {
	null := serviceapi.NilTimestamp{Null: true}
	if e.Tombstone != nil {
		item := serviceMapper.TombstoneToResource(e.Tombstone)
		item.EmailVerifiedAt, item.MailingsConsentChangedAt = null, null
		return item
	}
	item := serviceMapper.UserToResource(e.User)
	item.DeletedAt, item.MailingsConsentChangedAt = null, null
	if e.Mailing != nil {
		item.MailingsConsent = e.Mailing.Accepted
		item.MailingsConsentChangedAt = serviceapi.NewNilTimestamp(serviceapi.Timestamp(e.Mailing.DecidedAt))
	}
	return item
}
