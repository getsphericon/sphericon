package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/usecase/contactmerge"
)

// activityContactOfEvents is the Contact of each Event of the Instance activity, oldest first.
func activityContactOfEvents(t *testing.T, env *testhelper.TestEnv) []int64 {
	t.Helper()
	recorded, err := env.Unscoped.Event.Query().
		Where(event.WorkspaceID(fixtures.ActivityDestinationID), event.ActionHasPrefix("instance_activity.")).
		Order(ent.Asc(event.FieldID)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(recorded, func(e *ent.Event, _ int) int64 { return lo.FromPtr(e.ContactID) })
}

// Avery's Contact and the one another service holds under an id of its own.
func TestAUsersContactMergesWithAnOrdinaryOne(t *testing.T) {
	const users, ordinary = int64(fixtures.ContactActivityAveryID), int64(fixtures.ContactActivityCrmHeldID)
	usersOwn := userSubjectID(fixtures.ActivityAveryID)
	for _, tc := range []struct {
		name          string
		kept, other   int64
		takeSubjectID bool
		// subjectID is the one the Contact that stays is left with.
		subjectID string
	}{
		{name: "the User's Contact stays", kept: users, other: ordinary, subjectID: usersOwn},
		{name: "the User's Contact stays with the other's subject id", kept: users, other: ordinary, takeSubjectID: true, subjectID: "crm-7"},
		{name: "the ordinary Contact stays", kept: ordinary, other: users, subjectID: "crm-7"},
		{name: "the ordinary Contact stays with the User's subject id", kept: ordinary, other: users, takeSubjectID: true, subjectID: usersOwn},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			member := env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail)
			recordFactOf(t, env, fixtures.ActivityAveryID)
			form := &siteapi.SiteContactMergeInput{
				Choice: siteapi.SiteContactMergeChoice{OtherID: eid(tc.other), TakeSubjectID: tc.takeSubjectID},
				Token: mergeToken(t, env, fixtures.ActivityDestinationID, tc.kept,
					contactmerge.Choice{OtherID: tc.other, TakeSubjectID: tc.takeSubjectID}),
			}

			err := member.SiteContactMergesCreate(t.Context(), form,
				siteapi.SiteContactMergesCreateParams{WorkspaceID: eid(fixtures.ActivityDestinationID), ContactID: eid(tc.kept)})

			require.NoError(t, err)
			recordFactOf(t, env, fixtures.ActivityAveryID)
			moved := activityContactOfEvents(t, env)
			assert.Equal(t, []int64{tc.kept, tc.kept}, moved, "the earlier fact moves, and the next one joins it")
			merged := userContact(t, env, fixtures.ActivityDestinationID, fixtures.ActivityAveryID)
			assert.Equal(t, tc.kept, merged.ID)
			assert.Equal(t, new(tc.subjectID), merged.SubjectID)

			err = env.Bus.WithinTx(t.Context(), func(tx *ent.Client) error {
				// test writes: the Erasure of the User's deletion is what the kept Contact is under test for
				return testhelper.Module[*contacterasure.UseCase](env).EraseOfUsersIn(t.Context(), tx, fixtures.ActivityAveryID)
			})
			require.NoError(t, err)
			contacts := contactsOfUser(t, env, fixtures.ActivityAveryID)
			assert.Empty(t, contacts)
			left := activityContactOfEvents(t, env)
			assert.Empty(t, left)
		})
	}
}

func TestTwoContactsOfTwoUsersAreNotMerged(t *testing.T) {
	text := i18n.TIn(i18n.English, i18n.ErrorsContactMergeUsers, nil)
	choice := siteapi.SiteContactMergeChoice{OtherID: eid(fixtures.ContactActivityPerryID)}

	for name, ask := range map[string]func(*testing.T, *siteapi.Client) error{
		"in the preview": func(t *testing.T, member *siteapi.Client) error {
			t.Helper()
			_, err := member.SiteContactMergesPreview(t.Context(), &choice,
				siteapi.SiteContactMergesPreviewParams{WorkspaceID: eid(fixtures.ActivityDestinationID), ContactID: eid(fixtures.ContactActivityAveryID)})
			return err
		},
		"in the merge": func(t *testing.T, member *siteapi.Client) error {
			t.Helper()
			// test writes: the refused merge is the operation under test
			return member.SiteContactMergesCreate(t.Context(), &siteapi.SiteContactMergeInput{Choice: choice, Token: "unpreviewable"},
				siteapi.SiteContactMergesCreateParams{WorkspaceID: eid(fixtures.ActivityDestinationID), ContactID: eid(fixtures.ContactActivityAveryID)})
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			member := env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail)
			first := storedContact(t, env, fixtures.ContactActivityAveryID)
			second := storedContact(t, env, fixtures.ContactActivityPerryID)

			err := ask(t, member)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, text, testhelper.SiteMessage(refusal))
			afterFirst := storedContact(t, env, fixtures.ContactActivityAveryID)
			assert.Equal(t, first.String(), afterFirst.String())
			afterSecond := storedContact(t, env, fixtures.ContactActivityPerryID)
			assert.Equal(t, second.String(), afterSecond.String())
		})
	}
}
