package staff_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/defaultsendcap"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The default Send cap (ADR 0067) a Staff member sets on an Instance that has Send caps (the saas
// Mode, which needs the staff License), recorded in the Instance audit log (ADR 0070), and its
// absence on a self-hosted Instance.

const defaultSendCapChange = "instance.default_send_cap_change"

// fixtureSendCapLog is the default Send cap's changes in the fixtures
// (fixtures/instance_audit_entries.yml), oldest first: set, raised and cleared.
func fixtureSendCapLog() []staffAudit {
	return []staffAudit{
		{By: fixtures.StaffEnrolledID, Diff: map[string]any{instancestates.DiffDefaultSendCap: events.Became(100.0)}},
		{By: fixtures.StaffEnrolledID, Diff: map[string]any{instancestates.DiffDefaultSendCap: events.Change(100.0, 200.0)}},
		{By: fixtures.StaffEnrolledID, Diff: map[string]any{instancestates.DiffDefaultSendCap: map[string]any{events.DiffFrom: 200.0}}},
	}
}

// defaultSendCap is the stored default, nil while new Workspaces get none.
func (h *harness) defaultSendCap(t *testing.T) *int {
	t.Helper()
	row, err := h.env.DB.DefaultSendCap.Query().Where(defaultsendcap.ID(1)).Only(t.Context())
	if ent.IsNotFound(err) {
		return nil
	}
	require.NoError(t, err)
	return row.PerDay
}

func TestAStaffMemberSetsTheDefaultSendCap(t *testing.T) {
	tests := map[string]struct {
		opts []testhelper.Option
		diff map[string]any
	}{
		"an Instance with none": {diff: map[string]any{instancestates.DiffDefaultSendCap: events.Became(500.0)}},
		"a stored default":      {opts: []testhelper.Option{testhelper.WithDefaultSendCap(2000)}, diff: map[string]any{instancestates.DiffDefaultSendCap: events.Change(2000.0, 500.0)}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			h := newLicensedHarness(t, tc.opts...)
			staff := h.actor(t, fixtures.StaffEnrolledEmail)
			form := &staffapi.StaffDefaultSendCapInput{PerDay: 500}

			change, err := staff.StaffInstanceSetDefaultSendCap(t.Context(), form)

			require.NoError(t, err)
			assert.True(t, change.Changed)
			assert.Equal(t, staffapi.NewNilMaxPerDay(500), change.DefaultSendCap.PerDay)
			perDay := h.defaultSendCap(t)
			assert.Equal(t, new(500), perDay)
			recorded := h.auditLog(t, defaultSendCapChange)
			assert.Equal(t, append(fixtureSendCapLog(), staffAudit{By: fixtures.StaffEnrolledID, Diff: tc.diff}), recorded)
		})
	}
}

func TestAStaffMemberClearsTheDefaultSendCap(t *testing.T) {
	h := newLicensedHarness(t, testhelper.WithDefaultSendCap(2000))
	staff := h.actor(t, fixtures.StaffEnrolledEmail)

	change, err := staff.StaffInstanceClearDefaultSendCap(t.Context())

	require.NoError(t, err)
	assert.True(t, change.Changed)
	assert.True(t, change.DefaultSendCap.PerDay.IsNull())
	perDay := h.defaultSendCap(t)
	assert.Nil(t, perDay)
	recorded := h.auditLog(t, defaultSendCapChange)
	assert.Equal(t, append(fixtureSendCapLog(), staffAudit{By: fixtures.StaffEnrolledID, Diff: map[string]any{instancestates.DiffDefaultSendCap: map[string]any{events.DiffFrom: 2000.0}}}), recorded)
}

func TestSettingTheSameDefaultSendCapChangesNothing(t *testing.T) {
	h := newLicensedHarness(t, testhelper.WithDefaultSendCap(500))
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	form := &staffapi.StaffDefaultSendCapInput{PerDay: 500}

	same, err := staff.StaffInstanceSetDefaultSendCap(t.Context(), form)

	require.NoError(t, err)
	assert.False(t, same.Changed)
	assert.Equal(t, staffapi.NewNilMaxPerDay(500), same.DefaultSendCap.PerDay)
	recorded := h.auditLog(t, defaultSendCapChange)
	assert.Equal(t, fixtureSendCapLog(), recorded)
}

func TestClearingNoDefaultSendCapChangesNothing(t *testing.T) {
	h := newLicensedHarness(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)

	none, err := staff.StaffInstanceClearDefaultSendCap(t.Context())

	require.NoError(t, err)
	assert.False(t, none.Changed)
	recorded := h.auditLog(t, defaultSendCapChange)
	assert.Equal(t, fixtureSendCapLog(), recorded)
}

func TestTheStateShowsTheDefaultSendCap(t *testing.T) {
	tests := map[string]struct {
		opts   []testhelper.Option
		perDay staffapi.NilMaxPerDay
	}{
		"an Instance starts with none": {perDay: staffapi.NilMaxPerDay{Null: true}},
		"a stored default":             {opts: []testhelper.Option{testhelper.WithDefaultSendCap(500)}, perDay: staffapi.NewNilMaxPerDay(500)},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			h := newLicensedHarness(t, tc.opts...)
			staff := h.actor(t, fixtures.StaffEnrolledEmail)

			state, err := staff.StaffInstanceGetState(t.Context())

			require.NoError(t, err)
			require.True(t, state.DefaultSendCap.IsSet(), "an Instance with Send caps shows the default")
			assert.Equal(t, tc.perDay, state.DefaultSendCap.Value.PerDay)
		})
	}
}

