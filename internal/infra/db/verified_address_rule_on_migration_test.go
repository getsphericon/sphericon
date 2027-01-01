package db_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/onsiteforms"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The migration turns the verified address rule on in every Workspace but those where the frontend refuses to:
// each Workspace it leaves off is one CheckVerifiedAddressRule refuses, and each it turns on is one it lets
// through, so the SQL and the Go rule agree. A Workspace left off is marked for the frontend's notice.
func TestTheMigrationTurnsTheVerifiedAddressRuleOnWhereALiveFormAllowsIt(t *testing.T) {
	sqlDB := testhelper.SchemaBefore(t, "verified_address_rule_held_back", "testdata/verified_address_rule_held_back")
	ctx := t.Context()

	_, err := db.Migrate(ctx, sqlDB)

	require.NoError(t, err)
	client := ent.NewClient(ent.Driver(db.NewDriver(sqlDB)))
	bus := events.New(client, time.Now, app.EventRegistry())
	for _, tc := range []struct {
		id       int64
		name     string
		on       bool
		refusal  error
		revision int64
	}{
		{1, "no form", true, nil, 2},
		{2, "a live form asks for an email", false, onsiteforms.ErrLiveFormAsksForEmail, 2},
		{3, "a live form asks for an email, the confirmation email is set up", true, nil, 2},
		{4, "a stopped form asks for an email", true, nil, 2},
		{5, "an archived form asks for an email", true, nil, 2},
		{6, "only the draft of a live form asks for an email", true, nil, 2},
		{7, "only a replaced version asked for an email", true, nil, 2},
		{8, "a live form that asks for an email shows later", false, onsiteforms.ErrLiveFormAsksForEmail, 2},
		{9, "the second live form asks for an email", false, onsiteforms.ErrLiveFormAsksForEmail, 2},
		{10, "a deleted Workspace that can be restored has such a form", false, onsiteforms.ErrLiveFormAsksForEmail, 2},
		{11, "the rule was on", true, nil, 1},
		{12, "the domain of the confirmation email was deleted", false, onsiteforms.ErrLiveFormDomainNotVerified, 2},
		{13, "the domain of the confirmation email lost its verification", false, onsiteforms.ErrLiveFormDomainNotVerified, 2},
		{14, "the domain of the confirmation email was never verified", false, onsiteforms.ErrLiveFormDomainNotVerified, 2},
		{15, "the domain is verified in another Workspace", false, onsiteforms.ErrLiveFormDomainNotVerified, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ws := client.Workspace.GetX(t.Context(), tc.id)
			refused := bus.WithinWorkspaceLockTx(t.Context(), scoped.New(client, tc.id), func(l *scoped.WorkspaceLocked) error {
				return (&onsiteforms.Module{}).CheckVerifiedAddressRule(t.Context(), l)
			})

			assert.Equal(t, tc.on, ws.RequireVerifiedAddress)
			assert.Equal(t, !tc.on, ws.VerifiedAddressRuleHeldBackAt != nil, "the mark of the notice")
			assert.Equal(t, tc.revision, ws.Revision, "a change moves the revision")
			require.ErrorIs(t, refused, tc.refusal)
		})
	}
}
