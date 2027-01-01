package connections

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strconv"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/accountcheck"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// WarehouseFeedName is what marks the tables of the Connection's Warehouse feed in the customer's database
// (ADR 0417). It is worked out and not stored: the same for as long as the Connection stands, so that a
// check asks about the feed before one is turned on, and different for each Workspace of every Instance,
// as a collect key is.
func (m *Module) WarehouseFeedName(ctx context.Context, s *scoped.Scoped, connectionID int64) (string, error) {
	workspace, err := s.Workspace(ctx)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(workspace.CollectKey + "/" + strconv.FormatInt(connectionID, 10)))
	return "sphericon-" + hex.EncodeToString(sum[:16]), nil
}

// FeedWanted is whether a Connection has a Warehouse feed, a paused one too, or is about to get one. The feeds are
// kept above this module, so whoever asks for a check says it (usecase/connectionchecking).
type FeedWanted bool

// checkedFeed is the feed a check of the Connection asks about, empty to leave it out (accountcheck.AsksOfFeed).
func (m *Module) checkedFeed(ctx context.Context, s *scoped.Scoped, connectionID int64, use accountcheck.FeedUse) (string, error) {
	if !accountcheck.AsksOfFeed(use) {
		return "", nil
	}
	return m.WarehouseFeedName(ctx, s, connectionID)
}

func takesFeed(capabilities []integrationv1.Capability) bool {
	return slices.Contains(capabilities, integrationv1.Capability_CAPABILITY_WAREHOUSE_FEED)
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

// LoadFailure names why the customer's database refused a load of its Warehouse feed: for tables or views of somebody
// else's, for a setting of the account, or as FailureCode has it.
func (b AccountBinding) LoadFailure(issue *integrationv1.Issue, foreign bool) syncrun.ErrorCode {
	switch {
	case foreign:
		return syncrun.ForeignTables
	case wrongSetting(issue, b.schema) != "":
		return syncrun.SettingsRejected
	}
	return FailureCode(&issueError{issue: checkIssue(issue)})
}
