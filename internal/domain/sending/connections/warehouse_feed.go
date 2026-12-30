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

// checkedFeed is the feed a check of the Connection asks about, empty for a Provider that takes none.
func (m *Module) checkedFeed(ctx context.Context, s *ent.Scoped, connectionID int64, capabilities []integrationv1.Capability) (string, error) {
	if !slices.Contains(capabilities, integrationv1.Capability_CAPABILITY_WAREHOUSE_FEED) {
		return "", nil
	}
	return m.WarehouseFeedName(ctx, s, connectionID)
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
