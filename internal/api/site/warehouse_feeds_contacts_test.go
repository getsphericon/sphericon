package site_test

import (
	"encoding/json"
	"testing"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	integrationwarehouse "github.com/getsphericon/integrations/warehouse"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/usecase/contactmerge"
	"github.com/getsphericon/sphericon/internal/vocabulary/analyticsremovalkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// byID are the rows of a table of the customer's database by their id.
func (d *feedDriver) byID(table string) map[int64]map[string]any {
	return lo.KeyBy(d.database().Rows(table), func(row map[string]any) int64 {
		id, _ := row["id"].(int64)
		return id
	})
}

func (d *feedDriver) contacts() map[int64]map[string]any { return d.byID("contacts") }

func (d *feedDriver) tagNames() map[int64]string {
	return lo.MapValues(d.byID("tags"), func(row map[string]any, _ int64) string {
		name, _ := row["name"].(string)
		return name
	})
}

// assertNobodyNamed fails when a row of any table or view the database holds, asked for them, carries the
// person's id as a Contact's or one of what names them.
func (d *feedDriver) assertNobodyNamed(contactID int64, named []string) {
	d.t.Helper()
	columns := lo.SliceToMap(integrationwarehouse.Tables(), func(table *v1.WarehouseTable) (string, string) {
		return table.GetName(), table.GetContactColumn()
	})
	tables := d.database().Tables()
	// Every table of the feed stands, so that none passes by being absent.
	require.Subset(d.t, tables, warehousefeedstate.Table("").Values())
	for _, table := range tables {
		for _, row := range d.database().Rows(table) {
			assert.NotEqual(d.t, contactID, row[columns[table]], "table %s", table)
			assert.NotEqual(d.t, contactID, row["contact_id"], "table %s", table)
			text, err := json.Marshal(row)
			require.NoError(d.t, err)
			for _, value := range named {
				assert.NotContains(d.t, string(text), value, "table %s", table)
			}
		}
	}
}

func TestSiteWarehouseFeedCarriesContactsAndTags(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()

	for _, name := range siteapi.SiteWarehouseFeedTableName("").AllValues() {
		table := d.tableNamed(connection, name)
		assert.Equal(t, siteapi.SiteWarehouseFeedLoadStateFollowing, table.State, name)
		assert.False(t, table.LastLoadedAt.Null, name)
	}
	stored, err := d.scope().Contact().Query().All(t.Context())
	require.NoError(t, err)
	rows := d.contacts()
	assert.ElementsMatch(t, lo.Map(stored, func(c *ent.Contact, _ int) int64 { return c.ID }), lo.Keys(rows))
	person := rows[fixtures.ContactErasableID]
	assert.Equal(t, "erin@initech.test", person["email"])
	assert.Equal(t, "+14155550300", person["phone"])
	assert.Equal(t, "user-erin-300", person["subject_id"])
	assert.Equal(t, "Erin", person["first_name"])
	assert.Equal(t, "DE", person["country"])
	assert.Equal(t, string(createdvia.Manual), person["created_via"])
	assert.Equal(t, []int64{fixtures.TagInitechID}, person["tag_ids"])
	fields, _ := person["custom_fields"].(json.RawMessage)
	assert.JSONEq(t, `{"plan":"gold"}`, string(fields))
	assert.Equal(t, fixtures.TagInitechName, d.tagNames()[fixtures.TagInitechID])
}

func TestSiteWarehouseFeedReplacesTheRowOfAChangedContact(t *testing.T) {
	d := newFeedDriver(t)
	d.started()
	people := lo.Keys(d.contacts())

	// test writes: the edit the feed must follow is the subject
	_, err := testhelper.Module[*contacts.Module](d.env).Update(t.Context(), d.scope(), fixtures.ContactErasableID, contacts.UpdateInput{
		Origin: createdvia.Manual, LastName: patch.Set("Okafor"), CustomFields: patch.Set(map[string]any{"plan": "silver"}),
	})
	require.NoError(t, err)
	// test writes: the Tag given while the feed runs is the subject
	tag, err := d.owner.SiteTagsApply(t.Context(), &siteapi.ApplyTagInput{Name: "trial"},
		siteapi.SiteTagsApplyParams{WorkspaceID: d.initech, ContactID: testhelper.EID[siteapi.EntityID](fixtures.ContactErasableID)})
	require.NoError(t, err)
	d.nextLoad()

	rows := d.contacts()
	assert.ElementsMatch(t, people, lo.Keys(rows), "a changed person keeps their one row")
	person := rows[fixtures.ContactErasableID]
	assert.Equal(t, "Okafor", person["last_name"])
	fields, _ := person["custom_fields"].(json.RawMessage)
	assert.JSONEq(t, `{"plan":"silver"}`, string(fields))
	added := testhelper.Key(tag.ID)
	assert.ElementsMatch(t, []int64{fixtures.TagInitechID, added}, person["tag_ids"])
	assert.Equal(t, "trial", d.tagNames()[added])
}

// mergeBystanderIntoRefuser merges Ben into Rita.
func (d *feedDriver) mergeBystanderIntoRefuser() {
	d.t.Helper()
	merges, choice := testhelper.Module[*contactmerge.UseCase](d.env), contactmerge.Choice{OtherID: fixtures.ContactBystanderID}
	preview, err := merges.Preview(d.t.Context(), d.scope(), fixtures.ContactRefuserID, choice)
	require.NoError(d.t, err)
	// test writes: the Merge the feed must follow is the subject
	err = merges.Merge(d.t.Context(), d.scope(), fixtures.ContactRefuserID,
		contactmerge.Confirmation{Choice: choice, Token: preview.Token, UserID: fixtures.InitechOwnerOlgaID})
	require.NoError(d.t, err)
}

// The person who is merged into another is in no row any more, or their address would outlive an Erasure.
func TestSiteWarehouseFeedLosesWhoWasMergedIntoAnother(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	require.Contains(t, d.contacts(), int64(fixtures.ContactBystanderID))

	d.mergeBystanderIntoRefuser()
	d.nextLoad()

	people := d.contacts()
	assert.NotContains(t, people, int64(fixtures.ContactBystanderID))
	assert.Contains(t, people, int64(fixtures.ContactRefuserID))
	d.assertInStep()
	d.assertFollowing(connection)
}

func TestSiteWarehouseFeedFollowsTheCatalogueOfTags(t *testing.T) {
	d := newFeedDriver(t)
	// test writes: the Tag renamed and then deleted under the feed is the subject
	tag, err := d.owner.SiteTagsApply(t.Context(), &siteapi.ApplyTagInput{Name: "trial"},
		siteapi.SiteTagsApplyParams{WorkspaceID: d.initech, ContactID: testhelper.EID[siteapi.EntityID](fixtures.ContactErasableID)})
	require.NoError(t, err)
	id := testhelper.Key(tag.ID)
	d.settle()
	d.started()
	require.Equal(t, "trial", d.tagNames()[id])

	// test writes: no operation renames a Tag; the row's new name is what the feed must take
	require.NoError(t, d.scope().Tag().UpdateOneID(id).SetName("Trial").Exec(t.Context()))
	d.nextLoad()
	assert.Equal(t, "Trial", d.tagNames()[id])

	// test writes: the deletion from the catalogue is the subject
	err = d.owner.SiteTagsDelete(t.Context(), siteapi.SiteTagsDeleteParams{WorkspaceID: d.initech, TagID: tag.ID})
	require.NoError(t, err)
	d.nextLoad()
	assert.NotContains(t, d.tagNames(), id)
	assert.Contains(t, d.tagNames(), int64(fixtures.TagInitechID))
	assert.Equal(t, []int64{fixtures.TagInitechID}, d.contacts()[fixtures.ContactErasableID]["tag_ids"])
}

func TestSiteWarehouseFeedSendsTheNumbersOfCustomFieldsWhole(t *testing.T) {
	d := newFeedDriver(t)
	// test writes: a number a float64 cannot hold, stored as it is, is the subject
	require.NoError(t, d.scope().Contact().UpdateOneID(fixtures.ContactErasableID).
		SetCustomFields(map[string]any{"account": json.Number("9007199254740993")}).Exec(t.Context()))
	d.settle()

	d.started()

	fields, _ := d.contacts()[fixtures.ContactErasableID]["custom_fields"].(json.RawMessage)
	assert.Equal(t, `{"account":9007199254740993}`, string(fields))
}

func TestSiteWarehouseFeedGoesOnAfterAnErasureOfNobodysAddress(t *testing.T) {
	for name, identifier := range map[string]contacterasure.Identifier{
		"an email":     {Address: new("nobody@initech.test")},
		"a phone":      {Address: new("+14155550999")},
		"a visitor id": {VisitorID: new("vis-of-nobody")},
	} {
		t.Run(name, func(t *testing.T) {
			d := newFeedDriver(t)
			connection := d.started()
			// test writes: the Erasure of an address that no Contact has is the subject
			err := testhelper.Module[*contacterasure.UseCase](d.env).Erase(t.Context(), d.scope(),
				identifier, contacterasure.Requester{Kind: contactevents.RequestedByAPIToken, ID: 1})
			require.NoError(t, err)
			added := d.record(plain)
			d.nextLoad()

			assert.Contains(t, d.rows(), added.ID)
			d.assertInStep()
			d.assertFollowing(connection)
		})
	}
}

// The previous release recorded a removal of the Contact 0 for such an Erasure.
func TestSiteWarehouseFeedPassesOverARemovalOfNobody(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	// test writes: the removal a previous release left in the log is the subject
	require.NoError(t, d.env.Unscoped.AnalyticsRemoval.Create().SetWorkspaceID(fixtures.InitechID).
		SetKind(analyticsremovalkind.Contact).SetSubjectID(0).Exec(t.Context()))
	named := d.namesOf(fixtures.ContactErasableID)
	d.erase(fixtures.ContactErasableID)
	d.nextLoad()

	d.assertNobodyNamed(fixtures.ContactErasableID, named)
	d.assertInStep()
	d.assertFollowing(connection)
}
