package rules

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/schema"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/infra/db"
)

// Review is what a Publish of a Rule would approve (versioneddefinition.Review, ADR 0132): its
// Hosts are the host of every HTTP Action URL its draft adds.
type Review = versioneddefinition.Review

// Review reads the review of the Rule id's draft; ErrNotFound for an unknown id.
func (m *Module) Review(ctx context.Context, s *ent.Scoped, id int64) (Review, error) {
	r, err := m.Get(ctx, s, id)
	if err != nil {
		return Review{}, err
	}
	return m.life.Review(ctx, s, r)
}

// approvalOf is how a Publish of the module's Rules approves what it makes live (ADR 0132).
func approvalOf(m *Module) *versioneddefinition.Approval[ent.Rule, ent.RuleVersion] {
	return versioneddefinition.NewApproval[ent.Rule, ent.RuleVersion](
		func(s *ent.Scoped) versioneddefinition.Authors { return s.RuleAuthor() },
		m.hostsOf, m.hosts, m.now,
	)
}

// The unique constraint of the Rule's authors (ADR 0106): no client can break it.
var _ = db.Declare(
	db.Fault(schema.AuthorsUnapprovedIndex("Rule"),
		schema.AuthorsUnapprovedFault),
)
