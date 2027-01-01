package instanceactivity

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/identity/consentrecords"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/consentdecision"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// ConsentOwners are the modules that hold a User's answer and a Contact's consent.
type ConsentOwners struct {
	Records       *consentrecords.Module
	Confirmations *confirmations.Module
	Stops         *channelstop.Module
	Returns       *unsubscribes.Returns
	OptOuts       *unsubscribes.Module
}

// writtenContact is a User's Contact as just written, with the User it was written from.
type writtenContact struct {
	User    *ent.User
	Contact *ent.Contact
}

// recordConsentIn gives the Contact of in what the User currently answers on the Sign-up item marked as
// consent to the operator's mailings (ADR 0231), in tx, the bus transaction s is bound to. An answer
// counts once the User proved their address. An acceptance is a Confirmation of it, and a withdrawal
// opts it out of everything. No answer, and an item left unticked, changes nothing. An answer applied to
// an address the Contact holds is not applied again: from then on a change of address carries consent
// and opt-outs as for any Contact (ADR 0265, ADR 0274). One that reached no address of the Contact
// stays due. Every path that writes a User's Contact calls it after the write.
func (u *UseCase) recordConsentIn(ctx context.Context, tx *ent.Client, s *scoped.Scoped, in writtenContact) error {
	if in.User.EmailProvenAt == nil {
		return nil
	}
	answer, err := u.consent.Records.MailingAnswerIn(ctx, tx, in.User.ID)
	if err != nil || answer == nil {
		return err
	}
	if last := in.Contact.UserConsentAppliedAt; last != nil && !answer.DecidedAt.After(*last) {
		return nil
	}
	erased, err := workspaces.NewErasures().Erased(ctx, s)
	if err != nil || erased {
		return err
	}
	var applied bool
	switch answer.Decision {
	case consentdecision.Accepted:
		applied, err = u.acceptIn(ctx, s, in, answer)
	case consentdecision.Withdrawn:
		applied, err = u.withdrawIn(ctx, s, in, answer.DecidedAt)
	case consentdecision.Declined, consentdecision.Shown:
	}
	if err != nil || !applied {
		return err
	}
	return u.contacts.UserConsentAppliedIn(ctx, s, in.Contact.ID, answer.DecidedAt)
}

// acceptIn records the consent of answer for the User's address and reports whether it did: not while
// the Contact does not hold the address. One given in account settings also returns the address from an
// opt-out of everything.
func (u *UseCase) acceptIn(ctx context.Context, s *scoped.Scoped, in writtenContact, answer *consentrecords.Record) (bool, error) {
	address := in.User.Email
	if in.Contact.Email == nil || *in.Contact.Email != address {
		return false, nil
	}
	if answer.Source == consentdecision.AccountSettings {
		returned := unsubscribes.AccountReturn{Email: address, ContactID: in.Contact.ID, At: answer.DecidedAt}
		if err := u.consent.Returns.LiftAccountIn(ctx, s, returned); err != nil {
			return false, err
		}
	}
	source := fmt.Sprintf("Sign-up item %s (%s)", answer.Key, answer.Source)
	return true, u.consent.Confirmations.ImportIn(ctx, s, confirmations.ConfirmInput{
		Channel: channels.Email, Destination: address.String(),
		Evidence: confirmations.SignUpItemConsent(answer.Line, source, answer.DecidedAt),
	})
}

// withdrawIn opts the User's address out of everything, whoever holds it, and the Contact's own when it
// is another, and reports whether the Contact holds one.
func (u *UseCase) withdrawIn(ctx context.Context, s *scoped.Scoped, in writtenContact, decided time.Time) (bool, error) {
	addresses := []emailaddress.Address{in.User.Email}
	if own := in.Contact.Email; own != nil && *own != in.User.Email {
		addresses = append(addresses, *own)
	}
	for _, address := range addresses {
		settled, err := u.optOutSettledSince(ctx, s, address.String(), decided)
		if err != nil {
			return false, err
		}
		if settled {
			continue
		}
		if err := u.consent.Stops.EmailUnsubscribeIn(ctx, s, channelstop.HandStop{
			Destination: address.String(), Source: sendingsource.Everything(),
			Via: events.UnsubscribedByManual, At: decided,
		}); err != nil {
			return false, err
		}
	}
	return in.Contact.Email != nil, nil
}

// optOutSettledSince reports whether the withdrawal the User decided has nothing left to do at the address:
// its opt-out state was last set later, or at the same time by an opt-out that stands. A return of the same
// time settles nothing, as the refusal wins a tie (ADR 0154). A withdrawal that stays due is met on every
// later fact: recorded again after a return, it would change nothing and add a superseded entry to the
// Consent history of whoever holds the address, and over the opt-out it made, it would undo a return
// through a captured message.
func (u *UseCase) optOutSettledSince(ctx context.Context, s *scoped.Scoped, address string, decided time.Time) (bool, error) {
	stamp, err := consentstamps.New().Stamp(ctx, s, consentstamps.Everything(channels.Email, address))
	if err != nil || stamp == nil {
		return false, err
	}
	set := consentstamps.OccurredAt(stamp, consentstamps.OptOut, time.Time{})
	if !set.Equal(decided) {
		return set.After(decided), nil
	}
	return u.consent.OptOuts.OptedOutOfEverything(ctx, s, channels.Email, address)
}
