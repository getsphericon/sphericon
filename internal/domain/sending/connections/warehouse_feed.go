package connections

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strconv"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/warehousefeed"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/accountcheck"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// WarehouseFeedName is what marks the tables of the Connection's Warehouse feed in the customer's database
// (ADR 0417). It is worked out and not stored: the same for as long as the Connection stands, so that a
// check asks about the feed before one is turned on, and different for each Workspace of every Instance,
// as a collect key is.
func (m *Module) WarehouseFeedName(ctx context.Context, s *ent.Scoped, connectionID int64) (string, error) {
	workspace, err := s.Workspace(ctx)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(workspace.CollectKey + "/" + strconv.FormatInt(connectionID, 10)))
	return "sphericon-" + hex.EncodeToString(sum[:16]), nil
}

// checkedFeed is the feed a check of the Connection asks about, empty to leave it out (accountcheck.AsksOfFeed).
func (m *Module) checkedFeed(ctx context.Context, s *ent.Scoped, connectionID int64, use accountcheck.FeedUse) (string, error) {
	asks, err := accountcheck.AsksOfFeed(use, func() (bool, error) {
		return s.WarehouseFeed().Query().
			Where(warehousefeed.ConnectionID(connectionID), warehousefeed.FeedStateNEQ(warehousefeedstate.FeedOff)).Exist(ctx)
	})
	if err != nil || !asks {
		return "", err
	}
	return m.WarehouseFeedName(ctx, s, connectionID)
}

// feedUse is what a Provider with these capabilities of an account offers of a feed, for the check of purpose.
func feedUse(capabilities []integrationv1.Capability, alone bool, purpose checkPurpose) accountcheck.FeedUse {
	return accountcheck.FeedUse{
		Taken: slices.Contains(capabilities, integrationv1.Capability_CAPABILITY_WAREHOUSE_FEED), Alone: alone, TurningOn: purpose == toTurnFeedOn,
	}
}

// reportedCapabilities are those a check answers for: a feed it did not ask about is left out, and not told as
// unknown.
func reportedCapabilities(capabilities []integrationv1.Capability, feed string) []integrationv1.Capability {
	if feed != "" {
		return capabilities
	}
	return lo.Without(capabilities, integrationv1.Capability_CAPABILITY_WAREHOUSE_FEED)
}

// foreignTables are those a check named, less any name that is no table of a feed: nothing else an adapter
// writes there is shown.
func foreignTables(feature *integrationv1.FeatureCheck) []warehousefeedstate.Table {
	named := lo.Intersect(warehousefeedstate.Table("").Values(), feature.GetForeignTables())
	return lo.Map(named, func(name string, _ int) warehousefeedstate.Table { return warehousefeedstate.Table(name) })
}

// IssueCode is FailureCode of the issue a Provider answered.
func IssueCode(issue *integrationv1.Issue) syncrun.ErrorCode {
	return FailureCode(&issueError{issue: checkIssue(issue)})
}
