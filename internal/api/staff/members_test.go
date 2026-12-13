package staff_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestStaffMemberListRequiresItsOwnPermission(t *testing.T) {
	h := newHarness(t)
	manager := h.console(t)
	reader := h.staffReader(t)

	requireProblem(t, testhelper.ErrOf(h.env.StaffAnonymous(t).StaffMembersList(t.Context())), http.StatusUnauthorized)
	requireProblem(t, testhelper.ErrOf(reader.StaffMembersList(t.Context())), http.StatusForbidden)
	list, err := manager.StaffMembersList(t.Context())
	require.NoError(t, err)
	member := listedStaffMember(t, list, fixtures.StaffAlsoCustomerID)
	assert.EqualValues(t, fixtures.StaffAlsoCustomerEmail, member.Email)
	assert.Contains(t, member.Permissions, staffapi.StaffPermissionSignupItemsRead)
	assert.False(t, member.DisabledAt.IsSet())
}

func TestStaffGrantAndRevocationApplyToAnExistingSession(t *testing.T) {
	h := newHarness(t)
	manager := h.console(t)
	reader := h.staffReader(t)
	grants := staffapi.StaffMembersGrantParams{
		ID: testhelper.EID[staffapi.EntityId](fixtures.StaffAlsoCustomerID), Permission: staffapi.StaffPermissionInstanceAuditLogRead,
	}
	revokes := staffapi.StaffMembersRevokeParams(grants)
	audit := func(client *staffapi.Client) error {
		_, err := client.StaffInstanceListAuditEntries(t.Context(), staffapi.StaffInstanceListAuditEntriesParams{})
		return err
	}

	requireProblem(t, audit(reader), http.StatusForbidden)
	requireProblem(t, reader.StaffMembersGrant(t.Context(), grants), http.StatusForbidden)
	requireProblem(t, reader.StaffMembersRevoke(t.Context(), revokes), http.StatusForbidden)
	require.NoError(t, manager.StaffMembersGrant(t.Context(), grants))
	require.NoError(t, audit(reader))
	requireStaffAccessAudit(t, reader, staffapi.InstanceAuditActionInstanceStaffGrantGrant, fixtures.StaffEnrolledID,
		fmt.Sprintf(`{"id":{"to":%d},"email":{"to":%q},"permission":{"to":"instance_audit_log.read"}}`, fixtures.StaffAlsoCustomerID, fixtures.StaffAlsoCustomerEmail))

	require.NoError(t, manager.StaffMembersGrant(t.Context(), staffapi.StaffMembersGrantParams{
		ID: testhelper.EID[staffapi.EntityId](fixtures.StaffAlsoCustomerID), Permission: staffapi.StaffPermissionStaffGrantsRevoke,
	}))
	require.NoError(t, reader.StaffMembersRevoke(t.Context(), staffapi.StaffMembersRevokeParams{
		ID: testhelper.EID[staffapi.EntityId](fixtures.StaffEnrolledID), Permission: grants.Permission,
	}))
	requireProblem(t, audit(manager), http.StatusForbidden)
	require.NoError(t, audit(reader))

	require.NoError(t, manager.StaffMembersRevoke(t.Context(), revokes))
	requireProblem(t, audit(reader), http.StatusForbidden)

	require.NoError(t, manager.StaffMembersGrant(t.Context(), staffapi.StaffMembersGrantParams{
		ID: testhelper.EID[staffapi.EntityId](fixtures.StaffAlsoCustomerID), Permission: staffapi.StaffPermissionStaffGrantsGrant,
	}))
	requireProblem(t, reader.StaffMembersGrant(t.Context(), staffapi.StaffMembersGrantParams{
		ID: testhelper.EID[staffapi.EntityId](fixtures.StaffJobsReaderID), Permission: staffapi.StaffPermissionInstanceAuditLogRead,
	}), http.StatusForbidden)
}

func TestStaffGrantAndDisableRequireRecentTOTP(t *testing.T) {
	h := newHarness(t)
	manager := h.console(t)
	grant := staffapi.StaffMembersGrantParams{ID: testhelper.EID[staffapi.EntityId](fixtures.StaffAlsoCustomerID), Permission: staffapi.StaffPermissionJobsRead}
	disable := staffapi.StaffMembersDisableParams{ID: testhelper.EID[staffapi.EntityId](fixtures.StaffAlsoCustomerID)}

	h.clock.Advance(5 * time.Minute)
	requireActivityReconfirmation(t, manager.StaffMembersGrant(t.Context(), grant))
	requireActivityReconfirmation(t, manager.StaffMembersDisable(t.Context(), disable))

	confirmed, err := manager.StaffAuthReconfirmTOTP(t.Context(), &staffapi.StaffReconfirmTOTPInput{
		Code: h.code(t, fixtures.StaffEnrolledTotpSecret),
	})
	require.NoError(t, err)
	fresh := h.env.StaffWithToken(t, parseCookie(t, confirmed.SetCookie).Value)
	require.NoError(t, fresh.StaffMembersGrant(t.Context(), grant))
	require.NoError(t, fresh.StaffMembersDisable(t.Context(), disable))
}

