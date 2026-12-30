package emailverification_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/emailverification"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
)

// ADR 0428: a new address starts out not verified, and a write that says nothing changes nothing.
func TestAfter(t *testing.T) {
	first := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	now := first.Add(time.Hour)
	standing := &emailverification.Verification{Via: emailverifiedvia.Import, VerifiedAt: first}
	verifiedNow := &emailverification.Verification{Via: emailverifiedvia.Server, VerifiedAt: now}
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