// The default has its own GET.
func TestTheDefaultSendCapHasItsOwnRead(t *testing.T) {
	tests := map[string]struct {
		opts   []testhelper.Option
		perDay staffapi.NilMaxPerDay
	}{
		"none":             {perDay: staffapi.NilMaxPerDay{Null: true}},
		"a stored default": {opts: []testhelper.Option{testhelper.WithDefaultSendCap(500)}, perDay: staffapi.NewNilMaxPerDay(500)},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			h := newLicensedHarness(t, tc.opts...)
			staff := h.actor(t, fixtures.StaffEnrolledEmail)

			own, err := staff.StaffInstanceGetDefaultSendCap(t.Context())

			require.NoError(t, err)
			assert.Equal(t, tc.perDay, own.PerDay)
		})
	}
}

func TestTheInstanceAuditLogIsReadPageByPageNewestFirst(t *testing.T) {
	newestFirst := slices.Clone(fixtureSendCapLog())
	slices.Reverse(newestFirst)
	for page, want := range map[int32][]staffAudit{1: newestFirst[:2], 2: newestFirst[2:]} {
		t.Run(fmt.Sprint("page ", page), func(t *testing.T) {
			h := newLicensedHarness(t)
			staff := h.actor(t, fixtures.StaffEnrolledEmail)
			params := staffapi.StaffInstanceListAuditEntriesParams{
				Action: staffapi.NewOptString(defaultSendCapChange), PageSize: staffapi.NewOptInt32(2), Page: staffapi.NewOptInt32(page),
			}

			got, err := staff.StaffInstanceListAuditEntries(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, int32(3), got.TotalItems, "every page carries the total of the action")
			assert.Equal(t, int32(2), got.TotalPages)
			entries := lo.Map(got.Items, func(e staffapi.StaffInstanceAuditEntryResource, _ int) staffAudit {
				return staffAudit{By: testhelper.Key(e.Actor.Value.ID), Diff: lo.MapValues(e.Diff, func(raw jx.Raw, _ string) any { return testhelper.JSONValue[any](t, raw) })}
			})
			assert.Equal(t, want, entries)
			emails := lo.Map(got.Items, func(e staffapi.StaffInstanceAuditEntryResource, _ int) staffapi.EmailAddress {
				return e.Actor.Value.Email
			})
			assert.Equal(t, lo.Times(len(want), func(int) staffapi.EmailAddress { return fixtures.StaffEnrolledEmail }), emails)
		})
	}
}

// selfHostedInstances are the self-hosted Instances: the License key makes no difference to Send caps.
func selfHostedInstances() map[string]func(t *testing.T) *harness {
	return map[string]func(t *testing.T) *harness{
		"without a license": func(t *testing.T) *harness {
			t.Helper()
			return newHarness(t)
		},
		"with every feature": func(t *testing.T) *harness {
			t.Helper()
			return newLicensedHarness(t, testhelper.WithMode(config.ModeSelfHosted))
		},
	}
}

// A self-hosted Instance has no Send cap: the default's endpoints are not found whatever the
// License key, and the Instance page has no default to show.
func TestASelfHostedInstanceHasNoDefaultSendCap(t *testing.T) {
	calls := map[string]func(t *testing.T, c *staffapi.Client) error{
		"set": func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			return testhelper.ErrOf(c.StaffInstanceSetDefaultSendCap(t.Context(), &staffapi.StaffDefaultSendCapInput{PerDay: 500}))
		},
		"clear": func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			return testhelper.ErrOf(c.StaffInstanceClearDefaultSendCap(t.Context()))
		},
		"read": func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			return testhelper.ErrOf(c.StaffInstanceGetDefaultSendCap(t.Context()))
		},
	}
	for instance, build := range selfHostedInstances() {
		for name, call := range calls {
			t.Run(name+" "+instance, func(t *testing.T) {
				h := build(t)
				staff := h.actor(t, fixtures.StaffEnrolledEmail)

				err := call(t, staff)

				requireProblem(t, err, http.StatusNotFound)
				perDay := h.defaultSendCap(t)
				assert.Nil(t, perDay)
				recorded := h.auditLog(t, defaultSendCapChange)
				assert.Equal(t, fixtureSendCapLog(), recorded, "the refused call records nothing")
			})
		}
	}
}

func TestASelfHostedInstanceShowsNoDefaultSendCap(t *testing.T) {
	for instance, build := range selfHostedInstances() {
		t.Run(instance, func(t *testing.T) {
			h := build(t)
			staff := h.actor(t, fixtures.StaffEnrolledEmail)

			state, err := staff.StaffInstanceGetState(t.Context())

			require.NoError(t, err)
			assert.False(t, state.DefaultSendCap.IsSet())
		})
	}
}
