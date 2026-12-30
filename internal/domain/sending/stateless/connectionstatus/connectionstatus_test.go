package connectionstatus_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/connectionstatus"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

func TestTheFirstThatHoldsIsTheStatusOfAConnection(t *testing.T) {
	// What can hold of a Connection, by the status each alone gives, in the order of the rule. The
	// three holds exclude each other here: providerlimit.Standing hands over the first of its own.
	type fact struct {
		name string
		set  func(*connectionstatus.Facts)
		want connectionstatus.Status
	}
	hold := func(reason holdreason.Reason) func(*connectionstatus.Facts) {
		return func(f *connectionstatus.Facts) { f.Hold = reason }
	}
	facts := []fact{
		{"paused", func(f *connectionstatus.Facts) { f.Paused = true }, connectionstatus.Paused},
		{"settings unusable", hold(holdreason.SettingsUnusable), connectionstatus.SettingsUnusable},
		{"provider stopped", hold(holdreason.ProviderStopped), connectionstatus.ProviderStopped},
		{"provider refused", hold(holdreason.ProviderRefused), connectionstatus.ProviderRefused},
		{"probation", func(f *connectionstatus.Facts) { f.Probation = true }, connectionstatus.NeedsAttention},
		{"sandbox", func(f *connectionstatus.Facts) { f.Sandbox = true }, connectionstatus.NeedsAttention},
		{"silent provider", func(f *connectionstatus.Facts) { f.Silent = true }, connectionstatus.NeedsAttention},
		{"no authorization", func(f *connectionstatus.Facts) { f.Unauthorized = true }, connectionstatus.NeedsAttention},
		{"unsettled delivery", func(f *connectionstatus.Facts) { f.UnsettledDelivery = true }, connectionstatus.NeedsAttention},
		{"unconfirmed topic", func(f *connectionstatus.Facts) { f.UnconfirmedTopic = true }, connectionstatus.NeedsAttention},
		{"no longer offered", func(f *connectionstatus.Facts) { f.NotOffered = true }, connectionstatus.NeedsAttention},
		{"setup not done", func(f *connectionstatus.Facts) { f.AwaitsSetup = true }, connectionstatus.NeedsSetup},
	}

	assert.Equal(t, connectionstatus.Working, connectionstatus.Of(connectionstatus.Facts{}))
	for i, first := range facts {
		var alone connectionstatus.Facts
		first.set(&alone)
		assert.Equal(t, first.want, connectionstatus.Of(alone), first.name)
		for _, second := range facts[i+1:] {
			var both connectionstatus.Facts
			second.set(&both)
			first.set(&both) // set last, so that of two holds the first of the order stands.
			assert.Equal(t, first.want, connectionstatus.Of(both), "%s and %s", first.name, second.name)
		}
	}
}

// Every trouble of a Data source is named, several at once in one order, and a pause or a hold that
// takes the status hides none.
func TestTheTroublesOfADataSourceAreNamed(t *testing.T) {
	ofTheProvider := connectionstatus.Facts{Paused: true, Probation: true, Sandbox: true, Silent: true}
	none := ofTheProvider.Troubles()
	assert.Empty(t, none)
	all := connectionstatus.Facts{Unauthorized: true, UnsettledDelivery: true, UnconfirmedTopic: true, NotOffered: true}
	want := []connectionstatus.Trouble{
		connectionstatus.TroubleUnauthorized, connectionstatus.TroubleUnsettledDelivery,
		connectionstatus.TroubleUnconfirmedTopic, connectionstatus.TroubleNotOffered,
	}
	named := all.Troubles()
	assert.Equal(t, want, named)
	all.Paused, all.Hold = true, holdreason.ProviderRefused
	underAHold := all.Troubles()
	assert.Equal(t, want, underAHold)
	two := connectionstatus.Facts{NotOffered: true, UnsettledDelivery: true}
	both := two.Troubles()
	assert.Equal(t, []connectionstatus.Trouble{connectionstatus.TroubleUnsettledDelivery, connectionstatus.TroubleNotOffered}, both)
}

func TestAStoreAsksForItsAuthorization(t *testing.T) {
	for _, test := range []struct {
		name                string
		store               connectionstatus.Store
		ready, unauthorized bool
		awaitsSetup         bool
	}{
		{"authorized", connectionstatus.Store{AuthorizationAvailable: true, Authorized: true}, true, false, false},
		{"not authorized", connectionstatus.Store{AuthorizationAvailable: true}, false, true, false},
		{"no way to authorize", connectionstatus.Store{Authorized: true}, false, true, false},
		{"asks nothing of an account", connectionstatus.Store{AuthorizationAvailable: true, AccountFree: true}, true, false, false},
		{"reception set up by hand", connectionstatus.Store{AuthorizationAvailable: true, ManualReception: true, ReceptionVerified: true}, true, false, false},
		{"reception not set up yet", connectionstatus.Store{AuthorizationAvailable: true, ManualReception: true, Authorized: true}, false, false, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.ready, test.store.Ready())
			assert.Equal(t, test.unauthorized, test.store.Unauthorized())
			assert.Equal(t, test.awaitsSetup, test.store.AwaitsSetup())
		})
	}
}

func TestTheHoldsAndATroubleAskForAMember(t *testing.T) {
	for status, asks := range map[connectionstatus.Status]bool{
		connectionstatus.Paused:           false,
		connectionstatus.SettingsUnusable: true,
		connectionstatus.ProviderStopped:  true,
		connectionstatus.ProviderRefused:  true,
		connectionstatus.NeedsSetup:       false,
		connectionstatus.NeedsAttention:   true,
		connectionstatus.Working:          false,
	} {
		assert.Equal(t, asks, status.AsksForAMember(), status)
	}
}

// A trouble that a module above finds shows on a Connection that works or awaits its setup, and takes the place of no pause and no hold.
func TestOneTroubleMoreShowsUnderAPauseAndAHold(t *testing.T) {
	for status, want := range map[connectionstatus.Status]connectionstatus.Status{
		connectionstatus.Working:          connectionstatus.NeedsAttention,
		connectionstatus.NeedsAttention:   connectionstatus.NeedsAttention,
		connectionstatus.Paused:           connectionstatus.Paused,
		connectionstatus.SettingsUnusable: connectionstatus.SettingsUnusable,
		connectionstatus.ProviderStopped:  connectionstatus.ProviderStopped,
		connectionstatus.ProviderRefused:  connectionstatus.ProviderRefused,
		connectionstatus.NeedsSetup:       connectionstatus.NeedsAttention,
	} {
		assert.Equal(t, want, status.Troubled(), status)
	}
}
