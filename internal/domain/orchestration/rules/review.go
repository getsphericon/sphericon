package rules

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/vocabulary/authortable"
)

// PublicationDecision describes the saved Rule's publication action.
func PublicationDecision(row *ent.Rule) versioneddefinition.PublicationDecision {
	return versioneddefinition.PublicationDecisionFor(row.VersionState().VersionPosition)
}

// Review is what a Publish of a Rule would approve (versioneddefinition.Review, ADR 0132): its
// Hosts are the host of every HTTP Action URL its draft adds.
type Review = versioneddefinition.Review

// Review reads the review of the Rule id's draft; ErrNotFound for an unknown id. It refuses what a
// Publish of the Rule would refuse, with the same error and field (ADR 0203), so the confirmation of
// the Publish never opens for a draft that cannot be published.
func (m *Module) Review(ctx context.Context, s *scoped.Scoped, id int64) (Review, error) {
	result, err := m.life.Review(ctx, s, id)
	return result.Review, err
}

// approvalOf is how a Publish of the module's Rules approves what it makes live (ADR 0132).
func approvalOf(m *Module) *versioneddefinition.Approval[ent.Rule, ent.RuleVersion] {
	return versioneddefinition.NewApproval[ent.Rule, ent.RuleVersion](
		func(s *scoped.Scoped) versioneddefinition.Authors { return s.RuleAuthor() },
		m.hostsOf, m.hosts, m.now,
	)
}

// The unique constraint of the Rule's authors (ADR 0106): no client can break it.
var _ = db.Declare(
	db.Fault(authortable.UnapprovedIndex("Rule"),
		authortable.UnapprovedFault),
)
