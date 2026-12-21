package staff_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The default Send cap (ADR 0067) a Staff member sets on an Instance that has Send caps (the saas
// Mode, which needs the staff License), recorded in the Instance audit log (ADR 0070), and its
// absence on a self-hosted Instance.

func trySetDefaultSendCap(t *testing.T, c *staffapi.Client, perDay int32) (*staffapi.StaffDefaultSendCapChange, error) {
	t.Helper()
	// test writes: setting the default send cap is the operation under test: every caller asserts what it sets or its refusal
	return c.StaffInstanceSetDefaultSendCap(t.Context(), &staffapi.StaffDefaultSendCapInput{PerDay: staffapi.MaxPerDay(perDay)})
}

func tryClearDefaultSendCap(t *testing.T, c *staffapi.Client) (*staffapi.StaffDefaultSendCapChange, error) {
	t.Helper()
	// test writes: clearing the default send cap is the operation under test: every caller asserts what it clears or its refusal
	return c.StaffInstanceClearDefaultSendCap(t.Context())
}

// setDefaultSendCap is trySetDefaultSendCap for a change that is expected to be taken.
func setDefaultSendCap(t *testing.T, c *staffapi.Client, perDay int32) *staffapi.StaffDefaultSendCapChange {
	t.Helper()
	change, err := trySetDefaultSendCap(t, c, perDay)
	require.NoError(t, err)
	return change
}

// clearDefaultSendCap is tryClearDefaultSendCap for a change that is expected to be taken.
func clearDefaultSendCap(t *testing.T, c *staffapi.Client) *staffapi.StaffDefaultSendCapChange {
	t.Helper()
	change, err := tryClearDefaultSendCap(t, c)
	require.NoError(t, err)
	return change
}

func auditPage(t *testing.T, c *staffapi.Client, params staffapi.StaffInstanceListAuditEntriesParams) *staffapi.StaffInstanceListAuditEntriesOK {
	t.Helper()
	page, err := c.StaffInstanceListAuditEntries(t.Context(), params)
	require.NoError(t, err)
	return page
}

// fixtureLog is the Instance audit log of the fixtures (fixtures/instance_audit_entries.yml),
// oldest first: a default Send cap set, raised and cleared.
var fixtureLog = []string{
	`instance.default_send_cap_change {"default_send_cap":{"to":100}}`,
	`instance.default_send_cap_change {"default_send_cap":{"from":100,"to":200}}`,
	`instance.default_send_cap_change {"default_send_cap":{"from":200}}`,
}

// diffs are the entries' actions and diffs as JSON, oldest first.
func diffs(t *testing.T, items []staffapi.StaffInstanceAuditEntryResource) []string {
	t.Helper()
	out := make([]string, len(items))
	for i, e := range items {
		b, err := json.Marshal(e.Diff)
		require.NoError(t, err)
		out[len(items)-1-i] = string(e.Action) + " " + string(b)
	}
	return out
}

// sendCapLog is the Instance audit log of the default Send cap changes, oldest first, read to its
// end in pages of two.
func sendCapLog(t *testing.T, c *staffapi.Client) []string {
	t.Helper()
	var items []staffapi.StaffInstanceAuditEntryResource
	params := staffapi.StaffInstanceListAuditEntriesParams{
		Action:   staffapi.NewOptString(string(staffapi.InstanceAuditActionInstanceDefaultSendCapChange)),
		PageSize: staffapi.NewOptInt32(2),
	}
	for page := int32(1); ; page++ {
		params.Page = staffapi.NewOptInt32(page)
		got := auditPage(t, c, params)
		items = append(items, got.Items...)
		if page >= got.TotalPages {
			return diffs(t, items)
		}
	}
}

// newest is the end of the log as long as want: the fixtures' entries are the oldest, and the
// entries another fixture may add to the log sit before them.
func newest(log, want []string) []string { return log[max(0, len(log)-len(want)):] }

// endsWith checks the log ends with want.
func endsWith(t *testing.T, want, log []string, msgAndArgs ...any) {
	t.Helper()
	assert.Equal(t, want, newest(log, want), msgAndArgs...)
}

func TestAStaffMemberSetsChangesAndClearsTheDefaultSendCap(t *testing.T) {
	h := newLicensedHarness(t)
	c := h.console(t)

	before := instanceState(t, c)
	require.True(t, before.DefaultSendCap.IsSet(), "an Instance with Send caps shows the default")
	assert.True(t, before.DefaultSendCap.Value.PerDay.IsNull(), "an Instance starts with none")

	set := setDefaultSendCap(t, c, 500)
	assert.True(t, set.Changed)
	assert.Equal(t, staffapi.NewNilMaxPerDay(500), set.DefaultSendCap.PerDay)
	own, err := c.StaffInstanceGetDefaultSendCap(t.Context())
	require.NoError(t, err)
	assert.Equal(t, staffapi.NewNilMaxPerDay(500), own.PerDay, "the default has its own GET, which reads what the write set")

	changed := setDefaultSendCap(t, c, 2000)
	afterChange := instanceState(t, c)
	assert.True(t, changed.Changed)
	assert.Equal(t, staffapi.NewNilMaxPerDay(2000), afterChange.DefaultSendCap.Value.PerDay)

	cleared := clearDefaultSendCap(t, c)
	afterClear := instanceState(t, c)
	assert.True(t, cleared.Changed)
	assert.True(t, cleared.DefaultSendCap.PerDay.IsNull())
	assert.True(t, afterClear.DefaultSendCap.Value.PerDay.IsNull())
	ownCleared, err := c.StaffInstanceGetDefaultSendCap(t.Context())
	require.NoError(t, err)
	assert.True(t, ownCleared.PerDay.IsNull(), "a cleared default reads as none")

	endsWith(t, slices.Concat(fixtureLog, []string{
		`instance.default_send_cap_change {"default_send_cap":{"to":500}}`,
		`instance.default_send_cap_change {"default_send_cap":{"from":500,"to":2000}}`,
		`instance.default_send_cap_change {"default_send_cap":{"from":2000}}`,
	}), sendCapLog(t, c), "each change records the old and the new value, absent where there is none")
	newest := auditPage(t, c, staffapi.StaffInstanceListAuditEntriesParams{PageSize: staffapi.NewOptInt32(3)})
	for _, e := range newest.Items {
		assert.Equal(t, testhelper.EID[staffapi.EntityID](fixtures.StaffEnrolledID), e.Actor.Value.ID, "the signed-in Staff member is the actor")
		assert.Equal(t, staffapi.EmailAddress(fixtures.StaffEnrolledEmail), e.Actor.Value.Email)
	}
}

func TestSettingTheSameDefaultSendCapAndClearingNoneChangeNothing(t *testing.T) {
	h := newLicensedHarness(t)
	c := h.console(t)

	none := clearDefaultSendCap(t, c)
	assert.False(t, none.Changed, "an Instance with no default stays as it was")

	setDefaultSendCap(t, c, 500)
	same := setDefaultSendCap(t, c, 500)
	assert.False(t, same.Changed)
	assert.Equal(t, staffapi.NewNilMaxPerDay(500), same.DefaultSendCap.PerDay)

	endsWith(t, slices.Concat(fixtureLog, []string{
		`instance.default_send_cap_change {"default_send_cap":{"to":500}}`,
	}), sendCapLog(t, c), "only the real change is recorded")
}

func TestTheInstanceAuditLogIsReadPageByPageNewestFirst(t *testing.T) {
	h := newLicensedHarness(t)
	c := h.console(t)

	byAction := staffapi.StaffInstanceListAuditEntriesParams{
		Action:   staffapi.NewOptString(string(staffapi.InstanceAuditActionInstanceDefaultSendCapChange)),
		PageSize: staffapi.NewOptInt32(2),
	}
	first := auditPage(t, c, byAction)
	byAction.Page = staffapi.NewOptInt32(2)
	second := auditPage(t, c, byAction)

	assert.EqualValues(t, 3, first.TotalItems, "the total counts the entries of the action")
	assert.EqualValues(t, 2, first.TotalPages)
	assert.Equal(t, first.TotalItems, second.TotalItems, "every page carries the total")
	paged := diffs(t, append(first.Items, second.Items...))
	assert.Equal(t, fixtureLog, paged, "the pages continue each other in order, newest first, and hold the fixtures' three entries")

	_, err := c.StaffInstanceListAuditEntries(t.Context(), staffapi.StaffInstanceListAuditEntriesParams{PageSize: staffapi.NewOptInt32(101)})
	testhelper.StaffRefusal(t, err, http.StatusBadRequest)
}

// A self-hosted Instance has no Send cap: the default's endpoints are not found whatever the
// License key, and the Instance page has no default to show.
func TestASelfHostedInstanceHasNoDefaultSendCap(t *testing.T) {
	for name, build := range map[string]func(t *testing.T) *harness{
		"without a license": func(t *testing.T) *harness {
			t.Helper()
			return newHarness(t)
		},
		"with every feature": func(t *testing.T) *harness {
			t.Helper()
			return newLicensedHarness(t, testhelper.WithMode(config.ModeSelfHosted))
		},
	} {
		t.Run(name, func(t *testing.T) {
			c := build(t).console(t)

			_, setErr := trySetDefaultSendCap(t, c, 500)
			_, clearErr := tryClearDefaultSendCap(t, c)
			_, getErr := c.StaffInstanceGetDefaultSendCap(t.Context())
			state := instanceState(t, c)
			logged := sendCapLog(t, c)
			testhelper.StaffRefusal(t, getErr, http.StatusNotFound)
			testhelper.StaffRefusal(t, setErr, http.StatusNotFound)
			testhelper.StaffRefusal(t, clearErr, http.StatusNotFound)
			assert.False(t, state.DefaultSendCap.IsSet())
			endsWith(t, fixtureLog, logged, "the refused calls record nothing")
		})
	}
}
