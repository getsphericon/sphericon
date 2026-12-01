package db_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Broadcast past scheduled takes its creation as the start of its sending, which no Event of it
// predates (ADR 0189); one that has not begun has none.
func TestTheBroadcastMachineOpensMigrationStartsASentBroadcastAtItsCreation(t *testing.T) {
	sqlDB := testhelper.SchemaBefore(t, "broadcast_machine_opens", filepath.Join("testdata", "broadcast_machine_opens"))

	_, err := db.Migrate(t.Context(), sqlDB)
	require.NoError(t, err)

	got, err := poolClient(sqlDB).Broadcast.Query().Order(ent.Asc(broadcast.FieldID)).All(t.Context())
	require.NoError(t, err)
	starts := lo.Map(got, func(b *ent.Broadcast, _ int) time.Time { return lo.FromPtr(b.SendingStartedAt).UTC() })

	want := []time.Time{{}, time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC), time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)}
	assert.Equal(t, want, starts, "the draft has none; the sending and the sent one start at their creation")
}
