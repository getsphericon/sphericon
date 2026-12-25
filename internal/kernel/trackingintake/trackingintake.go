// Package trackingintake carries the facts observed while processing one diagnostic request.
package trackingintake

import "context"

type Item struct {
	ContactID     int64
	Duplicate     bool
	IgnoredReason string
	Committed     bool
	// RefusedReason is why Live events says an item of a batch was refused.
	RefusedReason string
	// Note is what Live Events says of the item beyond its outcome: it was stored with a warning.
	Note string
}

// Verification is how a call's identity token fared: unchecked, accepted or refused.
type Verification string

const (
	VerificationUnverified Verification = "unverified"
	VerificationPassed     Verification = "verified"
	VerificationFailed     Verification = "failed"
)

type Observation struct {
	Items        []Item
	Verification Verification
}

type observationKey struct{}
type itemKey struct{}

func Observe(ctx context.Context, size int) (context.Context, *Observation) {
	o := &Observation{Items: make([]Item, size), Verification: VerificationUnverified}
	return context.WithValue(ctx, observationKey{}, o), o
}

func At(ctx context.Context, i int) context.Context {
	if _, ok := ctx.Value(observationKey{}).(*Observation); !ok {
		return ctx
	}
	return context.WithValue(ctx, itemKey{}, i)
}

func item(ctx context.Context) *Item {
	o, ok := ctx.Value(observationKey{}).(*Observation)
	i, indexed := ctx.Value(itemKey{}).(int)
	if !ok || !indexed || i < 0 || i >= len(o.Items) {
		return nil
	}
	return &o.Items[i]
}

func Duplicate(ctx context.Context) {
	if it := item(ctx); it != nil {
		it.Duplicate = true
	}
}
func Ignore(ctx context.Context, reason string) {
	if it := item(ctx); it != nil {
		it.IgnoredReason = reason
	}
}

// Refused records why the item was refused, when the call refuses its items one by one.
func Refused(ctx context.Context, reason string) {
	if it := item(ctx); it != nil {
		it.RefusedReason = reason
	}
}
func Committed(ctx context.Context) {
	if it := item(ctx); it != nil {
		it.Committed = true
	}
}
func Verified(ctx context.Context, success bool) {
	if o, ok := ctx.Value(observationKey{}).(*Observation); ok {
		o.Verification = VerificationFailed
		if success {
			o.Verification = VerificationPassed
		}
	}
}

func Attribute(ctx context.Context, id int64) {
	if it := item(ctx); it != nil {
		it.ContactID = id
	}
}

// Note records what Live Events says of the item beyond its outcome, when it was stored with a warning.
func Note(ctx context.Context, text string) {
	if it := item(ctx); it != nil {
		it.Note = text
	}
}
