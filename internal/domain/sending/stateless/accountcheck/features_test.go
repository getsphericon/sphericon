package accountcheck_test

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/accountcheck"
)

// The capabilities the tests declare, and the one that stands for delivery callbacks.
const (
	send      = "send"
	receive   = "receive"
	callbacks = "callbacks"
)

type feature = accountcheck.Feature[string]

func TestFeaturesAnswersEachDeclaredCapabilityOnceInItsOrder(t *testing.T) {
	declared := []string{receive, "", send, receive}
	reported := []feature{
		{Capability: send, Availability: accountcheck.CheckAvailable},
		{Capability: "undeclared", Availability: accountcheck.CheckAvailable},
	}

	got := accountcheck.Features(accountcheck.Account{Access: accountcheck.CheckAvailable}, declared, reported, callbacks, true)

	assert.Equal(t, []feature{
		{Capability: receive, Availability: accountcheck.CheckUnknown},
		{Capability: send, Availability: accountcheck.CheckAvailable},
	}, got)
}

func TestFeaturesTakesTheDenialOfACapabilityReportedTwice(t *testing.T) {
	granted := feature{Capability: send, Availability: accountcheck.CheckAvailable}
	unread := feature{Capability: send, Availability: accountcheck.CheckUnknown}
	denied := feature{Capability: send, Availability: accountcheck.CheckUnavailable, Issue: accountcheck.IssueUnsupported}
	tests := []struct {
		name     string
		reported []feature
		want     feature
	}{
		{"a denial after a grant", []feature{granted, denied}, denied},
		{"a denial before a grant", []feature{denied, granted}, denied},
		{"the first report without a denial", []feature{granted, unread}, granted},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := accountcheck.Features(accountcheck.Account{Access: accountcheck.CheckAvailable}, []string{send}, tt.reported, callbacks, true)
			assert.Equal(t, []feature{tt.want}, got)
		})
	}
}

func TestFeaturesBoundsACapabilityByTheAccessToTheAccount(t *testing.T) {
	const (
		available   = accountcheck.CheckAvailable
		unavailable = accountcheck.CheckUnavailable
		unknown     = accountcheck.CheckUnknown

		invalid     = accountcheck.IssueInvalidCredentials
		denied      = accountcheck.IssuePermissionDenied
		temporary   = accountcheck.IssueTemporarilyUnavailable
		unsupported = accountcheck.IssueUnsupported
	)
	tests := []struct {
		name          string
		access        accountcheck.CheckState
		accountIssue  accountcheck.CheckIssue
		reported      accountcheck.CheckState
		reportedIssue accountcheck.CheckIssue
		want          accountcheck.CheckState
		wantIssue     accountcheck.CheckIssue
	}{
		{"an open account keeps a grant", available, "", available, "", available, ""},
		{"an open account keeps an unread capability", available, "", unknown, temporary, unknown, temporary},
		{"an open account keeps a denial's reason", available, "", unavailable, unsupported, unavailable, unsupported},
		{"a denial with no reason is a missing permission", available, "", unavailable, "", unavailable, denied},
		{"a closed account denies a grant", unavailable, invalid, available, "", unavailable, invalid},
		{"a closed account denies an unread capability", unavailable, invalid, unknown, "", unavailable, invalid},
		{"a closed account's reason comes before the capability's", unavailable, invalid, unavailable, unsupported, unavailable, invalid},
		{"a closed account with no reason leaves the capability's", unavailable, "", unavailable, unsupported, unavailable, unsupported},
		{"a closed account with no reason anywhere", unavailable, "", available, "", unavailable, denied},
		{"an unread account grants nothing", unknown, temporary, available, "", unknown, temporary},
		{"an unread account's reason comes after the capability's", unknown, temporary, unknown, unsupported, unknown, unsupported},
		{"an unread account does not lift a denial", unknown, temporary, unavailable, unsupported, unavailable, unsupported},
		{"an unread account does not explain a denial", unknown, temporary, unavailable, "", unavailable, denied},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reported := []feature{{Capability: send, Availability: tt.reported, Issue: tt.reportedIssue}}
			got := accountcheck.Features(accountcheck.Account{Access: tt.access, Issue: tt.accountIssue}, []string{send}, reported, callbacks, false)
			assert.Equal(t, []feature{{Capability: send, Availability: tt.want, Issue: tt.wantIssue}}, got)
		})
	}
}

func TestFeaturesTellsWhetherDeliveryCallbacksReachTheApp(t *testing.T) {
	granted := feature{Capability: callbacks, Availability: accountcheck.CheckAvailable}
	verified := feature{Capability: callbacks, Availability: accountcheck.CheckAvailable, HookState: accountcheck.HookVerified}
	unread := feature{Capability: callbacks, Availability: accountcheck.CheckUnknown}
	unsupported := feature{Capability: callbacks, Availability: accountcheck.CheckUnavailable, Issue: accountcheck.IssueUnsupported}
	setupRequired := feature{
		Capability: callbacks, Availability: accountcheck.CheckUnavailable,
		Issue: accountcheck.IssueSetupRequired, HookState: accountcheck.HookSetupRequired,
	}
	tests := []struct {
		name       string
		reported   feature
		configured bool
		want       feature
	}{
		{"granted and not set up", granted, false, setupRequired},
		{"unread and not set up", unread, false, setupRequired},
		{"refused by the provider, set up or not", unsupported, false, unsupported},
		{"granted and set up", granted, true, feature{Capability: callbacks, Availability: accountcheck.CheckAvailable, HookState: accountcheck.HookConfigured}},
		{"already verified", verified, true, verified},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := accountcheck.Features(accountcheck.Account{Access: accountcheck.CheckAvailable}, []string{callbacks}, []feature{tt.reported}, callbacks, tt.configured)
			assert.Equal(t, []feature{tt.want}, got)
		})
	}
}

