package segmentsuse_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments/segmentsuse"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// UsingTag names the Segments whose rule names the Tag, archived ones too: restoring one must
// not leave it naming a missing Tag.
func TestUsingTagIncludesArchivedSegments(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := scoped.New(env.DB, fixtures.AcmeID)
	require.NoError(t, acme.Segment().Archive(ctx, fixtures.SegmentNewsletterReadersID, time.Now()))

	using, err := testhelper.UnderWorkspaceLock(t, env.Bus, acme, func(l *scoped.WorkspaceLocked) ([]*ent.Segment, error) {
		return segmentsuse.New().UsingTag(ctx, l, "newsletter")
	})
	require.NoError(t, err)
	names := lo.Map(using, func(s *ent.Segment, _ int) string { return s.Name })
	assert.Contains(t, names, fixtures.SegmentNewsletterReadersName)
}
