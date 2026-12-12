package resources_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/api/staff/resources"
	"github.com/getsphericon/sphericon/ee/domain/insights/abusedetector"
	"github.com/getsphericon/sphericon/ee/domain/insights/workspaceoversight"
	"github.com/getsphericon/sphericon/ent"
	serviceapi "github.com/getsphericon/sphericon/gen/service"
	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	"github.com/getsphericon/sphericon/internal/domain/identity/consentrecords"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

var null = serviceapi.NilTimestamp{Null: true}

func userFeed(t *testing.T, entries ...workspaceoversight.UserFeedEntry) []serviceapi.ServiceUserResource {
	t.Helper()
	page := (&resources.ServiceConverterImpl{}).UserFeedPage(pagination.CursorPage[workspaceoversight.UserFeedEntry]{Items: entries})
	require.NotNil(t, page)
	return page.Items
}

func TestAUserWithoutAMailingsDecisionCarriesNullTimes(t *testing.T) {
	items := userFeed(t, workspaceoversight.UserFeedEntry{User: &ent.User{ID: 7, Name: "Ann", Email: "ann@example.com"}})

	require.NotEmpty(t, items)
	assert.Equal(t, null, items[0].DeletedAt)
	assert.Equal(t, null, items[0].MailingsConsentChangedAt)
	assert.False(t, items[0].MailingsConsent)
	assert.Equal(t, "Ann", items[0].Name.Value)
}

func TestAUserWithAMailingsDecisionCarriesItsTime(t *testing.T) {
	at := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
	items := userFeed(t, workspaceoversight.UserFeedEntry{
		User:    &ent.User{ID: 7},
		Mailing: &consentrecords.Mailing{Accepted: true, DecidedAt: at},
	})

	require.NotEmpty(t, items)
	assert.True(t, items[0].MailingsConsent)
	assert.Equal(t, serviceapi.NewNilTimestamp(serviceapi.Timestamp(at)), items[0].MailingsConsentChangedAt)
	assert.Equal(t, null, items[0].DeletedAt)
}

func TestATombstoneCarriesOnlyTheIDAndTheDeletionTime(t *testing.T) {
	at := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
	items := userFeed(t, workspaceoversight.UserFeedEntry{Tombstone: &ent.UserTombstone{UserID: 9, CreatedAt: at}})

	require.NotEmpty(t, items)
	assert.Equal(t, serviceapi.NewNilTimestamp(serviceapi.Timestamp(at)), items[0].DeletedAt)
	assert.False(t, items[0].Name.Set)
	assert.False(t, items[0].Email.Set)
	assert.False(t, items[0].CreatedAt.Set)
	assert.Equal(t, null, items[0].EmailVerifiedAt)
	assert.Equal(t, null, items[0].MailingsConsentChangedAt)
	assert.False(t, items[0].MailingsConsent)
}

func TestAWorkspaceDetailWithoutABreachCarriesANullWarningAndNoSendCap(t *testing.T) {
	res := (&resources.StaffConverterImpl{}).WorkspaceDetailToResource(
		workspaceoversight.WorkspaceDetail{Workspace: &ent.Workspace{ID: 3, Name: "W", Edges: ent.WorkspaceEdges{Standing: &ent.WorkspaceStanding{}}}, Breach: abusedetector.Breach{Tier: abusedetector.TierNone}}, 5)

	assert.True(t, res.Abuse.Warning.Null)
	assert.False(t, res.SendCap.Set)
	assert.Empty(t, res.Holds)
}

func TestAHoldIsMarkedOnlyForTheStaffMemberWhoSetIt(t *testing.T) {
	mine, other := int64(5), int64(6)
	holds := (&resources.StaffConverterImpl{}).HoldsToResources([]*ent.Hold{{StaffMemberID: &mine}, {StaffMemberID: &other}, {}}, 5)

	marks := make([]staffeeapi.OptBool, 0, len(holds))
	for _, h := range holds {
		marks = append(marks, h.SetByCurrentStaff)
	}
	assert.Equal(t, []staffeeapi.OptBool{staffeeapi.NewOptBool(true), {}, {}}, marks)
}
