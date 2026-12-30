package eventsourceintake

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/businessfacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/kernel/batch"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/trackingintake"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
)

// identify creates or fills the Contact its alias keys name (ADR 0236): the `userId` as the Subject
// ID, `traits.email` and `traits.phone`. It is a claim (ADR 0171) unless the Event source is declared
// server-only (ADR 0236): a Contact that exists then gains no alias key and only the attributes and
// Custom fields it has no value of, while one it creates has everything but a Verified address and is created via
// `event_source`. Through a server-only Event source it is proven, as the external API's upsert is:
// it overwrites core attributes, replaces the email and phone of the Contact its userId finds (ADR
// 0265) and hands over no Binding, and its `emailVerified` trait says whether the address is verified
// (ADR 0428). A trait of a Custom field the Workspace has not defined declares
// it only through a server-only Event source, as the API does (ADR 0258); otherwise it is dropped,
// as on the tracker. The address passes the mail-domain check of the Contact intake (ADR 0117) as
// the batch upsert does, except that an address at a domain without mail is dropped and the Contact
// written without it: a platform drops a 4xx for good. A `phone` trait that is not text is left out
// too, and Live Events names the phone; a text that is no phone refuses the Identify (ADR 0072).
//
// A message with both a userId and an anonymousId also binds the Event source's Visitor of that id
// to the Contact and stitches its anonymous Events onto it, in the transaction of the upsert: a
// claim leaves a Visitor of another Contact with that Contact, and a proven identify moves it.
func (u *Messages) identify(ctx context.Context, s *ent.Scoped, in Input) (Result, error) {
	m := in.Message
	seen, err := u.sources.Identified(ctx, s, in.SourceInput.ID, m.MessageID)
	if err != nil {
		return Result{}, err
	}
	if seen {
		if err := u.checkAdmission(ctx, s, in); err != nil {
			return Result{}, err
		}
		trackingintake.Duplicate(ctx)
		return Result{Outcome: Stored}, nil
	}
	email, phone := traitText(m.Traits, "email"), traitText(m.Traits, "phone")
	if m.UserID == "" && email == nil && phone == nil {
		return Result{}, eventintake.Reject(i18n.Msg(i18n.ErrorsIdentifyNeedsIdentity, nil))
	}
	// What a server-only source says of the address is about the one the message names, else the one
	// the Contact holds: an email trait that is no text names one nobody can read.
	verified, notBoolean := contacts.EmailVerifiedTrait(m.Traits)
	if email == nil && m.Traits["email"] != nil && m.Traits["email"] != "" {
		verified = patch.Keep[emailverifiedvia.Via]()
	}
	asserted, err := u.contacts.WithReachableEmail(ctx, s, contacts.UpsertInput{
		SubjectID: lo.EmptyableToPtr(m.UserID),
		Email:     email,
		Phone:     phone,
		Traits:    m.Traits,
		// A claim's is dropped by the upsert (ADR 0428).
		EmailVerified:                verified,
		SkipsUnaddressedVerification: true,
		// The only phone an Identify reads is the trait, so it has no other of its own.
		PhoneNotText: businessfacts.PhoneNotText(nil, m.Traits["phone"]),
	})
	if err != nil {
		return Result{}, err
	}
	var reason string
	txCtx, cancel := batch.Commit(ctx)
	defer cancel()
	err = u.bus.WithinScopedTx(txCtx, s, func(ts *ent.Scoped) error {
		current, err := u.sources.AdmitIn(ctx, ts, in.SourceInput.ID, in.KeyID)
		if err != nil {
			return err
		}
		proven := eventsources.ServerOnly(current)
		// A proven Identify may replace an address, except one another Contact already holds.
		asserted = asserted.Proven(proven)
		asserted.ServerOnly = proven
		claimed, err := u.sources.ClaimIdentifyIn(ctx, ts, in.SourceInput.ID, m.MessageID)
		if err != nil {
			return err
		}
		if !claimed {
			trackingintake.Duplicate(ctx)
			return nil
		}
		res, err := u.contacts.UpsertIn(ctx, ts, createdvia.EventSource, asserted)
		if err != nil {
			return err
		}
		// A claim's trait is ignored whatever it holds.
		if proven && notBoolean != nil {
			res.DroppedTraits = append(res.DroppedTraits, *notBoolean)
		}
		reason = res.LiveNote()
		trackingintake.Attribute(trackingintake.At(ctx, 0), res.Contact.ID)
		// Counted as stored once the transaction committed (ADR 0260).
		intakemetrics.WrittenIn(ctx, ts)
		if m.UserID == "" || m.AnonymousID == "" {
			return nil
		}
		// An Event source's Visitor has no Bindings on a Channel, so a proven bind has nothing to hand over.
		_, err = u.visitors.BindIn(ctx, ts, visitors.BindInput{
			Visitor: visitors.Ref{EventSourceID: &in.SourceInput.EventSourceID, VisitorID: m.AnonymousID}, ContactID: res.Contact.ID, Claimed: !proven,
		})
		return err
	})
	if err != nil {
		return Result{}, err
	}
	return Result{Outcome: Stored, Reason: reason}, nil
}

// traitText is the trait named key when it is a text, nil otherwise.
func traitText(traits map[string]any, key string) *string {
	text, _ := traits[key].(string)
	return lo.EmptyableToPtr(text)
}
