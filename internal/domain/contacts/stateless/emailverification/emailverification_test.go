package emailverification_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/emailverification"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
)

// ADR 0428: a new address starts out not verified, and a write that says nothing changes nothing.
func TestAfter(t *testing.T) {
	first := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	now := first.Add(time.Hour)
	standing := &emailverification.Verification{Via: emailverifiedvia.Import, VerifiedAt: first}
	serverFirst := &emailverification.Verification{Via: emailverifiedvia.Server, VerifiedAt: first}
	verifiedNow := &emailverification.Verification{Via: emailverifiedvia.Server, VerifiedAt: now}
	byConnection := &emailverification.Verification{Via: emailverifiedvia.Connection, VerifiedAt: first}
	provenNow := &emailverification.Verification{Via: emailverifiedvia.Person, VerifiedAt: now}
	importedNow := &emailverification.Verification{Via: emailverifiedvia.Import, VerifiedAt: now}
	proves := patch.Set(emailverifiedvia.Person)
	imports := patch.Set(emailverifiedvia.Import)
	vouches := patch.Set(emailverifiedvia.Connection)
	verifies := patch.Set(emailverifiedvia.Server)
	takesBack := patch.Clear[emailverifiedvia.Via]()
	silent := patch.Keep[emailverifiedvia.Via]()
	cases := []struct {
		name       string
		standing   *emailverification.Verification
		newAddress bool
		said       patch.Field[emailverifiedvia.Via]
		want       *emailverification.Verification
	}{
		{"an unverified address nobody speaks of", nil, false, silent, nil},
		{"an unverified address is verified", nil, false, verifies, verifiedNow},
		{"an unverified address is taken back", nil, false, takesBack, nil},
		{"a verified address nobody speaks of", standing, false, silent, standing},
		{"a verified address is verified again", standing, false, verifies, standing},
		{"a verified address is taken back", standing, false, takesBack, nil},
		{"a connection's word gives way to the server's", byConnection, false, verifies, verifiedNow},
		{"a connection's word gives way to the person's", byConnection, false, proves, provenNow},
		{"a connection's word gives way to an import's", byConnection, false, imports, importedNow},
		{"a connection vouches again", byConnection, false, vouches, byConnection},
		{"a connection vouches for an address the server verified", serverFirst, false, vouches, serverFirst},
		{"the person confirms an address the server verified", serverFirst, false, proves, serverFirst},
		{"a new address nobody speaks of", standing, true, silent, nil},
		{"a new address is verified by the same write", standing, true, verifies, verifiedNow},
		{"a new address is taken back", standing, true, takesBack, nil},
		{"the first address is verified by the same write", nil, true, verifies, verifiedNow},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := emailverification.After(c.standing, emailverification.Write{NewAddress: c.newAddress, Said: c.said, At: now})
			assert.Equal(t, c.want, got)
		})
	}
}

// ADR 0428: an address becomes verified when it was not before, or when it is new and verified by
// the same write. A stronger proof of a verified address makes none.
func TestBecameVerified(t *testing.T) {
	first := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	byConnection := &emailverification.Verification{Via: emailverifiedvia.Connection, VerifiedAt: first}
	byServer := &emailverification.Verification{Via: emailverifiedvia.Server, VerifiedAt: first.Add(time.Hour)}
	captured := &emailverification.Verification{Via: emailverifiedvia.Person, VerifiedAt: first, Captured: true}
	cases := []struct {
		name       string
		standing   *emailverification.Verification
		after      *emailverification.Verification
		newAddress bool
		want       bool
	}{
		{"an unverified address stays so", nil, nil, false, false},
		{"an unverified address is verified", nil, byServer, false, true},
		{"a verified address is taken back", byServer, nil, false, false},
		{"a verified address stays so", byServer, byServer, false, false},
		{"a connection's word gives way to a stronger proof", byConnection, byServer, false, false},
		{"a new address nobody verified", byServer, nil, true, false},
		{"a new address verified by the same write", byServer, byServer, true, true},
		{"the first address verified by the same write", nil, byServer, true, true},
		{"a captured click on an unverified address", nil, captured, false, false},
		{"a captured click again", captured, captured, false, false},
		{"a real proof takes a captured one's place", captured, byServer, false, true},
		{"a captured proof is taken back", captured, nil, false, false},
		{"a new address after a captured one", captured, byServer, true, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := emailverification.Became(c.standing, c.after, c.newAddress)
			assert.Equal(t, c.want, got)
		})
	}
}