// Whatever is reported, a capability is available only when both the account and the capability were
// found so, and what is unavailable says why.
func TestFeaturesGrantsNoMoreThanWasConfirmed(t *testing.T) {
	states := rapid.SampledFrom([]accountcheck.CheckState{accountcheck.CheckAvailable, accountcheck.CheckUnavailable, accountcheck.CheckUnknown})
	issues := rapid.SampledFrom([]accountcheck.CheckIssue{"", accountcheck.IssueUnsupported, accountcheck.IssueInvalidCredentials, accountcheck.IssueTemporarilyUnavailable})
	rapid.Check(t, func(rt *rapid.T) {
		access := states.Draw(rt, "access")
		reported := feature{
			Capability:   rapid.SampledFrom([]string{send, callbacks}).Draw(rt, "capability"),
			Availability: states.Draw(rt, "reported"),
			Issue:        issues.Draw(rt, "reported issue"),
		}
		got := lo.FirstOrEmpty(accountcheck.Features(accountcheck.Account{Access: access, Issue: issues.Draw(rt, "account issue")}, []string{reported.Capability}, []feature{reported},
			callbacks, rapid.Bool().Draw(rt, "callback configured")))

		granted := got.Availability == accountcheck.CheckAvailable
		confirmed := access == accountcheck.CheckAvailable && reported.Availability == accountcheck.CheckAvailable
		unexplained := got.Availability == accountcheck.CheckUnavailable && got.Issue == ""
		assert.Equal(rt, reported.Capability, got.Capability)
		assert.False(rt, granted && !confirmed, "granted without being confirmed")
		assert.False(rt, unexplained, "unavailable without a reason")
	})
}

// A setting and the missing rights go with the issue they explain, whichever of the two issues is told.
func TestFeaturesNamesTheSettingOfTheIssueItTells(t *testing.T) {
	const wrong = accountcheck.IssueSetupRequired
	closed := accountcheck.Account{Access: accountcheck.CheckUnavailable, Issue: wrong, Setting: "host"}
	unread := accountcheck.Account{Access: accountcheck.CheckUnknown, Issue: wrong, Setting: "host"}
	own := feature{Capability: send, Availability: accountcheck.CheckUnavailable, Issue: wrong, Setting: "database"}
	lacking := feature{
		Capability: send, Availability: accountcheck.CheckUnavailable, Issue: accountcheck.IssuePermissionDenied, MissingRights: []string{"CREATE VIEW"},
	}
	granted := feature{Capability: send, Availability: accountcheck.CheckAvailable}
	tests := []struct {
		name     string
		account  accountcheck.Account
		reported feature
		want     feature
	}{
		{"an open account keeps the feature's", accountcheck.Account{Access: accountcheck.CheckAvailable}, own, own},
		{"a closed account's comes first", closed, own, feature{Capability: send, Availability: accountcheck.CheckUnavailable, Issue: wrong, Setting: "host"}},
		{"a closed account's rights are not the matter", closed, lacking, feature{Capability: send, Availability: accountcheck.CheckUnavailable, Issue: wrong, Setting: "host"}},
		{"a closed account with no reason leaves the feature's", accountcheck.Account{Access: accountcheck.CheckUnavailable}, lacking, lacking},
		{"an unread account's explains a feature without one", unread, granted, feature{Capability: send, Availability: accountcheck.CheckUnknown, Issue: wrong, Setting: "host"}},
		{"an unread account's does not replace a denial", unread, own, own},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := accountcheck.Features(tt.account, []string{send}, []feature{tt.reported}, callbacks, false)
			assert.Equal(t, []feature{tt.want}, got)
		})
	}
}

func TestRightNamesTakesOnlyWhatReadsAsANameOfARight(t *testing.T) {
	longest := strings.Repeat("A", 48)
	named := []string{"SELECT", "CREATE VIEW", "CREATE_TABLE", "bigquery.tables.create", longest}

	got := accountcheck.RightNames(slices.Concat(named, []string{
		"CREATE VIEW", "", " ", "SELECT ", longest + "A", "user@example.com", "10.0.0.1", "host:8443", "password='x'",
		"GRANT\nSELECT", "Not enough privileges. Grant SELECT", "<b>SELECT</b>",
	}))

	assert.Equal(t, named, got)
	assert.Empty(t, accountcheck.RightNames(nil))
}

func TestRightNamesIsAListAPersonCanRead(t *testing.T) {
	many := lo.Times(30, func(i int) string { return "RIGHT " + strings.Repeat("A", i+1) })

	assert.Equal(t, many[:20], accountcheck.RightNames(many))
}

func TestValidBalanceIsAFiniteAmountInEuros(t *testing.T) {
	tests := []struct {
		name     string
		amount   float64
		currency string
		want     bool
	}{
		{"an amount in euros", 12.5, "EUR", true},
		{"nothing left", 0, "EUR", true},
		{"a debt", -3, "EUR", true},
		{"another currency", 12.5, "USD", false},
		{"no currency", 12.5, "", false},
		{"not a number", math.NaN(), "EUR", false},
		{"infinite", math.Inf(1), "EUR", false},
		{"infinitely in debt", math.Inf(-1), "EUR", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, accountcheck.ValidBalance(tt.amount, tt.currency))
		})
	}
}
