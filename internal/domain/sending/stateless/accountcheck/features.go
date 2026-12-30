// Package accountcheck applies account access to the capabilities a provider reports.
package accountcheck

import (
	"cmp"
	"math"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// CheckState is whether an account check found the account, a permission or a feature available.
type CheckState string

const (
	CheckAvailable   CheckState = "available"
	CheckUnavailable CheckState = "unavailable"
	CheckUnknown     CheckState = "unknown"
)

// CheckIssue is what an account check found standing in the account's way; the zero CheckIssue is
// none.
type CheckIssue string

const (
	IssueUnsupported        CheckIssue = "unsupported"
	IssueInvalidCredentials CheckIssue = "invalidCredentials"
	IssuePermissionDenied   CheckIssue = "permissionDenied"
	IssueSetupRequired      CheckIssue = "setupRequired"
	// IssueRequestRefused is a refusal of the request itself, for no reason closer than that.
	IssueRequestRefused         CheckIssue = "requestRefused"
	IssueTemporarilyUnavailable CheckIssue = "temporarilyUnavailable"
)

// HookState is whether the provider's delivery callbacks are set up to reach the app; the zero
// HookState is a feature without callbacks.
type HookState string

const (
	HookSetupRequired HookState = "setupRequired"
	HookConfigured    HookState = "configured"
	HookVerified      HookState = "verified"
)

// Feature is a capability check before or after applying account access.
type Feature[C comparable] struct {
	Capability   C
	Availability CheckState
	Issue        CheckIssue
	HookState    HookState
	// ForeignTables are the tables of a Warehouse feed whose names somebody else's tables have.
	ForeignTables []warehousefeedstate.Table
}

// Features intersects declared capabilities with reported availability. A
// duplicate denial takes precedence, and an unread account cannot grant access.
func Features[C comparable](access CheckState, accountIssue CheckIssue, capabilities []C, reported []Feature[C], deliveryCallbacks C, callbackConfigured bool) []Feature[C] {
	byCapability := make(map[C]Feature[C], len(reported))
	for _, feature := range reported {
		if _, present := byCapability[feature.Capability]; !present || feature.Availability == CheckUnavailable {
			byCapability[feature.Capability] = feature
		}
	}
	asked := lo.Uniq(lo.Compact(capabilities))
	result := make([]Feature[C], 0, len(asked))
	for _, capability := range asked {
		status, present := byCapability[capability]
		if !present {
			status = Feature[C]{Capability: capability, Availability: CheckUnknown}
		}
		result = append(result, feature(access, accountIssue, status, capability == deliveryCallbacks, callbackConfigured))
	}
	return result
}

func feature[C comparable](access CheckState, accountIssue CheckIssue, status Feature[C], deliveryCallbacks, callbackConfigured bool) Feature[C] {
	switch access {
	case CheckAvailable:
	case CheckUnavailable:
		status.Availability = CheckUnavailable
		status.Issue = cmp.Or(accountIssue, status.Issue)
	case CheckUnknown:
		// A check that could not confirm access cannot grant permission.
		if status.Availability != CheckUnavailable {
			status.Availability = CheckUnknown
			status.Issue = cmp.Or(status.Issue, accountIssue)
		}
	}
	if deliveryCallbacks && !callbackConfigured && status.Availability != CheckUnavailable {
		status.Availability, status.Issue, status.HookState = CheckUnavailable, IssueSetupRequired, HookSetupRequired
		return status
	}
	if status.HookState == "" && deliveryCallbacks && callbackConfigured {
		status.HookState = HookConfigured
	}
	if status.Availability == CheckUnavailable {
		status.Issue = cmp.Or(status.Issue, IssuePermissionDenied)
	}
	return status
}

// ValidBalance reports whether the app can show the provider's account balance.
func ValidBalance(amount float64, currency string) bool {
	return currency == "EUR" && !math.IsNaN(amount) && !math.IsInf(amount, 0)
}
