package holdstanding_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/holdstanding"
)

var (
	discarded = time.Date(2030, time.March, 4, 10, 0, 0, 0, time.UTC)
	erase     = discarded.Add(30 * 24 * time.Hour)
	staff     = []struct{ key, setter string }{{"review", "service"}, {"review", "staff"}}
	ofOrg     = []string{"review"}
)

func TestOfALiveWorkspaceKeepsItsStaffHolds(t *testing.T) {
	st := holdstanding.Of(holdstanding.Workspace{}, staff, ofOrg, true)

	assert.Nil(t, st.Deletion)
	assert.Nil(t, st.SuspendedAt)
	assert.Equal(t, staff, st.Staff)
	assert.Equal(t, ofOrg, st.Organization, "the Organization's holds stand apart from the Workspace's")
}

func TestOfADeletedWorkspaceNamesItsDeletionWindow(t *testing.T) {
	suspended := discarded.Add(-time.Hour)

	st := holdstanding.Of(holdstanding.Workspace{SuspendedAt: &suspended, DiscardedAt: &discarded, EraseAt: erase}, staff, ofOrg, true)

	require.NotNil(t, st.Deletion)
	assert.Equal(t, holdstanding.Deletion{DiscardedAt: discarded, EraseAt: erase}, *st.Deletion)
	assert.Equal(t, &suspended, st.SuspendedAt, "suspension is its own source beside deletion")
	assert.Equal(t, staff, st.Staff)
}

func TestOfIgnoresStaffHoldsWithoutTheLicenseButDeletionAndSuspensionCount(t *testing.T) {
	suspended := discarded

	st := holdstanding.Of(holdstanding.Workspace{SuspendedAt: &suspended, DiscardedAt: &discarded, EraseAt: erase}, staff, ofOrg, false)

	assert.Empty(t, st.Staff)
	assert.Empty(t, st.Organization)
	assert.NotNil(t, st.Deletion)
	assert.NotNil(t, st.SuspendedAt)
}