func TestDisablingAStaffMemberEndsAllSessionsAndOutstandingLoginChallenges(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	manager := h.console(t)
	first := h.session(t, fixtures.StaffAlsoCustomerEmail, fixtures.StaffAlsoCustomerPassword, fixtures.StaffAlsoCustomerTotpSecret)
	reader := h.env.StaffWithToken(t, first.Value)
	disable := staffapi.StaffMembersDisableParams{ID: testhelper.EID[staffapi.EntityId](fixtures.StaffAlsoCustomerID)}
	requireProblem(t, reader.StaffMembersDisable(t.Context(), disable), http.StatusForbidden)

	require.NoError(t, manager.StaffMembersGrant(t.Context(), staffapi.StaffMembersGrantParams{
		ID: testhelper.EID[staffapi.EntityId](fixtures.StaffAlsoCustomerID), Permission: staffapi.StaffPermissionStaffInvitationsCreate,
	}))
	_, err := reader.StaffInvitationsCreate(t.Context(), &staffapi.StaffInvitationInput{
		Email: "staff-disabled-actor@example.com", Permissions: []staffapi.StaffPermission{},
	})
	require.NoError(t, err)

	before, err := reader.StaffMeGet(t.Context())
	require.NoError(t, err)
	permissions, err := json.Marshal(before.Permissions)
	require.NoError(t, err)

	h.clock.Advance(time.Minute)
	second := h.session(t, fixtures.StaffAlsoCustomerEmail, fixtures.StaffAlsoCustomerPassword, fixtures.StaffAlsoCustomerTotpSecret)
	challenge := h.challenge(t, fixtures.StaffAlsoCustomerEmail, fixtures.StaffAlsoCustomerPassword)
	h.clock.Advance(time.Minute)
	require.NoError(t, manager.StaffMembersDisable(t.Context(), disable))
	requireProblem(t, testhelper.ErrOf(h.me(t, first.Value)), http.StatusUnauthorized)
	requireProblem(t, testhelper.ErrOf(h.me(t, second.Value)), http.StatusUnauthorized)
	requireProblem(t, testhelper.ErrOf(h.passwordStep(t, fixtures.StaffAlsoCustomerEmail, fixtures.StaffAlsoCustomerPassword)), http.StatusUnauthorized)
	requireProblem(t, testhelper.ErrOf(h.secondStep(t, challenge.Challenge, h.code(t, fixtures.StaffAlsoCustomerTotpSecret))), http.StatusUnauthorized)
	requireStaffAccessAudit(t, manager, staffapi.InstanceAuditActionInstanceStaffMemberDisable, fixtures.StaffEnrolledID,
		fmt.Sprintf(`{"id":{"to":%d},"email":{"to":%q},"disabled_at":{"to":%q},"permissions":{"from":%s,"to":[]}}`,
			fixtures.StaffAlsoCustomerID, fixtures.StaffAlsoCustomerEmail, h.clock.Now().Format(time.RFC3339Nano), permissions))

	list, err := manager.StaffMembersList(t.Context())
	require.NoError(t, err)
	disabled := listedStaffMember(t, list, fixtures.StaffAlsoCustomerID)
	assert.EqualValues(t, fixtures.StaffAlsoCustomerEmail, disabled.Email)
	require.True(t, disabled.DisabledAt.IsSet())
	assert.WithinDuration(t, h.clock.Now(), time.Time(disabled.DisabledAt.Value), time.Second)
	assert.Equal(t, before.Permissions, disabled.Permissions)

	entries := auditPage(t, manager, staffapi.StaffInstanceListAuditEntriesParams{
		Action: staffapi.NewOptString(string(staffapi.InstanceAuditActionInstanceStaffInvitationCreate)),
	})
	byThem, found := lo.Find(entries.Items, func(e staffapi.StaffInstanceAuditEntryResource) bool {
		return e.Actor.Value.ID == testhelper.EID[staffapi.EntityId](fixtures.StaffAlsoCustomerID)
	})
	require.True(t, found, "their invitation is in the log")
	assert.EqualValues(t, fixtures.StaffAlsoCustomerEmail, byThem.Actor.Value.Email)
}

