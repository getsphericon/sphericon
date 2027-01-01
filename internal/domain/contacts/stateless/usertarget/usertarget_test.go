package usertarget_test

import (
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/usertarget"
)

func TestChoose(t *testing.T) {
	user := usertarget.User{ID: 5, SubjectID: "user:5"}
	own := usertarget.Named{ID: 10, UserID: 5, SubjectID: "crm-1"}
	bySubject := usertarget.Named{ID: 20, SubjectID: "user:5"}
	subscriber := usertarget.Named{ID: 30, HoldsAddress: true}
	otherIdentity := usertarget.Named{ID: 40, SubjectID: "crm-2", HoldsAddress: true}
	otherUser := usertarget.Named{ID: 50, UserID: 7, SubjectID: "user:5"}
	otherUserAtAddress := usertarget.Named{ID: 60, UserID: 7, HoldsAddress: true}
	otherUserWithBoth := usertarget.Named{ID: 70, UserID: 7, SubjectID: "user:5", HoldsAddress: true}

	for name, tc := range map[string]struct {
		named []usertarget.Named
		want  usertarget.Choice
	}{
		"no Contact is named":                               {nil, usertarget.Choice{}},
		"one refers to the User":                            {[]usertarget.Named{own}, usertarget.Choice{ContactID: 10}},
		"one refers to the User, another has the subject":   {[]usertarget.Named{own, bySubject}, usertarget.Choice{ContactID: 10, LeavesSubjectID: true}},
		"one has the subject":                               {[]usertarget.Named{bySubject}, usertarget.Choice{ContactID: 20}},
		"one has the subject, another the address":          {[]usertarget.Named{bySubject, subscriber}, usertarget.Choice{ContactID: 20}},
		"one has the address alone":                         {[]usertarget.Named{subscriber}, usertarget.Choice{ContactID: 30}},
		"another identity has the address":                  {[]usertarget.Named{otherIdentity}, usertarget.Choice{LeavesAddress: true}},
		"another User's has the address":                    {[]usertarget.Named{otherUserAtAddress}, usertarget.Choice{LeavesAddress: true}},
		"another User's has the subject":                    {[]usertarget.Named{otherUser}, usertarget.Choice{LeavesSubjectID: true}},
		"another User's has the subject, one the address":   {[]usertarget.Named{otherUser, subscriber}, usertarget.Choice{ContactID: 30, LeavesSubjectID: true}},
		"another User's has the subject and the address":    {[]usertarget.Named{otherUserWithBoth}, usertarget.Choice{LeavesSubjectID: true, LeavesAddress: true}},
		"another User's has the subject, one is the User's": {[]usertarget.Named{otherUser, own}, usertarget.Choice{ContactID: 10, LeavesSubjectID: true}},
	} {
		t.Run(name, func(t *testing.T) {
			inOrder := usertarget.Choose(user, tc.named)
			assert.Equal(t, tc.want, inOrder)

			reversed := slices.Clone(tc.named)
			slices.Reverse(reversed)
			inReverse := usertarget.Choose(user, reversed)
			assert.Equal(t, tc.want, inReverse, "the order the Contacts are read in decides nothing")
		})
	}
}

// namedContacts draws what one Workspace may answer for the keys of a User's write. The table keeps a User,
// a subject_id and an address to one Contact each, and a row is read because it has one of the three.
func namedContacts(user usertarget.User) *rapid.Generator[[]usertarget.Named] {
	return rapid.Custom(func(t *rapid.T) []usertarget.Named {
		rows := rapid.SliceOfNDistinct(rapid.Custom(func(t *rapid.T) usertarget.Named {
			return usertarget.Named{
				ID:        rapid.Int64Range(1, 9).Draw(t, "id"),
				UserID:    rapid.SampledFrom([]int64{0, user.ID, user.ID + 1, user.ID + 2}).Draw(t, "user"),
				SubjectID: rapid.SampledFrom([]string{"", user.SubjectID, "crm-1", "crm-2"}).Draw(t, "subject"),
			}
		}), 0, 4, func(c usertarget.Named) int64 { return c.ID }).Draw(t, "rows")
		rows = lo.UniqBy(rows, func(c usertarget.Named) string {
			return lo.Ternary(c.UserID == 0, fmt.Sprint("none of ", c.ID), strconv.FormatInt(c.UserID, 10))
		})
		rows = lo.UniqBy(rows, func(c usertarget.Named) string { return lo.CoalesceOrEmpty(c.SubjectID, fmt.Sprint("none of ", c.ID)) })
		holder := rapid.IntRange(-1, len(rows)-1).Draw(t, "the one that holds the address")
		rows = lo.Map(rows, func(c usertarget.Named, i int) usertarget.Named { c.HoldsAddress = i == holder; return c })
		return lo.Filter(rows, func(c usertarget.Named, _ int) bool {
			return c.UserID == user.ID || c.SubjectID == user.SubjectID || c.HoldsAddress
		})
	})
}

func TestTheOrderTheContactsAreReadInDecidesNothing(t *testing.T) {
	user := usertarget.User{ID: 5, SubjectID: "user:5"}
	rapid.Check(t, func(t *rapid.T) {
		named := namedContacts(user).Draw(t, "named")
		shuffled := rapid.Permutation(named).Draw(t, "shuffled")

		choice := usertarget.Choose(user, named)
		again := usertarget.Choose(user, shuffled)

		assert.Equal(t, choice, again)
	})
}

func TestAContactThatRefersToAnotherUserIsNeverChosen(t *testing.T) {
	user := usertarget.User{ID: 5, SubjectID: "user:5"}
	rapid.Check(t, func(t *rapid.T) {
		named := namedContacts(user).Draw(t, "named")

		choice := usertarget.Choose(user, named)

		others := lo.FilterMap(named, func(c usertarget.Named, _ int) (int64, bool) {
			return c.ID, c.UserID != 0 && c.UserID != user.ID
		})
		assert.NotContains(t, others, choice.ContactID)
	})
}