// ADR 0058, 0428: a click in a Captured message verifies only where nothing does, and every proof that
// is not captured takes its place.
func TestAfterACapturedClick(t *testing.T) {
	first := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	now := first.Add(time.Hour)
	verified := func(via emailverifiedvia.Via, at time.Time, captured bool) *emailverification.Verification {
		return &emailverification.Verification{Via: via, VerifiedAt: at, Captured: captured}
	}
	click := patch.Set(emailverifiedvia.Person)
	standing := verified(emailverifiedvia.Person, first, true)
	cases := []struct {
		name     string
		standing *emailverification.Verification
		write    emailverification.Write
		want     *emailverification.Verification
	}{
		{"on an unverified address", nil, emailverification.Write{Said: click, Captured: true}, verified(emailverifiedvia.Person, now, true)},
		{"on one the person verified", verified(emailverifiedvia.Person, first, false), emailverification.Write{Said: click, Captured: true}, verified(emailverifiedvia.Person, first, false)},
		{"on one a connection vouched for", verified(emailverifiedvia.Connection, first, false), emailverification.Write{Said: click, Captured: true}, verified(emailverifiedvia.Connection, first, false)},
		{"again", standing, emailverification.Write{Said: click, Captured: true}, standing},
		{"then a delivered one", standing, emailverification.Write{Said: click}, verified(emailverifiedvia.Person, now, false)},
		{"then the server's word", standing, emailverification.Write{Said: patch.Set(emailverifiedvia.Server)}, verified(emailverifiedvia.Server, now, false)},
		{"then a connection's word", standing, emailverification.Write{Said: patch.Set(emailverifiedvia.Connection)}, verified(emailverifiedvia.Connection, now, false)},
		{"then a write that says nothing", standing, emailverification.Write{}, standing},
		{"then taken back", standing, emailverification.Write{Said: patch.Clear[emailverifiedvia.Via]()}, nil},
		{"then a new address", standing, emailverification.Write{NewAddress: true}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.write.At = now
			got := emailverification.After(c.standing, c.write)
			assert.Equal(t, c.want, got)
		})
	}
}

func TestCountsFor(t *testing.T) {
	delivered, captured := &emailverification.Verification{}, &emailverification.Verification{Captured: true}
	var none *emailverification.Verification

	assert.True(t, delivered.CountsFor(false))
	assert.True(t, delivered.CountsFor(true))
	assert.False(t, captured.CountsFor(false))
	assert.True(t, captured.CountsFor(true))
	assert.False(t, none.CountsFor(false))
	assert.False(t, none.CountsFor(true))
}

// Any standing fact of an address, none included, verified before drawnAt.
func standingFact() *rapid.Generator[*emailverification.Verification] {
	return rapid.Custom(func(t *rapid.T) *emailverification.Verification {
		return rapid.Ptr(rapid.Custom(func(t *rapid.T) emailverification.Verification {
			return emailverification.Verification{
				Via:        anyVia().Draw(t, "via"),
				VerifiedAt: drawnAt.Add(-time.Duration(rapid.Int64Range(1, 1<<40).Draw(t, "age"))),
				Captured:   rapid.Bool().Draw(t, "captured"),
			}
		}), true).Draw(t, "fact")
	})
}

var drawnAt = time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)

func anyVia() *rapid.Generator[emailverifiedvia.Via] {
	return rapid.SampledFrom([]emailverifiedvia.Via{
		emailverifiedvia.Person, emailverifiedvia.Server, emailverifiedvia.Import, emailverifiedvia.Connection,
	})
}

// Any write of a Contact, made at drawnAt.
func anyWrite() *rapid.Generator[emailverification.Write] {
	return rapid.Custom(func(t *rapid.T) emailverification.Write {
		said := rapid.OneOf(
			rapid.Just(patch.Keep[emailverifiedvia.Via]()),
			rapid.Just(patch.Clear[emailverifiedvia.Via]()),
			rapid.Map(anyVia(), patch.Set[emailverifiedvia.Via]),
		).Draw(t, "said")
		return emailverification.Write{
			NewAddress: rapid.Bool().Draw(t, "newAddress"), Said: said, Captured: rapid.Bool().Draw(t, "captured"), At: drawnAt,
		}
	})
}

