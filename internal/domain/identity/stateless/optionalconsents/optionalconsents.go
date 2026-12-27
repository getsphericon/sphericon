// Package optionalconsents holds what account settings shows and changes of an optional consent
// (ADR 0062, ADR 0407): which version of its line the User sees, and which Consent record a change
// makes. It is a stateless package (ADR 0312): the consentrecords module gathers the items in effect
// and the User's answers, and writes the entry.
package optionalconsents

import (
	"time"

	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/consentanswers"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/consentdecision"
	"github.com/getsphericon/sphericon/internal/vocabulary/signupitemkind"
)

// The refusals of a change in account settings.
var (
	// ErrNotOptional: a required acceptance or a notice is not the User's to change.
	ErrNotOptional = validation.Refuse("optionalconsents: not an optional consent", i18n.ErrorsOptionalConsentNotOptional)
	// ErrStaleVersion: the page showed a version that is not the one the User sees now.
	ErrStaleVersion = validation.RefuseField(fieldname.Version, "optionalconsents: stale version", i18n.ErrorsOptionalConsentStale)
)

// Consent is an optional consent in effect with the User's current answer to it, at the version the
// User sees: the one they accepted while the consent stands, the current one otherwise.
type Consent struct {
	Key string
	// Line and Version are the words the User sees and the number of their version.
	Line    string
	Version int
	// Decision is the User's current answer, nil when they never answered (they signed up before
	// the item existed).
	Decision *consentdecision.Decision
	// DecidedAt is when the current answer was given, nil with no answer.
	DecidedAt *time.Time
}

// Answer is the User's current answer to an item: the decision, when it was given and the version it
// was given on.
type Answer struct {
	VersionID int64
	Version   int
	Line      string
	Decision  consentdecision.Decision
	DecidedAt time.Time
}

// stands reports whether the answer is a consent that stands: given and not withdrawn since.
func (a *Answer) stands() bool { return a != nil && a.Decision == consentdecision.Accepted }

// Shown is the consent item as the User sees it, with answer their current one, nil with none.
func Shown(item consentanswers.Item, answer *Answer) Consent {
	c := Consent{Key: item.Key, Line: item.Line, Version: item.Version}
	if answer.stands() {
		c.Line, c.Version = answer.Line, answer.Version
	}
	if answer != nil {
		c.Decision, c.DecidedAt = &answer.Decision, &answer.DecidedAt
	}
	return c
}

// Change decides a change the User makes to the consent item, answered on version, with answer their
// current one (nil with none): the Entry it records, or nil when the answer already is what the
// change asks. Giving the consent records the current version accepted, unless it is given there
// already. Withdrawing one that stands records withdrawn on the version the User accepted, the words
// they take back; one that does not stand has nothing to withdraw. ErrNotOptional for a required
// acceptance or a notice, ErrStaleVersion for a version that is not the one the change is made on.
func Change(item consentanswers.Item, answer *Answer, version int, accepted bool) (*consentanswers.Entry, error) {
	if item.Kind != signupitemkind.OptionalConsent {
		return nil, ErrNotOptional
	}
	if !accepted && answer.stands() {
		if version != answer.Version {
			return nil, ErrStaleVersion
		}
		return &consentanswers.Entry{VersionID: answer.VersionID, Decision: consentdecision.Withdrawn}, nil
	}
	if version != item.Version {
		return nil, ErrStaleVersion
	}
	if accepted && (!answer.stands() || answer.Version != item.Version) {
		return &consentanswers.Entry{VersionID: item.VersionID, Decision: consentdecision.Accepted}, nil
	}
	return nil, nil
}
