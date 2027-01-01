package warehousefeeds

import (
	"context"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/adspend"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
)

// spendRows are the rows of ad spend (ADR 0427), one for each origin, account, campaign and day. A corrected figure
// is the same row written again. Each names its campaign as it was given: which campaign that is depends on the
// other rows, so the view tells it (campaignSpend).
func spendRows(ctx context.Context, s *scoped.Scoped, span analyticsstore.Span) ([]record, error) {
	spent, err := s.AdSpend().Query().
		Where(analyticsstore.Within[predicate.AdSpend](span)).
		Order(ent.Asc(adspend.FieldWrittenXid, adspend.FieldID)).
		Limit(span.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Map(spent, func(row *ent.AdSpend, _ int) record {
		return record{
			at:  analyticsstore.Mark{XID: row.WrittenXid, Last: row.ID},
			row: &v1.WarehouseRow{Row: &v1.WarehouseRow_AdSpend{AdSpend: rowsOf.AdSpend(row)}},
		}
	}), nil
}
