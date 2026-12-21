// Package resources maps Service inputs and outputs to and from the business types.
package resources

import (
	"time"

	"github.com/getsphericon/sphericon/ee/domain/insights/usages"
	"github.com/getsphericon/sphericon/ee/domain/insights/workspaceoversight"
	"github.com/getsphericon/sphericon/ent"
	serviceapi "github.com/getsphericon/sphericon/gen/service"
	"github.com/getsphericon/sphericon/internal/domain/identity/consentrecords"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackinghost"
)

// PeriodLayout is how a Usage period is written on the wire: the calendar month, YYYY-MM.
const PeriodLayout = "2006-01"

// ServiceConverter maps ent rows and the usage figures to the service API resources.
//
// goverter:converter
// goverter:useEmptyOnNil:slice
// goverter:annotate:unmapped
// goverter:name ServiceConverterImpl
// goverter:output:file ./service_converter_gen.go
// goverter:matchIgnoreCase
// goverter:enum:unknown @panic
// goverter:useZeroValueOnPointerInconsistency
// goverter:extend ServiceEntityID
// goverter:extend ServiceEntityKey
// goverter:extend serviceTimestamp
// goverter:extend github.com/getsphericon/sphericon/gen/service:NewNilStringFromPtr
// goverter:extend serviceNilTimestamp
// goverter:extend serviceOptString
// goverter:extend serviceOptEmail
// goverter:extend serviceOptAddress
// goverter:extend serviceOptTimestamp
// goverter:extend serviceNilTimestampAt
// goverter:extend userFeedItem
// goverter:extend count
type ServiceConverter interface {
	// The calling credential as it sees itself.
	IdentityToResource(source *ent.ServiceCredential) serviceapi.ServiceIdentityResource

	HoldToResource(source *ent.Hold) serviceapi.HoldResource
	HoldSetToResult(source holds.Change) serviceapi.HoldSetResult
	HoldClearToResult(source holds.Change) serviceapi.HoldClearResult
	HoldsToResources(source []*ent.Hold) []serviceapi.HoldResource
	HoldsListPage(source pagination.Page[*ent.Hold]) *serviceapi.HoldList

	// A Workspace of the feed with all of its owners.
	// goverter:autoMap Workspace
	WorkspaceToResource(source workspaceoversight.FeedEntry) serviceapi.ServiceWorkspaceResource
	// goverter:map ID UserID
	OwnerToResource(source *ent.User) serviceapi.ServiceWorkspaceOwner
	OwnersToResources(source []*ent.User) []serviceapi.ServiceWorkspaceOwner

	// goverter:autoMap User
	// goverter:map Mailing.Accepted MailingsConsent
	// goverter:map Mailing MailingsConsentChangedAt | mailingDecidedAt
	// goverter:map . DeletedAt | notDeleted
	UserToResource(source feedUser) serviceapi.ServiceUserResource
	// A tombstone carries the deleted User's id and when they were deleted, nothing else.
	// goverter:map UserID ID
	// goverter:map CreatedAt DeletedAt
	// goverter:map . Name | tombstoneName
	// goverter:map . Email | tombstoneEmail
	// goverter:map . EmailVerifiedAt | tombstoneNull
	// goverter:map . CreatedAt | tombstoneCreatedAt
	// goverter:map . MailingsConsent | tombstoneConsent
	// goverter:map . MailingsConsentChangedAt | tombstoneNull
	TombstoneToResource(source *ent.UserTombstone) serviceapi.ServiceUserResource

	// goverter:map CreatedAt ChangedAt
	TrackingHostChangeToResource(source *ent.TrackingHostChange) serviceapi.ServiceTrackingHostChange

	UsageFigureToResource(source usages.Figure) serviceapi.UsageFigure
	// goverter:map Period Period | periodString
	UsageToResource(source usages.WorkspaceUsage) serviceapi.WorkspaceUsageResource

	// Pages: a list response is the module's pagination.Page mapped whole. Items the handler
	// maps itself (an extra per item) arrive as a page of resources (Page.Map).
	// goverter:skipCopySameType
	UsageListPage(source pagination.Page[serviceapi.WorkspaceUsageResource]) *serviceapi.ServiceUsageListOK
	// A feed is the module's pagination.CursorPage mapped whole, each item with what its entry
	// carries (the owners, the mailings consent).
	WorkspaceFeedPage(source pagination.CursorPage[workspaceoversight.FeedEntry]) *serviceapi.ServiceWorkspaceFeedPage
	UserFeedPage(source pagination.CursorPage[workspaceoversight.UserFeedEntry]) *serviceapi.ServiceUserFeedPage
	// goverter:skipCopySameType
	TrackingHostFeedPage(source pagination.CursorPage[serviceapi.ServiceTrackingHostChange]) *serviceapi.ServiceTrackingHostFeedPage

	// Enums: goverter checks each member, matched by value (tools/goverter); a member with no
	// counterpart is mapped with enum:map.
	// goverter:enum:transform value
	TrackingHostStateToResource(source trackinghost.ChangeState) serviceapi.ServiceTrackingHostState
	// goverter:enum:transform value
	UsageMetricToResource(source usages.Metric) serviceapi.UsageMetric
}

