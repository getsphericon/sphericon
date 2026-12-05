package automations

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/schema"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/infra/db"
)

// Review is what a Publish of an Automation would approve (versioneddefinition.Review, ADR 0132): its
// Hosts are every host its messages reach and the host of every HTTP step URL its draft adds.
type Review = versioneddefinition.Review

// Review reads the review of the Automation id's draft; ErrNotFound for an unknown id.
func (m *Module) Review(ctx context.Context, s *ent.Scoped, id int64) (Review, error) {
	a, err := m.Get(ctx, s, id)
	if err != nil {
		return Review{}, err
	}
	return m.life.Review(ctx, s, a)
}

// approvalOf is how a Publish of the module's Automations approves what it makes live (ADR 0132).
func approvalOf(m *Module) *versioneddefinition.Approval[ent.Automation, ent.AutomationVersion] {
	return versioneddefinition.NewApproval[ent.Automation, ent.AutomationVersion](
		func(s *ent.Scoped) versioneddefinition.Authors { return s.AutomationAuthor() },
		m.hostsOf, m.hosts, m.now,
	)
}

// The unique constraint of the Automation's authors (ADR 0106): no client can break it.
var _ = db.Declare(
	db.Fault(schema.AuthorsUnapprovedIndex("Automation"),
		schema.AuthorsUnapprovedFault),
)
