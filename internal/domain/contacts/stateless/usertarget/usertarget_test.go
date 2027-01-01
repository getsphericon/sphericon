package usertarget_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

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
