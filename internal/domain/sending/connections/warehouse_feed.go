package connections

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strconv"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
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

// foreignTables are those a check named, less any name that is no table of the contract: nothing else an
// adapter writes there is shown.
func foreignTables(feature *integrationv1.FeatureCheck) []string {
	known := lo.Map(providerexec.WarehouseTables(), func(table *integrationv1.WarehouseTable, _ int) string { return table.GetName() })
	return lo.Intersect(known, feature.GetForeignTables())
}

// FailureCode names why an account did not open or a call through it failed, from the closed set a Sync run
// uses.
func FailureCode(cause error) syncrun.ErrorCode { return syncErrorCode(cause) }

// IssueCode is FailureCode of the issue a Provider answered.
func IssueCode(issue *integrationv1.Issue) syncrun.ErrorCode {
	return syncErrorCode(&issueError{issue: checkIssue(issue)})
}
