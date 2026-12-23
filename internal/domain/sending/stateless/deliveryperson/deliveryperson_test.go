package deliveryperson_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/deliveryperson"
)

// A digest is of the name in its canonical form and its Workspace: another case of an address and another
// writing of a number digest the same, the same address in another Workspace apart.
func TestAPersonDigestsByEachNameInItsWorkspace(t *testing.T) {
	const address = "957459442970dad84b764cbb2a1f210468a5883894847f83bc39da445747b0f8"
	const number = "44c6c44f0b21dd8d69f6346ca6a1238de2fda070547079ec3e43d5dc22d8990b"

	inOne := deliveryperson.Named("", "buyer@example.com", "+14155550107").Digests(1)
	written := deliveryperson.Named("", " Buyer@EXAMPLE.com ", "+1 415 555 0107").Digests(1)
	inTwo := deliveryperson.Named("", "buyer@example.com", "").Digests(2)

	assert.Equal(t, []string{address, number}, inOne)
	assert.Equal(t, []string{address, number}, written)
	assert.Equal(t, []string{"4a31d9db131e88c78c605639ec299fd330018f46b16c023acdf06cf36ad007ab"}, inTwo)
}

// An email that is no address and a phone that is no number name nobody anyone could look up.
func TestATextThatIsNoAddressOrNumberNamesNobody(t *testing.T) {
	person := deliveryperson.Named(" ", "not an address", "12")

	assert.Equal(t, deliveryperson.Person{}, person)
}

// Two people with no name in common are apart, two without any name included.
func TestPeopleShareOnlyANameBothHave(t *testing.T) {
	erin := deliveryperson.Person{SubjectID: "erin", Email: "erin@example.com"}

	sameEmail := erin.Shares(deliveryperson.Person{Email: "erin@example.com", Phone: "+14155550107"})
	otherKind := erin.Shares(deliveryperson.Person{SubjectID: "erin@example.com"})
	nameless := deliveryperson.Person{}.Shares(deliveryperson.Person{})

	assert.True(t, sameEmail)
	assert.False(t, otherKind)
	assert.False(t, nameless)
}

// people draws what a delivery may write of a person: real names in any case and spacing, and any text.
func people(t *rapid.T, label string) deliveryperson.Person {
	id := rapid.OneOf(rapid.SampledFrom([]string{"", "erin", " erin "}), rapid.String()).Draw(t, label+" id")
	email := rapid.OneOf(rapid.SampledFrom([]string{"", "erin@example.com", " Erin@EXAMPLE.com"}), rapid.String()).Draw(t, label+" email")
	number := rapid.OneOf(rapid.SampledFrom([]string{"", "+14155550107", "+1 415 555 0107"}), rapid.String()).Draw(t, label+" phone")
	return deliveryperson.Named(id, email, number)
}

// A Person read back from its own names is the same Person, so what an Erasure compares and what a
// delivery keeps the digest of never drift apart.
func TestNamingAPersonByItsOwnNamesChangesNothing(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		person := people(t, "person")

		again := deliveryperson.Named(person.SubjectID, person.Email, person.Phone)

		assert.Equal(t, person, again)
	})
}

// Sharing goes both ways, and everyone with a name shares it with themselves.
func TestSharingANameGoesBothWays(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		one, other := people(t, "one"), people(t, "other")
		named := one != deliveryperson.Person{}

		forth, back := one.Shares(other), other.Shares(one)
		self := one.Shares(one)

		assert.Equal(t, forth, back)
		assert.Equal(t, named, self)
	})
}

// Whatever a delivery names, no operation left as it is names the person, and none is dropped whose
// subject_id is of a Contact that stays.
func TestAnErasureLeavesNoOperationThatNamesThePerson(t *testing.T) {
	ids, emails := []string{"", "erin", "guest", "bob"}, []string{"", "erin@example.com", "old@example.com", "bob@example.com"}
	numbers := []string{"", "+14155550107", "+14155550123"}
	bob := deliveryperson.Person{SubjectID: "bob", Email: "bob@example.com", Phone: "+14155550123"}
	erased := deliveryperson.Erased{Person: deliveryperson.Person{SubjectID: "erin", Email: "erin@example.com", Phone: "+14155550107"}, Staying: []deliveryperson.Person{bob}}
	rapid.Check(t, func(t *rapid.T) {
		names := rapid.SliceOfN(rapid.Custom(func(t *rapid.T) deliveryperson.Person {
			return deliveryperson.Person{
				SubjectID: rapid.SampledFrom(ids).Draw(t, "id"), Email: rapid.SampledFrom(emails).Draw(t, "email"), Phone: rapid.SampledFrom(numbers).Draw(t, "phone"),
			}
		}), 1, 5).Draw(t, "names")
		operations := lo.Map(names, func(name deliveryperson.Person, _ int) deliveryperson.Operation {
			return deliveryperson.Operation{Names: []deliveryperson.Person{name}, After: -1}
		})

		fates := erased.Fates(operations)

		with := func(fate deliveryperson.Fate) []deliveryperson.Person {
			return lo.Filter(names, func(_ deliveryperson.Person, position int) bool { return fates[position] == fate })
		}
		missed := lo.Filter(with(deliveryperson.Untouched), func(name deliveryperson.Person, _ int) bool { return name.Shares(erased.Person) })
		lost := lo.Filter(with(deliveryperson.Dropped), func(name deliveryperson.Person, _ int) bool { return name.SubjectID == bob.SubjectID })
		assert.Empty(t, missed)
		assert.Empty(t, lost)
	})
}
