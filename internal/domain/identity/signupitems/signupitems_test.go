package signupitems_test

import (
	"slices"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/signupitem"
	"github.com/getsphericon/sphericon/ent/signupitemversion"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupitems"
	"github.com/getsphericon/sphericon/internal/domain/instance/instanceauditentries"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/signupitemkind"
)

func setup(t *testing.T) (*testhelper.TestEnv, *signupitems.Module) {
	t.Helper()
	env := testhelper.Setup(t)
	return env, testhelper.Module[*signupitems.Module](env)
}

// A key another item has, a deleted one's too, is refused by signup_items_key_key, and nothing is
// added.
func TestAddRefusesATakenKey(t *testing.T) {
	env, m := setup(t)

	_, err := m.Add(t.Context(), fixtures.StaffEnrolledID, signupitems.Input{Key: fixtures.ServiceTermsKey, Line: "Other terms", Kind: signupitemkind.Notice})

	require.ErrorIs(t, err, signupitems.ErrKeyTaken)
	added, err := env.DB.SignupItemVersion.Query().Where(signupitemversion.Line("Other terms")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, added)
}

// One item stands for consent to the operator's mailings (OperatorNews in the fixtures):
// signupitem_mailings_consent refuses a second, added or marked, and the first keeps the mark.
func TestASecondMailingsConsentIsRefused(t *testing.T) {
	_, m := setup(t)

	_, added := m.Add(t.Context(), fixtures.StaffEnrolledID, signupitems.Input{Key: "events", Line: "Events", Kind: signupitemkind.OptionalConsent, MailingsConsent: true})
	_, marked := m.Update(t.Context(), fixtures.StaffEnrolledID, signupitems.UpdateInput{ID: fixtures.PartnerOffersID, MailingsConsent: new(true)})

	require.ErrorIs(t, added, signupitems.ErrMailingsTaken)
	require.ErrorIs(t, marked, signupitems.ErrMailingsTaken)
	news, err := m.Get(t.Context(), fixtures.OperatorNewsID)
	require.NoError(t, err)
	assert.True(t, news.MailingsConsent, "the first item keeps the mark")
}

// A Consent record points at a version by its id: the version it was made on still says what the
// person accepted after the line has changed.
func TestAChangedLineIsTheNextVersionAndTheEarlierOnesStay(t *testing.T) {
	_, m := setup(t)

	changed, err := m.Update(t.Context(), fixtures.StaffEnrolledID, signupitems.UpdateInput{ID: fixtures.DataNoticeID, Line: new("  How we use your data ")})
	require.NoError(t, err)
	again, err := m.Update(t.Context(), fixtures.StaffEnrolledID, signupitems.UpdateInput{ID: fixtures.DataNoticeID, Line: new("How we use your data")})
	require.NoError(t, err)

	assert.Equal(t, 2, changed.CurrentVersion.Number)
	assert.Equal(t, 2, again.CurrentVersion.Number, "a save that changes nothing makes no version")
	versions, err := m.Versions(t.Context(), fixtures.DataNoticeID)
	require.NoError(t, err)
	lines := lo.Map(versions, func(v signupitems.Version, _ int) string { return v.Line })
	assert.Equal(t, []string{
		"How we use your data",
		"How we use your data: [details](https://example.com/privacy/2026-01-01)",
	}, lines)
}

// Each change of the Sign-up items is recorded in the Instance audit log as its Staff member's,
// naming the item by its key (ADR 0070); a change that changes nothing records nothing.
func TestEveryChangeOfTheItemsIsRecordedInTheInstanceAuditLog(t *testing.T) {
	env, m := setup(t)
	ctx := t.Context()
	staff := int64(fixtures.StaffEnrolledID)

	added, err := m.Add(ctx, staff, signupitems.Input{Key: "events", Line: "Events", Kind: signupitemkind.Notice})
	require.NoError(t, err)
	_, err = m.Update(ctx, staff, signupitems.UpdateInput{ID: added.ID, Line: new("Events")})
	require.NoError(t, err, "the same line changes nothing")
	_, err = m.Update(ctx, staff, signupitems.UpdateInput{ID: added.ID, Line: new("Upcoming events")})
	require.NoError(t, err)
	reordered := []int64{added.ID, fixtures.ServiceTermsID, fixtures.OperatorNewsID, fixtures.DataNoticeID, fixtures.PartnerOffersID}
	_, err = m.Reorder(ctx, staff, reordered)
	require.NoError(t, err)
	_, err = m.Reorder(ctx, staff, reordered)
	require.NoError(t, err, "the same order changes nothing")
	_, err = m.Update(ctx, staff, signupitems.UpdateInput{ID: fixtures.PartnerOffersID, Line: new("Offers from our partners")})
	require.NoError(t, err, "the first line of an item from before items had one")
	require.NoError(t, m.Delete(ctx, staff, added.ID))

	page, err := instanceauditentries.New(env.DB).Entries(ctx, instanceauditentries.EntriesInput{Page: pagination.Params{Page: 1, PageSize: 20}})
	require.NoError(t, err)
	ours := lo.Filter(page.Items, func(e *ent.InstanceAuditEntry, _ int) bool {
		return e.Action != instanceauditentries.ActionDefaultSendCapChange // the fixtures' own entries
	})
	slices.Reverse(ours)
	type change struct {
		action string
		diff   map[string]any
	}
	got := lo.Map(ours, func(e *ent.InstanceAuditEntry, _ int) change {
		assert.Equal(t, staff, lo.FromPtr(e.StaffMemberID))
		return change{e.Action, e.Diff}
	})
	fixtureKeys := []any{fixtures.ServiceTermsKey, fixtures.OperatorNewsKey, fixtures.DataNoticeKey, fixtures.PartnerOffersKey}
	assert.Equal(t, []change{
		{"instance.signup_item_add", map[string]any{
			signupitem.FieldKey: events.Became("events"), signupitem.FieldKind: events.Became("notice"), signupitem.FieldMailingsConsent: events.Became(false),
		}},
		{"instance.signup_item_change", map[string]any{signupitem.FieldKey: events.Change("events", "events"), signupitems.DiffVersion: events.Change(1.0, 2.0)}},
		{"instance.signup_items_reorder", map[string]any{
			signupitems.DiffOrder: events.Change(slices.Concat(fixtureKeys, []any{"events"}), slices.Concat([]any{"events"}, fixtureKeys)),
		}},
		{"instance.signup_item_change", map[string]any{
			signupitem.FieldKey: events.Change(fixtures.PartnerOffersKey, fixtures.PartnerOffersKey), signupitems.DiffVersion: events.Became(1.0),
		}},
		{"instance.signup_item_delete", map[string]any{signupitem.FieldKey: map[string]any{events.DiffFrom: "events"}}},
	}, got)
}
