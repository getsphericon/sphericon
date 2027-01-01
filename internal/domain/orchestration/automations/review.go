package automations

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/vocabulary/authortable"
)

// PublicationDecision describes the saved Automation's publication action.
func PublicationDecision(row *ent.Automation) versioneddefinition.PublicationDecision {
	return versioneddefinition.PublicationDecisionFor(row.VersionState().VersionPosition)
}

// Review is what a Publish of an Automation would approve (versioneddefinition.Review, ADR 0132): its
// Hosts are every host its messages reach and the host of every HTTP step URL its draft adds.
type Review struct {
	versioneddefinition.Review

	StructuralWarnings []StructuralWarning
}

// Review reads the review of the Automation id's draft; ErrNotFound for an unknown id. It refuses what a
// Publish of the Automation would refuse, with the same error and field (ADR 0203), so the confirmation of
// the Publish never opens for a draft that cannot be published.
func (m *Module) Review(ctx context.Context, s *scoped.Scoped, id int64) (Review, error) {
	if _, err := m.checkWhatsAppTemplates(ctx, s, id, nil); err != nil {
		return Review{}, err
	}
	result, err := m.life.Review(ctx, s, id)
	if err != nil {
		return Review{}, err
	}
	return Review{Review: result.Review, StructuralWarnings: StructuralWarnings(result.Version)}, nil
}

// approvalOf is how a Publish of the module's Automations approves what it makes live (ADR 0132).
func approvalOf(m *Module) *versioneddefinition.Approval[ent.Automation, ent.AutomationVersion] {
	return versioneddefinition.NewApproval[ent.Automation, ent.AutomationVersion](
		func(s *scoped.Scoped) versioneddefinition.Authors { return s.AutomationAuthor() },
		m.hostsOf, m.hosts, m.now,
	)
}

// The unique constraint of the Automation's authors (ADR 0106): no client can break it.
var _ = db.Declare(
	db.Fault(authortable.UnapprovedIndex("Automation"),
		authortable.UnapprovedFault),
)
