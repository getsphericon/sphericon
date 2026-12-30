// Package accountcheck applies account access to the capabilities a provider reports.
package accountcheck

import (
	"cmp"
	"math"
	"regexp"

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
	// Setting is the setting of the account that Issue is about, "" when none is known.
	Setting string
	// SettingBlank says that Setting has no value.
	SettingBlank bool
	HookState    HookState
	// ForeignTables are the tables of a Warehouse feed whose names somebody else's tables have.
	ForeignTables []warehousefeedstate.Table
	// MissingRights are the rights that the account lacks for the feature, as its service names them.
	MissingRights []string
}

// Account is what a check found of the account itself.
type Account struct {
	Access CheckState
	Issue  CheckIssue
	// Setting is the setting of the account that Issue is about, "" when none is known.
	Setting string
}

// Features intersects declared capabilities with reported availability. A
// duplicate denial takes precedence, and an unread account cannot grant access.
func Features[C comparable](account Account, capabilities []C, reported []Feature[C], deliveryCallbacks C, callbackConfigured bool) []Feature[C] {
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
		result = append(result, feature(account, status, capability == deliveryCallbacks, callbackConfigured))
	}
	return result
}

func feature[C comparable](account Account, status Feature[C], deliveryCallbacks, callbackConfigured bool) Feature[C] {
	switch account.Access {
	case CheckAvailable:
	case CheckUnavailable:
		status.Availability = CheckUnavailable
		if account.Issue != "" {
			// What the feature itself lacks says nothing while the account is closed.
			status.Issue, status.Setting, status.MissingRights = account.Issue, account.Setting, nil
		}
	case CheckUnknown:
		// A check that could not confirm access cannot grant permission.
		if status.Availability != CheckUnavailable {
			status.Availability = CheckUnknown
			if status.Issue == "" {
				status.Issue, status.Setting = account.Issue, account.Setting
			}
		}
	}
	if deliveryCallbacks && !callbackConfigured && status.Availability != CheckUnavailable {
		status.Availability, status.Issue, status.Setting, status.HookState = CheckUnavailable, IssueSetupRequired, "", HookSetupRequired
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

// rightName is a right as a service names it where rights are given: words of letters, such as `CREATE VIEW`,
// `CREATE_TABLE` or `bigquery.tables.create`. It holds the shape and not the meaning: no digit, quote or sign like @,
// : and / passes, so no email address, URL, port or IP address does, nor most messages of a server. A few plain words
// do, and so does a host name of letters alone, which reads the same as a dotted right. That the names are rights is
// the adapter's to keep.
var rightName = regexp.MustCompile(`^[A-Za-z]+(?:[ ._][A-Za-z]+)*$`)

const (
	// maxRightName is above the longest names of rights the databases have, which are of some 30 letters,
	// and below a sentence.
	maxRightName = 48
	// maxRights is above what one feature needs. A longer list is no list to read.
	maxRights = 20
)

// RightNames are those of reported that can be shown as names of rights, each once.
func RightNames(reported []string) []string {
	names := lo.Filter(lo.Uniq(reported), func(name string, _ int) bool {
		return len(name) <= maxRightName && rightName.MatchString(name)
	})
	return names[:min(len(names), maxRights)]
}

// ValidBalance reports whether the app can show the provider's account balance.
func ValidBalance(amount float64, currency string) bool {
	return currency == "EUR" && !math.IsNaN(amount) && !math.IsInf(amount, 0)
}