func serviceTimestamp(t time.Time) serviceapi.Timestamp { return serviceapi.Timestamp(t) }

func serviceNilTimestamp(t *time.Time) serviceapi.NilTimestamp {
	return serviceapi.NewNilTimestampFromPtr((*serviceapi.Timestamp)(t))
}

// feedUser is a feed entry of a User who exists, with the consent to the operator's mailings the
// entry carries. It is its own type so the one that maps a whole entry (userFeedItem) is not
// the method that maps it.
type feedUser struct {
	User    *ent.User
	Mailing *consentrecords.Mailing
}

// userFeedItem is a feed entry as a resource: a tombstone, or the User with the mailings consent
// the entry carries.
func userFeedItem(c ServiceConverter, e workspaceoversight.UserFeedEntry) serviceapi.ServiceUserResource {
	if e.Tombstone != nil {
		return c.TombstoneToResource(e.Tombstone)
	}
	return c.UserToResource(feedUser{User: e.User, Mailing: e.Mailing})
}

// mailingDecidedAt is when the User last decided on the operator's mailings; null when they
// never did.
func mailingDecidedAt(m *consentrecords.Mailing) serviceapi.NilTimestamp {
	if m == nil {
		return serviceapi.NilTimestamp{Null: true}
	}
	return serviceapi.NewNilTimestamp(serviceapi.Timestamp(m.DecidedAt))
}

// notDeleted is the deletion time of a User who exists: null.
func notDeleted(feedUser) serviceapi.NilTimestamp {
	return serviceapi.NilTimestamp{Null: true}
}

// A tombstone carries no profile: its name, email and creation time are absent, its
// verification and consent times null and its consent false.
func tombstoneName(*ent.UserTombstone) serviceapi.OptString { return serviceapi.OptString{} }
func tombstoneEmail(*ent.UserTombstone) serviceapi.OptEmailAddress {
	return serviceapi.OptEmailAddress{}
}
func tombstoneCreatedAt(*ent.UserTombstone) serviceapi.OptTimestamp { return serviceapi.OptTimestamp{} }
func tombstoneConsent(*ent.UserTombstone) bool                      { return false }
func tombstoneNull(*ent.UserTombstone) serviceapi.NilTimestamp {
	return serviceapi.NilTimestamp{Null: true}
}

func serviceOptString(v string) serviceapi.OptString { return serviceapi.NewOptString(v) }

func serviceOptAddress(a emailaddress.Address) serviceapi.OptEmailAddress {
	return serviceOptEmail(a.String())
}

func serviceOptEmail(v string) serviceapi.OptEmailAddress {
	return serviceapi.NewOptEmailAddress(serviceapi.EmailAddress(v))
}

func serviceOptTimestamp(t time.Time) serviceapi.OptTimestamp {
	return serviceapi.NewOptTimestamp(serviceapi.Timestamp(t))
}

func serviceNilTimestampAt(t time.Time) serviceapi.NilTimestamp {
	return serviceapi.NewNilTimestamp(serviceapi.Timestamp(t))
}

func periodString(t time.Time) string { return t.Format(PeriodLayout) }

// count narrows a count to the contract's int32.
func count(n int) int32 { return narrow.Int32(n) }

// ServiceEntityID and ServiceEntityKey are the one place a primary key crosses the contract boundary: the
// domain holds it as an int64 and the contract writes it as the EntityId string.
func ServiceEntityID(key int64) serviceapi.EntityID { return convert.ID[serviceapi.EntityID](key) }

func ServiceEntityKey(id serviceapi.EntityID) int64 { return convert.Key(id) }
