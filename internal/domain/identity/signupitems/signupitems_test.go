package signupitems_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/instance/instanceauditentries"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/signupitem"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupitems"
	"github.com/getsphericon/sphericon/internal/fixtures"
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

	_, err := m.Add(t.Context(), fixtures.StaffEnrolledID, signupitems.Input{Key: fixtures.ServiceTermsKey, Title: "Other terms", Kind: signupitemkind.Notice})

	require.ErrorIs(t, err, signupitems.ErrKeyTaken)
	added, err := env.DB.SignupItem.Query().Where(signupitem.Title("Other terms")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, added)
}

// One item stands for consent to the operator's mailings (OperatorNews in the fixtures):
// signupitem_mailings_consent refuses a second, added or marked, and the first keeps the mark.
func TestASecondMailingsConsentIsRefused(t *testing.T) {
	_, m := setup(t)

	_, added := m.Add(t.Context(), fixtures.StaffEnrolledID, signupitems.Input{Key: "events", Title: "Events", Kind: signupitemkind.OptionalConsent, MailingsConsent: true})
	_, marked := m.Update(t.Context(), fixtures.StaffEnrolledID, signupitems.UpdateInput{ID: fixtures.PartnerOffersID, MailingsConsent: new(true)})

	require.ErrorIs(t, added, signupitems.ErrMailingsTaken)
	require.ErrorIs(t, marked, signupitems.ErrMailingsTaken)
	news, err := m.Get(t.Context(), fixtures.OperatorNewsID)
	require.NoError(t, err)
	assert.True(t, news.MailingsConsent, "the first item keeps the mark")
}

// A label the item has already published under is refused by legaldocumentversion_item_id_label.
func TestPublishRefusesALabelTheItemHas(t *testing.T) {
	_, m := setup(t)

	_, err := m.Publish(t.Context(), fixtures.StaffEnrolledID, signupitems.PublishInput{ID: fixtures.DataNoticeID, Label: fixtures.DataNoticeCurrentLabel})

	require.ErrorIs(t, err, signupitems.ErrLabelTaken)
	doc, err := m.Document(t.Context(), fixtures.DataNoticeKey)
	require.NoError(t, err)
	assert.Equal(t, "We keep your address and the answers you give here.", doc.Markdown, "the published version is unchanged")
}

// The writes that read the items' positions queue behind the items' lock: two Reorders in opposite
// orders both finish instead of deadlocking, and two Adds take positions of their own.
func TestPositionWritesQueueBehindTheItemsLock(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	m := testhelper.Module[*signupitems.Module](env)
	keys := []string{"privacy", "offers"}
	// A Reorder names every item in effect: the fixture ones and the two added.
	ids := append(make([]int64, 0, 4+len(keys)), fixtures.ServiceTermsID, fixtures.OperatorNewsID, fixtures.DataNoticeID, fixtures.PartnerOffersID)
	for _, key := range keys {
		added, err := m.Add(t.Context(), fixtures.StaffEnrolledID, signupitems.Input{Key: key, Title: key, Kind: signupitemkind.Notice})
		require.NoError(t, err)
		ids = append(ids, added.ID)
	}
	reversed := slices.Clone(ids)
	slices.Reverse(reversed)

	errs := env.QueueBehindKey(t, signupitems.LockKey,
		testhelper.Writer{Name: "in order", Run: func() error { _, err := m.Reorder(t.Context(), fixtures.StaffEnrolledID, ids); return err }},
		testhelper.Writer{Name: "reversed", Run: func() error { _, err := m.Reorder(t.Context(), fixtures.StaffEnrolledID, reversed); return err }},
		testhelper.Writer{Name: "first add", Run: func() error {
			_, err := m.Add(t.Context(), fixtures.StaffEnrolledID, signupitems.Input{Key: "first", Title: "First", Kind: signupitemkind.Notice})
			return err
		}},
		testhelper.Writer{Name: "second add", Run: func() error {
			_, err := m.Add(t.Context(), fixtures.StaffEnrolledID, signupitems.Input{Key: "second", Title: "Second", Kind: signupitemkind.Notice})
			return err
		}},
	)

	for name, err := range errs {
		require.NoError(t, err, name)
	}
	after, err := m.List(t.Context())
	require.NoError(t, err)
	positions := lo.Map(after, func(i signupitems.Item, _ int) int { return i.Position })
	assert.Equal(t, lo.Uniq(positions), positions, "no two items share a position")
}

// Each change of the Sign-up items is recorded in the Instance audit log as its Staff member's,
// naming the item by its key (ADR 0070); a change that changes nothing records nothing.
func TestEveryChangeOfTheItemsIsRecordedInTheInstanceAuditLog(t *testing.T) {
	env, m := setup(t)
	ctx := t.Context()
	staff := int64(fixtures.StaffEnrolledID)

	added, err := m.Add(ctx, staff, signupitems.Input{Key: "events", Title: "Events", Kind: signupitemkind.Notice})
	require.NoError(t, err)
	_, err = m.Update(ctx, staff, signupitems.UpdateInput{ID: added.ID, Title: new("Events")})
	require.NoError(t, err, "the same title changes nothing")
	_, err = m.Update(ctx, staff, signupitems.UpdateInput{ID: added.ID, Title: new("Upcoming events")})
	require.NoError(t, err)
	reordered := []int64{added.ID, fixtures.ServiceTermsID, fixtures.OperatorNewsID, fixtures.DataNoticeID, fixtures.PartnerOffersID}
	_, err = m.Reorder(ctx, staff, reordered)
	require.NoError(t, err)
	_, err = m.Reorder(ctx, staff, reordered)
	require.NoError(t, err, "the same order changes nothing")
	_, err = m.SaveDraft(ctx, added.ID, "the text")
	require.NoError(t, err)
	_, err = m.Publish(ctx, staff, signupitems.PublishInput{ID: added.ID, Label: "v1"})
	require.NoError(t, err)
	require.NoError(t, m.Delete(ctx, staff, added.ID))

	page, err := instanceauditentries.New(env.DB).Entries(ctx, instanceauditentries.EntriesInput{Page: pagination.Params{Page: 1, PageSize: 20}})
	require.NoError(t, err)
	ours := lo.Filter(page.Items, func(e *ent.InstanceAuditEntry, _ int) bool {
		return e.Action != instanceauditentries.ActionDefaultSendCapChange // the fixtures' own entries
	})
	slices.Reverse(ours)
	got := lo.Map(ours, func(e *ent.InstanceAuditEntry, _ int) string {
		assert.Equal(t, staff, lo.FromPtr(e.StaffMemberID))
		diff, err := json.Marshal(e.Diff)
		require.NoError(t, err)
		return e.Action + " " + string(diff)
	})
	fixtureKeys := `"` + fixtures.ServiceTermsKey + `","` + fixtures.OperatorNewsKey + `","` + fixtures.DataNoticeKey + `","` + fixtures.PartnerOffersKey + `"`
	assert.Equal(t, []string{
		`instance.signup_item_add {"key":{"to":"events"},"kind":{"to":"notice"},"mailings_consent":{"to":false},"title":{"to":"Events"}}`,
		`instance.signup_item_change {"key":{"from":"events","to":"events"},"title":{"from":"Events","to":"Upcoming events"}}`,
		`instance.signup_items_reorder {"order":{"from":[` + fixtureKeys + `,"events"],"to":["events",` + fixtureKeys + `]}}`,
		`instance.legal_document_publish {"key":{"from":"events","to":"events"},"version":{"to":"v1"}}`,
		`instance.signup_item_delete {"key":{"from":"events"}}`,
	}, got)
}
