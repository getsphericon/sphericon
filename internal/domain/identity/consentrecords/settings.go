package consentrecords

import (
	"context"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupitems"
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/consentanswers"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/consentdecision"
	"github.com/getsphericon/sphericon/internal/vocabulary/signupitemkind"
)

// The refusals of a change in account settings.
var (
	// ErrNotInEffect: the item is unknown, deleted or has no published version.
	ErrNotInEffect = validation.NotFound("consentrecords: item not in effect", i18n.ErrorsOptionalConsentNotFound)
	// ErrNotOptional: a required acceptance or a notice is not the User's to change.
	ErrNotOptional = validation.Refuse("consentrecords: not an optional consent", i18n.ErrorsOptionalConsentNotOptional)
	// ErrStaleVersion: the page showed a version that is no longer the current one.
	ErrStaleVersion = validation.RefuseField(fieldname.Version, "consentrecords: stale version", i18n.ErrorsOptionalConsentStale)
)

// OptionalConsent is an optional consent in effect with the User's current answer to it.
type OptionalConsent struct {
	Key   string
	Title string
	// Version is the label of the current version.
	Version string
	// Decision is the User's current answer, nil when they never answered (they signed up before
	// the item existed).
	Decision *consentdecision.Decision
	// DecidedAt is when the current answer was given, nil with no answer.
	DecidedAt *time.Time
}

// ChangeOptional decides a change the User makes in account settings to the optional consent key,
// answered on version: the Entry it records, or nil when the answer already is what the change
// asks. Giving the consent records it accepted on the current version unless it is given there
// already; withdrawing records it withdrawn when it is given (at any version), and nothing
// otherwise. ErrNotInEffect for an item not in effect, ErrNotOptional for a required acceptance or
// a notice, ErrStaleVersion for a version that is not the current one.
func ChangeOptional(inEffect []signupitems.Document, current []Record, key, version string, accepted bool) (*consentanswers.Entry, error) {
	d, ok := documentOf(inEffect, key)
	switch {
	case !ok:
		return nil, ErrNotInEffect
	case d.Kind != signupitemkind.OptionalConsent:
		return nil, ErrNotOptional
	case d.Label != version:
		return nil, ErrStaleVersion
	}
	answer, answered := recordOf(current, key)
	given := answered && answer.Decision == consentdecision.Accepted
	givenHere := given && answer.Version == d.Label
	switch {
	case accepted && !givenHere:
		return &consentanswers.Entry{VersionID: d.VersionID, Decision: consentdecision.Accepted}, nil
	case !accepted && given:
		return &consentanswers.Entry{VersionID: d.VersionID, Decision: consentdecision.Withdrawn}, nil
	}
	return nil, nil
}

func documentOf(docs []signupitems.Document, key string) (signupitems.Document, bool) {
	return lo.Find(docs, func(d signupitems.Document) bool { return d.Key == key })
}

func recordOf(records []Record, key string) (Record, bool) {
	return lo.Find(records, func(r Record) bool { return r.Key == key })
}

// OptionalConsents is what account settings shows (ADR 0062): every optional consent in effect, in
// the order of the sign-up form, with the User's current answer to it. A required acceptance and a
// notice are not listed.
func (m *Module) OptionalConsents(ctx context.Context, userID int64) ([]OptionalConsent, error) {
	inEffect, current, err := m.state(ctx, userID)
	if err != nil {
		return nil, err
	}
	var consents []OptionalConsent
	for _, d := range inEffect {
		if d.Kind == signupitemkind.OptionalConsent {
			consents = append(consents, optionalConsent(d, current))
		}
	}
	return consents, nil
}

// SetOptionalConsentInput is a change a User makes in account settings to one optional consent:
// its key, the label of the version the page showed and whether the consent is given.
type SetOptionalConsentInput struct {
	Key      string
	Version  string
	Accepted bool
}

// SetOptionalConsent gives (in.Accepted) or withdraws the User's optional consent in.Key, answered
// on in.Version (see ChangeOptional), recording the change with the source account settings, and
// is the consent with the User's answer after it.
func (m *Module) SetOptionalConsent(ctx context.Context, userID int64, in SetOptionalConsentInput) (OptionalConsent, error) {
	inEffect, current, err := m.state(ctx, userID)
	if err != nil {
		return OptionalConsent{}, err
	}
	entry, err := ChangeOptional(inEffect, current, in.Key, in.Version, in.Accepted)
	if err != nil {
		return OptionalConsent{}, err
	}
	if entry != nil {
		consents := Consents{Source: consentdecision.AccountSettings, Entries: []consentanswers.Entry{*entry}}
		err := m.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
			return m.Write(ctx, tx, userID, consents)
		})
		if err != nil {
			return OptionalConsent{}, err
		}
		if current, err = m.Current(ctx, userID); err != nil {
			return OptionalConsent{}, err
		}
	}
	d, _ := documentOf(inEffect, in.Key)
	return optionalConsent(d, current), nil
}

// state is the items in effect and the User's current answers.
func (m *Module) state(ctx context.Context, userID int64) ([]signupitems.Document, []Record, error) {
	inEffect, err := m.items.InEffect(ctx)
	if err != nil {
		return nil, nil, err
	}
	current, err := m.Current(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	return inEffect, current, nil
}

func optionalConsent(d signupitems.Document, current []Record) OptionalConsent {
	c := OptionalConsent{Key: d.Key, Title: d.Title, Version: d.Label}
	if r, ok := recordOf(current, d.Key); ok {
		c.Decision = &r.Decision
		c.DecidedAt = &r.DecidedAt
	}
	return c
}
