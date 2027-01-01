package consentrecords

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/consentanswers"
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/optionalconsents"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/consentdecision"
	"github.com/getsphericon/sphericon/internal/vocabulary/signupitemkind"
)

// ErrNotInEffect refuses a change of an item that is unknown, deleted or has no line.
var ErrNotInEffect = validation.NotFound("consentrecords: item not in effect", i18n.ErrorsOptionalConsentNotFound)

// answerTo is the User's current answer to the item key, nil with none.
func answerTo(current []Record, key string) *optionalconsents.Answer {
	r, answered := lo.Find(current, func(r Record) bool { return r.Key == key })
	if !answered {
		return nil
	}
	return &optionalconsents.Answer{
		VersionID: r.VersionID, Version: r.Version, Line: r.Line, Decision: r.Decision, DecidedAt: r.DecidedAt,
	}
}

// OptionalConsents is what account settings shows (ADR 0062): every optional consent in effect, in
// the order of the sign-up form, with the User's current answer to it. A required acceptance and a
// notice are not listed.
func (m *Module) OptionalConsents(ctx context.Context, userID int64) ([]optionalconsents.Consent, error) {
	inEffect, current, err := m.state(ctx, userID)
	if err != nil {
		return nil, err
	}
	var consents []optionalconsents.Consent
	for _, it := range inEffect {
		if it.Kind == signupitemkind.OptionalConsent {
			consents = append(consents, optionalconsents.Shown(it, answerTo(current, it.Key)))
		}
	}
	return consents, nil
}

// SetOptionalConsentInput is a change a User makes in account settings to one optional consent:
// its key, the number of the version the page showed and whether the consent is given.
type SetOptionalConsentInput struct {
	Key      string
	Version  int
	Accepted bool
}

// SetOptionalConsent gives (in.Accepted) or withdraws the User's optional consent in.Key, answered
// on in.Version (see optionalconsents.Change), recording the change with the source account
// settings, and is the consent with the User's answer after it. A change is published as
// user.optional_consent_changed in the same transaction. ErrNotInEffect for an item not in effect.
func (m *Module) SetOptionalConsent(ctx context.Context, userID int64, in SetOptionalConsentInput) (optionalconsents.Consent, error) {
	inEffect, current, err := m.state(ctx, userID)
	if err != nil {
		return optionalconsents.Consent{}, err
	}
	it, ok := lo.Find(inEffect, func(it consentanswers.Item) bool { return it.Key == in.Key })
	if !ok {
		return optionalconsents.Consent{}, ErrNotInEffect
	}
	entry, err := optionalconsents.Change(it, answerTo(current, in.Key), in.Version, in.Accepted)
	if err != nil {
		return optionalconsents.Consent{}, err
	}
	if entry != nil {
		consents := Consents{Source: consentdecision.AccountSettings, Entries: []consentanswers.Entry{*entry}}
		err := m.bus.WithinTx(ctx, func(tx *ent.Client) error {
			if err := m.Write(ctx, tx, userID, consents); err != nil {
				return err
			}
			return m.bus.PublishIn(ctx, tx, &identityevents.OptionalConsentChanged{UserID: userID})
		})
		if err != nil {
			return optionalconsents.Consent{}, err
		}
		if current, err = m.Current(ctx, userID); err != nil {
			return optionalconsents.Consent{}, err
		}
	}
	return optionalconsents.Shown(it, answerTo(current, in.Key)), nil
}

// state is the items in effect and the User's current answers.
func (m *Module) state(ctx context.Context, userID int64) ([]consentanswers.Item, []Record, error) {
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
