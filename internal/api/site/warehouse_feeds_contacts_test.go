package site_test

import (
	"encoding/json"
	"testing"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/analyticsremoval"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/vocabulary/analyticsremovalkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// fedContact is the row of a Contact of the version 1 in the customer's database.
func fedContact(id int64) *v1.WarehouseRow {
	return &v1.WarehouseRow{Row: &v1.WarehouseRow_Contact{Contact: &v1.WarehouseContact{
		Id: id, Version: 1, CreatedAt: timestamppb.New(time.Unix(0, 0)), CreatedVia: "api", CustomFields: "{}",
	}}}
}

// The fixture's person has a Tag and two Sources, and a number in a Custom field that a float64 does not hold. A direct
// Source is a known one.
func TestWarehouseFeedLoadSendsAContactWhole(t *testing.T) {
	env := newFeedEnv(t)

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabNewContactsID)

	require.NoError(t, out.Err)
	rows := fedRows(env.database(t, fixtures.ConnectionFeedlabNewID), "contacts")
	known := lo.OmitBy(rows[fixtures.ContactFeedlabNoraID], func(_ string, value any) bool { return value == nil })
	assert.Equal(t, map[string]any{
		"id": int64(fixtures.ContactFeedlabNoraID), "version": int64(200), "created_at": time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
		string(conditiontree.AttributeSubjectID): "user-nora", string(conditiontree.AttributeEmail): "nora@feedlab.test",
		string(conditiontree.AttributePhone): "+14155550421", string(conditiontree.AttributeFirstName): "Nora",
		string(conditiontree.AttributeLastName): "Newer", string(conditiontree.AttributeCountry): "DE",
		"created_via": "manual", "custom_fields": json.RawMessage(`{"account":9007199254740993,"plan":"gold"}`),
		"tag_ids":           []int64{fixtures.TagFeedlabTrialID},
		"first_source_kind": "direct", "first_source_occurred_at": time.Date(2026, time.February, 1, 0, 0, 0, 0, time.UTC),
		"last_source_kind": "paid_search", "last_source_occurred_at": time.Date(2026, time.February, 2, 0, 0, 0, 0, time.UTC),
		"last_source_campaign_id": "120", "last_source_campaign_name": "Spring",
		"last_source_utm_source": "google", "last_source_utm_medium": "cpc",
	}, known)
	sources := fedColumn(env.database(t, fixtures.ConnectionFeedlabNewID), "contacts", "last_source_kind")
	assert.Equal(t, map[int64]any{fixtures.ContactFeedlabNoraID: "paid_search", fixtures.ContactFeedlabTheoID: nil}, sources)
}

// The database holds a person who was erased since, one who was merged into another since, whose address would outlive
// an Erasure, and one who did not change. The release before left a removal of the Contact 0, for the Erasure of an
// address that nobody had.
func TestWarehouseFeedLoadFollowsTheContacts(t *testing.T) {
	const merged = 4202004
	env := newFeedEnv(t)
	env.gives(t, fixtures.ConnectionFeedlabFollowingID, warehousefeedstate.Contacts,
		fedContact(fixtures.ContactFeedlabNoraID), fedContact(fixtures.ContactFeedlabTheoID), fedContact(feedlabErasedContactID), fedContact(merged))

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabFollowingContactsID)

	require.NoError(t, out.Err)
	emails := fedColumn(env.database(t, fixtures.ConnectionFeedlabFollowingID), "contacts", "email")
	assert.Equal(t, map[int64]any{fixtures.ContactFeedlabNoraID: "nora@feedlab.test", fixtures.ContactFeedlabTheoID: nil}, emails)
	code := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabFollowingContactsID).ErrorCode
	assert.Nil(t, code)
}

// A Tag deleted from the catalogue leaves the customer's database by the removal that the deletion records.
func TestSiteTagsDeleteRecordsTheRemovalThatAWarehouseFeedFollows(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	params := siteapi.SiteTagsDeleteParams{WorkspaceID: eid(fixtures.FeedlabID), TagID: eid(fixtures.TagFeedlabTrialID)}

	err := faye.SiteTagsDelete(t.Context(), params)

	require.NoError(t, err)
	removals, err := env.Unscoped.AnalyticsRemoval.Query().
		Where(analyticsremoval.WorkspaceID(fixtures.FeedlabID), analyticsremoval.SubjectID(fixtures.TagFeedlabTrialID)).All(t.Context())
	require.NoError(t, err)
	kinds := lo.Map(removals, func(r *ent.AnalyticsRemoval, _ int) analyticsremovalkind.Kind { return r.Kind })
	assert.Equal(t, []analyticsremovalkind.Kind{analyticsremovalkind.Tag}, kinds)
}
