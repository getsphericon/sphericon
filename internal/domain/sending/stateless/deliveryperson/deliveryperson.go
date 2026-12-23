// Package deliveryperson is the rule of how a kept delivery names a person (ADR 0337): by the
// customer's own id, an email address or a phone number, and the digests by which an unsettled
// delivery is found from any of them.
package deliveryperson

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// Person is whom a delivery or an Erasure names, each name in its canonical form and empty when there
// is none.
type Person struct {
	SubjectID string
	Email     string
	Phone     string
}

// Named is the Person a delivery names by the texts it carries. An email that is no address and a phone
// that is no number with its country code are left out: no Contact holds one, so nobody could look it up.
func Named(subjectID, email, number string) Person {
	out := Person{SubjectID: strings.TrimSpace(subjectID)}
	if address, err := emailaddress.Parse(email); err == nil {
		out.Email = address.String()
	}
	if normalized, err := phone.Normalize(number, ""); err == nil {
		out.Phone = normalized
	}
	return out
}

// Shares reports whether the two have a name in common.
func (p Person) Shares(other Person) bool {
	return (p.SubjectID != "" && p.SubjectID == other.SubjectID) ||
		(p.Email != "" && p.Email == other.Email) ||
		(p.Phone != "" && p.Phone == other.Phone)
}

// Digests are what a delivery keeps of the Person's names while it waits or has failed: of each, the hex
// SHA-256 of the Workspace and the name, so the same name digests apart in two Workspaces.
func (p Person) Digests(workspaceID int64) []string {
	return lo.Map(lo.Compact([]string{p.SubjectID, p.Email, p.Phone}), func(name string, _ int) string {
		sum := sha256.Sum256(fmt.Appendf(nil, "%d:%s", workspaceID, name))
		return hex.EncodeToString(sum[:])
	})
}

// Fate is what an Erasure does with an operation of a delivery.
type Fate int

const (
	// Untouched is an operation of somebody else that does not name the person.
	Untouched Fate = iota
	// Dropped is an operation of the erased person.
	Dropped
	// Stripped is an operation of a Contact that stays, which names the person too: it had the address or
	// the number before.
	Stripped
)

// Operation is what one operation of a delivery says of whom it is about.
type Operation struct {
	// Names is everyone the operation names itself.
	Names []Person
	// After is the position of the Identify before it that says whose the operation is, as it names nobody
	// else itself; -1 when its own names do.
	After int
	// Recorded says the operation was recorded as the erased Contact's.
	Recorded bool
}

// Erased is whom an Erasure takes from a delivery, and the Contacts that stay among those it names.
type Erased struct {
	Person  Person
	Staying []Person
}

// Fates decides each operation of one delivery. What an operation of the person names besides them, but
// for what a Contact that stays holds, is the person's in the whole delivery: the service's id its
// Identify ties to the address names them in an Order that has no address.
func (e Erased) Fates(operations []Operation) []Fate {
	theirs := lo.Compact([]Person{e.Person})
	for {
		fates := make([]Fate, len(operations))
		tied := theirs
		for position, operation := range operations {
			switch {
			case operation.After >= 0:
				fates[position] = fates[operation.After]
			case operation.Recorded:
				fates[position] = Dropped
			default:
				fates[position] = e.fateOf(operation.Names, theirs)
			}
			if fates[position] == Dropped {
				tied = append(tied, lo.Map(operation.Names, func(name Person, _ int) Person { return name.without(e.Staying) })...)
			}
		}
		tied = lo.Uniq(lo.Compact(tied))
		if len(tied) == len(theirs) {
			return fates
		}
		theirs = tied
	}
}

// kinds are the names in the order a record finds its Contact by: the first that names one decides.
var kinds = []func(Person) string{
	func(p Person) string { return p.SubjectID },
	func(p Person) string { return p.Email },
	func(p Person) string { return p.Phone },
}

func (e Erased) fateOf(names, theirs []Person) Fate {
	for _, kind := range kinds {
		named := lo.Compact(lo.Map(names, func(name Person, _ int) string { return kind(name) }))
		held := func(by []Person) bool {
			return lo.SomeBy(by, func(person Person) bool { return lo.Contains(named, kind(person)) })
		}
		switch {
		case held(theirs):
			return Dropped
		case held(e.Staying) && lo.SomeBy(names, func(name Person) bool { return lo.SomeBy(theirs, name.Shares) }):
			return Stripped
		case held(e.Staying):
			return Untouched
		}
	}
	return Untouched
}

// without is the Person less each name one of the others has.
func (p Person) without(others []Person) Person {
	for _, other := range others {
		if p.SubjectID == other.SubjectID {
			p.SubjectID = ""
		}
		if p.Email == other.Email {
			p.Email = ""
		}
		if p.Phone == other.Phone {
			p.Phone = ""
		}
	}
	return p
}