func TestAfterIsIdempotent(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		standing, write := standingFact().Draw(t, "standing"), anyWrite().Draw(t, "write")

		once := emailverification.After(standing, write)
		twice := emailverification.After(once, write)

		assert.Equal(t, once, twice)
	})
}

// ADR 0058: a captured click replaces no proof of the address, and makes no Verified address.
func TestACapturedClickReplacesNothingAndVerifiesNobody(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		standing := standingFact().Filter(func(v *emailverification.Verification) bool { return v != nil }).Draw(t, "standing")
		click := emailverification.Write{Said: patch.Set(anyVia().Draw(t, "via")), Captured: true, At: drawnAt}

		newAddress := rapid.Bool().Draw(t, "newAddress")

		onStanding, onNone := emailverification.After(standing, click), emailverification.After(nil, click)
		made := emailverification.Became(nil, onNone, newAddress)

		assert.Equal(t, standing, onStanding)
		assert.False(t, made)
	})
}

// ADR 0428: an address rests on the Connection somebody vouched for, until another proof replaces its word.
func TestAfterNamesTheConnectionItRestsOn(t *testing.T) {
	first := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	now := first.Add(time.Hour)
	const one, other = int64(1), int64(2)
	byOne := &emailverification.Verification{Via: emailverifiedvia.Connection, ConnectionID: one, VerifiedAt: first}
	vouches := patch.Set(emailverifiedvia.Connection)
	cases := []struct {
		name     string
		standing *emailverification.Verification
		write    emailverification.Write
		want     *emailverification.Verification
	}{
		{"an unverified address", nil, emailverification.Write{Said: vouches, ConnectionID: one, At: now},
			&emailverification.Verification{Via: emailverifiedvia.Connection, ConnectionID: one, VerifiedAt: now}},
		{"an address another Connection is vouched for", byOne, emailverification.Write{Said: vouches, ConnectionID: other, At: now}, byOne},
		{"the server says the same", byOne, emailverification.Write{Said: patch.Set(emailverifiedvia.Server), At: now},
			&emailverification.Verification{Via: emailverifiedvia.Server, VerifiedAt: now}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { assert.Equal(t, c.want, emailverification.After(c.standing, c.write)) })
	}
}

// ADR 0428: a word taken back leaves what rests on another proof, and what another Connection vouches for.
func TestWithdrawn(t *testing.T) {
	first := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	const one, other = int64(1), int64(2)
	byOne := &emailverification.Verification{Via: emailverifiedvia.Connection, ConnectionID: one, VerifiedAt: first}
	byOther := &emailverification.Verification{Via: emailverifiedvia.Connection, ConnectionID: other, VerifiedAt: first}
	byServer := &emailverification.Verification{Via: emailverifiedvia.Server, VerifiedAt: first}
	cases := []struct {
		name     string
		standing *emailverification.Verification
		other    int64
		want     *emailverification.Verification
	}{
		{"an unverified address", nil, 0, nil},
		{"an address on this word alone", byOne, 0, nil},
		{"an address another Connection is vouched for too", byOne, other, byOther},
		{"an address on another Connection's word", byOther, 0, byOther},
		{"an address the server verified", byServer, 0, byServer},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { assert.Equal(t, c.want, emailverification.Withdrawn(c.standing, one, c.other)) })
	}
}

// ADR 0428: a write is told that it left an address not verified only of an address new to the
// Contact, and a click in a Captured message verifies none.
func TestLeavesUnverified(t *testing.T) {
	delivered, captured := &emailverification.Verification{}, &emailverification.Verification{Captured: true}

	assert.True(t, emailverification.LeavesUnverified(nil, true))
	assert.True(t, emailverification.LeavesUnverified(captured, true))
	assert.False(t, emailverification.LeavesUnverified(delivered, true))
	assert.False(t, emailverification.LeavesUnverified(nil, false))
}