func TestPendingInvitationsAndUnconfirmedAccountsDoNotReplaceLastAccessManager(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	manager := h.console(t)
	permissions := []staffapi.StaffPermission{
		staffapi.StaffPermissionStaffInvitationsCreate,
		staffapi.StaffPermissionStaffMembersRead,
		staffapi.StaffPermissionStaffGrantsGrant,
		staffapi.StaffPermissionStaffGrantsRevoke,
	}
	for _, permission := range permissions {
		require.NoError(t, manager.StaffMembersGrant(t.Context(), staffapi.StaffMembersGrantParams{
			ID: testhelper.EID[staffapi.EntityId](fixtures.StaffFreshID), Permission: permission,
		}))
	}
	_, err := manager.StaffInvitationsCreate(t.Context(), &staffapi.StaffInvitationInput{
		Email: "pending-access-manager@example.com", Permissions: permissions,
	})
	require.NoError(t, err)

	requireProblem(t, manager.StaffMembersDisable(t.Context(), staffapi.StaffMembersDisableParams{ID: testhelper.EID[staffapi.EntityId](fixtures.StaffEnrolledID)}), http.StatusConflict)
	for _, permission := range permissions {
		requireProblem(t, manager.StaffMembersRevoke(t.Context(), staffapi.StaffMembersRevokeParams{
			ID: testhelper.EID[staffapi.EntityId](fixtures.StaffEnrolledID), Permission: permission,
		}), http.StatusConflict)
	}
	entries := auditPage(t, manager, staffapi.StaffInstanceListAuditEntriesParams{
		Action: staffapi.NewOptString(string(staffapi.InstanceAuditActionInstanceStaffMemberDisable)),
	})
	assert.Empty(t, entries.Items)
}

func TestConcurrentStaffRevokeAndDisableKeepAnAccessManager(t *testing.T) {
	h := newHarness(t, testhelper.Committed())
	manager := h.console(t)
	other := h.staffReader(t)
	for _, permission := range []staffapi.StaffPermission{
		staffapi.StaffPermissionStaffInvitationsCreate,
		staffapi.StaffPermissionStaffMembersRead,
		staffapi.StaffPermissionStaffGrantsGrant,
		staffapi.StaffPermissionStaffGrantsRevoke,
		staffapi.StaffPermissionStaffMembersDisable,
	} {
		require.NoError(t, manager.StaffMembersGrant(t.Context(), staffapi.StaffMembersGrantParams{
			ID: testhelper.EID[staffapi.EntityId](fixtures.StaffAlsoCustomerID), Permission: permission,
		}))
	}

	errs := h.env.QueueBehindKey(t, staffmembers.AccessLockKey,
		testhelper.Writer{Name: "revoke", Run: func() error {
			return manager.StaffMembersRevoke(t.Context(), staffapi.StaffMembersRevokeParams{
				ID: testhelper.EID[staffapi.EntityId](fixtures.StaffEnrolledID), Permission: staffapi.StaffPermissionStaffMembersRead,
			})
		}},
		testhelper.Writer{Name: "disable", Run: func() error {
			return other.StaffMembersDisable(t.Context(), staffapi.StaffMembersDisableParams{ID: testhelper.EID[staffapi.EntityId](fixtures.StaffAlsoCustomerID)})
		}},
	)
	require.NoError(t, errs["revoke"])
	requireProblem(t, errs["disable"], http.StatusConflict)
	_, err := other.StaffMembersList(t.Context())
	require.NoError(t, err)
	requireStaffAccessAudit(t, manager, staffapi.InstanceAuditActionInstanceStaffGrantRevoke, fixtures.StaffEnrolledID,
		fmt.Sprintf(`{"id":{"to":%d},"email":{"to":%q},"permission":{"from":"staff_members.read"}}`, fixtures.StaffEnrolledID, fixtures.StaffEnrolledEmail))
}

func (h *harness) staffReader(t *testing.T) *staffapi.Client {
	t.Helper()
	token := h.session(t, fixtures.StaffAlsoCustomerEmail, fixtures.StaffAlsoCustomerPassword, fixtures.StaffAlsoCustomerTotpSecret)
	return h.env.StaffWithToken(t, token.Value)
}

func listedStaffMember(t *testing.T, list *staffapi.StaffMemberList, id int64) staffapi.StaffMemberResource {
	t.Helper()
	index := slices.IndexFunc(list.Items, func(member staffapi.StaffMemberResource) bool {
		return testhelper.Key(member.ID) == id
	})
	require.NotEqual(t, -1, index)
	return list.Items[index]
}

func requireStaffAccessAudit(t *testing.T, reader *staffapi.Client, action staffapi.InstanceAuditAction, actorID int64, wantDiff string) {
	t.Helper()
	entries := auditPage(t, reader, staffapi.StaffInstanceListAuditEntriesParams{
		Action: staffapi.NewOptString(string(action)),
	})
	entry := auditEntryWithDiff(t, entries.Items, wantDiff)
	assert.Equal(t, actorID, testhelper.Key(entry.Actor.Value.ID))
	assert.Equal(t, action, entry.Action)
}

// auditEntryWithDiff is the entry whose diff is wantDiff, failing when the log has none: the entry
// the test made is told from the others of its action by what it changed.
func auditEntryWithDiff(t *testing.T, items []staffapi.StaffInstanceAuditEntryResource, wantDiff string) staffapi.StaffInstanceAuditEntryResource {
	t.Helper()
	var want any
	require.NoError(t, json.Unmarshal([]byte(wantDiff), &want))
	entry, found := lo.Find(items, func(e staffapi.StaffInstanceAuditEntryResource) bool {
		raw, err := json.Marshal(e.Diff)
		var got any
		return err == nil && json.Unmarshal(raw, &got) == nil && reflect.DeepEqual(want, got)
	})
	require.True(t, found, "no entry with the diff %s", wantDiff)
	return entry
}
