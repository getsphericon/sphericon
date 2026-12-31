// Package connectionstatus says the one status of a Connection (ADR 0327): which of what holds of it
// at once a Member is shown.
package connectionstatus

import "github.com/getsphericon/sphericon/internal/vocabulary/holdreason"

// Status is the one status of a Connection, as the APIs carry it.
type Status string

const (
	// Paused: a Member paused it, and nothing is to be done until it is lifted.
	Paused Status = "paused"
	// SettingsUnusable: the app cannot use its stored settings (ADR 0349).
	SettingsUnusable Status = "settings_unusable"
	// ProviderStopped: the provider has stopped the account.
	ProviderStopped Status = "provider_stopped"
	// ProviderRefused: the provider refuses the credentials.
	ProviderRefused Status = "provider_refused"
	// NeedsAttention: nothing holds it, and a Member should look at it.
	NeedsAttention Status = "needs_attention"
	// NeedsSetup: nothing holds it or needs attention, and its reception waits for what verifies the callbacks.
	NeedsSetup Status = "needs_setup"
	// Working: none of the above.
	Working Status = "working"
)

// Trouble is one thing wrong with one use of a Connection alone, a Data source, a Warehouse feed or its ad spend, that a Member
// should settle, as /ui carries it.
type Trouble string

const (
	// TroubleUnauthorized: the store has no authorization it can use.
	TroubleUnauthorized Trouble = "unauthorized"
	// TroubleUnsettledDelivery: a delivery failed, or is a Conflict nobody acknowledged.
	TroubleUnsettledDelivery Trouble = "unsettledDelivery"
	// TroubleUnconfirmedTopic: the provider has not confirmed a topic subscription.
	TroubleUnconfirmedTopic Trouble = "unconfirmedTopic"
	// TroubleNotOffered: the adapter no longer offers a topic or an Import stream.
	TroubleNotOffered Trouble = "notOffered"
	// TroubleWarehouseFeed: the Warehouse feed stopped, or fails for longer than a short outage. The feeds are kept
	// above the Connections, so it is no Fact of theirs (Troubled).
	TroubleWarehouseFeed Trouble = "warehouseFeed"
	// TroubleAdSpend: the ad spend is not read, or waits for a Member's choice about spend given before. It is no Fact
	// of the Connections either.
	TroubleAdSpend Trouble = "adSpend"
)

// Facts is what the status of a Connection is decided from. A quota that could not be read and a
// spent Provider limit are no part of it: sending goes on, or goes on later by itself.
type Facts struct {
	Paused bool
	// Hold is why the Connection holds every Integration through it, as providerlimit.Standing.Hold
	// orders the causes; "" for one that holds nothing.
	Hold holdreason.Reason
	// Probation and Sandbox are what the provider says of the account, Silent that it has not
	// answered it for long enough to be told.
	Probation, Sandbox, Silent bool
	// AwaitsSetup is a store whose reception is not set up yet (Store.AwaitsSetup).
	AwaitsSetup bool
	// What can be wrong with a Data source alone, one for each Trouble.
	Unauthorized, UnsettledDelivery, UnconfirmedTopic, NotOffered bool
}

// Troubles is what is wrong with a Data source alone, in the order of the constants; empty when
// nothing is. A pause or a hold hides none of them.
func (f Facts) Troubles() []Trouble {
	troubles := []Trouble{}
	if f.Unauthorized {
		troubles = append(troubles, TroubleUnauthorized)
	}
	if f.UnsettledDelivery {
		troubles = append(troubles, TroubleUnsettledDelivery)
	}
	if f.UnconfirmedTopic {
		troubles = append(troubles, TroubleUnconfirmedTopic)
	}
	if f.NotOffered {
		troubles = append(troubles, TroubleNotOffered)
	}
	return troubles
}

// Of is the status the facts give: the first of the order of the constants that holds.
func Of(f Facts) Status {
	if f.Paused {
		return Paused
	}
	switch f.Hold {
	case holdreason.SettingsUnusable:
		return SettingsUnusable
	case holdreason.ProviderStopped:
		return ProviderStopped
	case holdreason.ProviderRefused:
		return ProviderRefused
	case "",
		// A Connection holds for none of these: they are of a Workspace, a sender or one send.
		holdreason.WorkspaceSuspended, holdreason.WorkspacePendingDeletion, holdreason.StaffHold,
		holdreason.NoIntegration, holdreason.NoConnection, holdreason.UnverifiedDomain,
		holdreason.TemplateUnavailable, holdreason.HighBounces, holdreason.ContentRefused:
	}
	if f.Probation || f.Sandbox || f.Silent || len(f.Troubles()) > 0 {
		return NeedsAttention
	}
	if f.AwaitsSetup {
		return NeedsSetup
	}
	return Working
}

// Troubled is the status with one trouble more: a pause and a hold come before it.
func (s Status) Troubled() Status {
	switch s {
	case Working, NeedsSetup:
		return NeedsAttention
	case Paused, SettingsUnusable, ProviderStopped, ProviderRefused, NeedsAttention:
	}
	return s
}

// AsksForAMember reports a status that asks a Member to do something: a hold, or what needs
// attention. A pause is the Member's own doing, and a setup not done is counted apart.
func (s Status) AsksForAMember() bool {
	switch s {
	case SettingsUnusable, ProviderStopped, ProviderRefused, NeedsAttention:
		return true
	case Paused, NeedsSetup, Working:
	}
	return false
}

// Store is what decides whether the app has the authorization it needs of a Data source's account:
// what its Provider's manifest says of it, and what the Connection has saved.
type Store struct {
	// AuthorizationAvailable is whether the Provider offers a way to authorize the account now.
	AuthorizationAvailable bool
	// AccountFree is a Provider that asks nothing of an account.
	AccountFree bool
	// ManualReception is a reception the person sets up by hand at the Provider.
	ManualReception   bool
	Authorized        bool
	ReceptionVerified bool
}

// Ready reports whether the store has what it needs: its account's authorization, or, where the
// reception is set up by hand, what verifies the callbacks.
func (s Store) Ready() bool {
	if s.ManualReception {
		return s.AuthorizationAvailable && s.ReceptionVerified
	}
	return s.AuthorizationAvailable && (s.AccountFree || s.Authorized)
}

// AwaitsSetup reports a reception set up by hand that has nothing yet to verify the callbacks with.
func (s Store) AwaitsSetup() bool {
	return s.ManualReception && !s.ReceptionVerified
}

// Unauthorized reports whether the store's authorization asks for a Member. A reception that is not
// yet set up by hand leaves the store off instead.
func (s Store) Unauthorized() bool {
	return !s.ManualReception && !s.Ready()
}
