// Package usertarget decides which Contact the write of one of the Instance's Users goes to (ADR 0231). It is
// a stateless package: the contacts module finds the Contacts the write's keys name and applies the choice.
package usertarget

import "github.com/samber/lo"

// User is the User of the write, with the subject_id that stands for them.
type User struct {
	ID        int64
	SubjectID string
}

// Named is a Contact of the Workspace that refers to the User or holds a key of the write.
type Named struct {
	ID int64
	// UserID is the User the Contact refers to, 0 for none, and SubjectID its own, "" for none.
	UserID    int64
	SubjectID string
	// HoldsAddress says the Contact holds the address of the write.
	HoldsAddress bool
}

// Choice is the Contact the write goes to, 0 for a new one, and the keys it leaves to the Contacts
// that hold them.
type Choice struct {
	ContactID       int64
	LeavesSubjectID bool
	LeavesAddress   bool
}

// Choose is the Contact that refers to the User, else the one with their subject_id, else the one that
// holds the address and no identity of its own. One that refers to another User is never chosen and
// keeps its keys: a Member may have given it this User's subject_id.
func Choose(user User, named []Named) Choice {
	holder, held := lo.Find(named, func(c Named) bool { return c.SubjectID == user.SubjectID })
	own, refers := lo.Find(named, func(c Named) bool { return c.UserID == user.ID })
	switch {
	case refers:
		return Choice{ContactID: own.ID, LeavesSubjectID: held && holder.ID != own.ID}
	case held && holder.UserID == 0:
		return Choice{ContactID: holder.ID}
	}
	choice := Choice{LeavesSubjectID: held}
	byAddress, taken := lo.Find(named, func(c Named) bool { return c.HoldsAddress })
	switch {
	case !taken:
	case byAddress.UserID == 0 && byAddress.SubjectID == "":
		choice.ContactID = byAddress.ID
	default:
		choice.LeavesAddress = true
	}
	return choice
}
