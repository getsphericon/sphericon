package staff_test

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/staffmember"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/staffpermission"
)

const (
	staffGrant   = "instance.staff_grant_grant"
	staffDisable = "instance.staff_member_disable"
	staffRevoke  = "instance.staff_grant_revoke"
)

// accessManagerGrants are the four grants that together let a Staff member manage access.
func accessManagerGrants() []staffapi.StaffPermission {
	return []staffapi.StaffPermission{
		staffapi.StaffPermissionStaffInvitationsCreate,
		staffapi.StaffPermissionStaffMembersRead,
		staffapi.StaffPermissionStaffGrantsGrant,
		staffapi.StaffPermissionStaffGrantsRevoke,
	}
}

func grantParams(id int64, permission staffapi.StaffPermission) staffapi.StaffMembersGrantParams {
	return staffapi.StaffMembersGrantParams{MemberID: testhelper.EID[staffapi.EntityID](id), Permission: permission}
}

func revokeParams(id int64, permission staffapi.StaffPermission) staffapi.StaffMembersRevokeParams {
	return staffapi.StaffMembersRevokeParams{MemberID: testhelper.EID[staffapi.EntityID](id), Permission: permission}
}

func disableParams(id int64) staffapi.StaffMembersDisableParams {
	return staffapi.StaffMembersDisableParams{MemberID: testhelper.EID[staffapi.EntityID](id)}
}

// namedIn is the values that are one of the named, in their order: a test asserts the rows it
// names, never the whole list of the Instance.
func namedIn[K comparable](values []K, named ...K) []K {
	return lo.Filter(values, func(value K, _ int) bool { return slices.Contains(named, value) })
}

// manager is StaffEnrolled's session, which may manage access, for a module call that sets up the
// state a request starts from.
func (h *harness) manager(t *testing.T) *staffmembers.AuthenticatedSession {
	t.Helper()
	return h.session(t, h.signedIn(t, fixtures.StaffEnrolledEmail))
}

// disable disables the member as StaffEnrolled does.
func (h *harness) disable(t *testing.T, id int64) {
	t.Helper()
	session := h.manager(t)
	// test writes: the disabling is part of the rule under test, what it ends
	require.NoError(t, h.staff().Disable(t.Context(), session, id))
}

func TestTheStaffMemberListShowsEveryMember(t *testing.T) {
	h := newHarness(t)
	manager := h.actor(t, fixtures.StaffEnrolledEmail)

	list, err := manager.StaffMembersList(t.Context())

	require.NoError(t, err)
	listed := lo.Map(list.Items, func(m staffapi.StaffMemberResource, _ int) staffapi.EmailAddress { return m.Email })
	named := []staffapi.EmailAddress{fixtures.StaffEnrolledEmail, fixtures.StaffFreshEmail, fixtures.StaffAlsoCustomerEmail, fixtures.StaffDisabledEmail}
	emails := namedIn(listed, named...)
	assert.ElementsMatch(t, named, emails, "the confirmed, the unconfirmed and the disabled members are all listed")
	members := lo.KeyBy(list.Items, func(m staffapi.StaffMemberResource) int64 { return testhelper.Key(m.ID) })
	also := members[fixtures.StaffAlsoCustomerID]
	assert.ElementsMatch(t, []staffapi.StaffPermission{
		staffapi.StaffPermissionInstanceSettingsRead, staffapi.StaffPermissionSignupItemsRead, staffapi.StaffPermissionWorkspacesRead,
	}, also.Permissions)
	assert.False(t, also.DisabledAt.IsSet())
	assert.True(t, members[fixtures.StaffDisabledID].DisabledAt.IsSet())
}

func TestTheStaffMemberListRequiresItsOwnPermission(t *testing.T) {
	tests := map[string]struct {
		token  func(t *testing.T, h *harness) string
		status int
	}{
		"anonymous": {func(*testing.T, *harness) string { return "" }, http.StatusUnauthorized},
		"without the grant": {func(t *testing.T, h *harness) string {
			t.Helper()
			return h.signedIn(t, fixtures.StaffAlsoCustomerEmail).Value
		}, http.StatusForbidden},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			staff := h.env.StaffWithToken(t, tc.token(t, h))

			_, err := staff.StaffMembersList(t.Context())

			requireProblem(t, err, tc.status)
		})
	}
}

func TestAStaffGrantIsStoredAndRecorded(t *testing.T) {
	h := newHarness(t)
	manager := h.actor(t, fixtures.StaffEnrolledEmail)

	err := manager.StaffMembersGrant(t.Context(), grantParams(fixtures.StaffAlsoCustomerID, staffapi.StaffPermissionInstanceAuditLogRead))

	require.NoError(t, err)
	member := h.member(t, fixtures.StaffAlsoCustomerID)
	assert.Contains(t, member.Permissions, staffpermission.InstanceAuditLogRead)
	recorded := h.auditLog(t, staffGrant)
	want := map[string]any{
		staffmember.FieldID: events.Became(float64(fixtures.StaffAlsoCustomerID)), staffmember.FieldEmail: events.Became(fixtures.StaffAlsoCustomerEmail),
		fieldname.Permission: events.Became("instance_audit_log.read"),
	}
	assert.Equal(t, []staffAudit{{By: fixtures.StaffEnrolledID, Diff: want}}, recorded)
}

func TestAStaffGrantAppliesToAnExistingSession(t *testing.T) {
	h := newHarness(t)
	reader := h.actor(t, fixtures.StaffAlsoCustomerEmail)
	session := h.manager(t)
	// test writes: the grant after the session began is part of the rule under test
	require.NoError(t, h.staff().Grant(t.Context(), session, staffmembers.GrantChange{
		MemberID: fixtures.StaffAlsoCustomerID, Permission: staffpermission.InstanceAuditLogRead,
	}))

	_, err := reader.StaffInstanceListAuditEntries(t.Context(), staffapi.StaffInstanceListAuditEntriesParams{})

	require.NoError(t, err)
}

func TestAStaffRevocationIsStoredAndRecorded(t *testing.T) {
	h := newHarness(t)
	revoker := h.actor(t, fixtures.StaffGrantRevokerEmail)

	err := revoker.StaffMembersRevoke(t.Context(), revokeParams(fixtures.StaffEnrolledID, staffapi.StaffPermissionInstanceAuditLogRead))

	require.NoError(t, err)
	member := h.member(t, fixtures.StaffEnrolledID)
	assert.NotContains(t, member.Permissions, staffpermission.InstanceAuditLogRead)
	recorded := h.auditLog(t, staffRevoke)
	want := map[string]any{
		staffmember.FieldID: events.Became(float64(fixtures.StaffEnrolledID)), staffmember.FieldEmail: events.Became(fixtures.StaffEnrolledEmail),
		fieldname.Permission: map[string]any{events.DiffFrom: "instance_audit_log.read"},
	}
	assert.Equal(t, []staffAudit{{By: fixtures.StaffGrantRevokerID, Diff: want}}, recorded)
}

func TestAStaffRevocationAppliesToAnExistingSession(t *testing.T) {
	h := newHarness(t)
	manager := h.actor(t, fixtures.StaffEnrolledEmail)
	session := h.manager(t)
	// test writes: the revocation after the session began is part of the rule under test
	require.NoError(t, h.staff().Revoke(t.Context(), session, staffmembers.GrantChange{
		MemberID: fixtures.StaffEnrolledID, Permission: staffpermission.InstanceAuditLogRead,
	}))

	_, err := manager.StaffInstanceListAuditEntries(t.Context(), staffapi.StaffInstanceListAuditEntriesParams{})

	requireProblem(t, err, http.StatusForbidden)
}

func TestAStaffMemberCannotChangeGrantsTheyMayNotChange(t *testing.T) {
	tests := map[string]struct {
		email string
		send  func(t *testing.T, c *staffapi.Client) error
	}{
		"granting without staff_grants.grant": {fixtures.StaffAlsoCustomerEmail, func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			return c.StaffMembersGrant(t.Context(), grantParams(fixtures.StaffJobsReaderID, staffapi.StaffPermissionWorkspacesRead))
		}},
		"revoking without the revoke grant": {fixtures.StaffAlsoCustomerEmail, func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			return c.StaffMembersRevoke(t.Context(), revokeParams(fixtures.StaffJobsReaderID, staffapi.StaffPermissionJobsRead))
		}},
		"granting what they do not hold": {fixtures.StaffGrantDelegateEmail, func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			return c.StaffMembersGrant(t.Context(), grantParams(fixtures.StaffJobsReaderID, staffapi.StaffPermissionInstanceAuditLogRead))
		}},
		"disabling without the disable grant": {fixtures.StaffAlsoCustomerEmail, func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			return c.StaffMembersDisable(t.Context(), disableParams(fixtures.StaffJobsReaderID))
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			staff := h.actor(t, tc.email)

			err := tc.send(t, staff)

			requireProblem(t, err, http.StatusForbidden)
			target := h.member(t, fixtures.StaffJobsReaderID)
			assert.Equal(t, []staffpermission.Permission{staffpermission.JobsRead}, target.Permissions)
			assert.Nil(t, target.DisabledAt)
		})
	}
}

func TestTheGrantsOfADisabledStaffMemberCannotChange(t *testing.T) {
	changes := map[string]func(t *testing.T, c *staffapi.Client) error{
		"granting": func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			// test writes: the refused grant is the operation under test
			return c.StaffMembersGrant(t.Context(), grantParams(fixtures.StaffDisabledID, staffapi.StaffPermissionWorkspacesRead))
		},
		"revoking": func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			// test writes: the refused revocation is the operation under test
			return c.StaffMembersRevoke(t.Context(), revokeParams(fixtures.StaffDisabledID, staffapi.StaffPermissionJobsRead))
		},
	}
	for name, change := range changes {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			manager := h.actor(t, fixtures.StaffEnrolledEmail)

			err := change(t, manager)

			requireProblem(t, err, http.StatusConflict)
			member := h.member(t, fixtures.StaffDisabledID)
			assert.Equal(t, []staffpermission.Permission{staffpermission.JobsRead}, member.Permissions)
		})
	}
}

// accessChange is a change of StaffAlsoCustomer's access, and what the member's row holds once it
// is made.
type accessChange struct {
	send              func(t *testing.T, c *staffapi.Client) error
	granted, disabled bool
}

func accessChanges() map[string]accessChange {
	return map[string]accessChange{
		"grant": {granted: true, send: func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			// test writes: the change of access is the operation under test
			return c.StaffMembersGrant(t.Context(), grantParams(fixtures.StaffAlsoCustomerID, staffapi.StaffPermissionJobsRead))
		}},
		"disable": {disabled: true, send: func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			// test writes: the change of access is the operation under test
			return c.StaffMembersDisable(t.Context(), disableParams(fixtures.StaffAlsoCustomerID))
		}},
	}
}

func TestStaffGrantAndDisableRequireRecentTOTP(t *testing.T) {
	for name, change := range accessChanges() {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			manager := h.actor(t, fixtures.StaffEnrolledEmail)
			h.clock.Advance(5 * time.Minute)

			err := change.send(t, manager)

			requireReconfirmation(t, err)
			target := h.member(t, fixtures.StaffAlsoCustomerID)
			assert.NotContains(t, target.Permissions, staffpermission.JobsRead)
			assert.Nil(t, target.DisabledAt)
		})
	}
}

// reconfirmed is the client of the member's session after it confirms its code again.
func (h *harness) reconfirmed(t *testing.T, cookie *http.Cookie, secret string) *staffapi.Client {
	t.Helper()
	// test writes: the reconfirmed session is a credential the test mints, no fixture row can hold it
	fresh, err := h.staff().ReconfirmTOTP(t.Context(), h.session(t, cookie), h.code(t, secret))
	require.NoError(t, err)
	return h.env.StaffWithToken(t, fresh.Value)
}

func TestAReconfirmedSessionMayGrantAndDisable(t *testing.T) {
	for name, change := range accessChanges() {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			cookie := h.signedIn(t, fixtures.StaffEnrolledEmail)
			h.clock.Advance(5 * time.Minute)
			fresh := h.reconfirmed(t, cookie, fixtures.StaffEnrolledTotpSecret)

			err := change.send(t, fresh)

			require.NoError(t, err)
			target := h.member(t, fixtures.StaffAlsoCustomerID)
			assert.Equal(t, change.granted, slices.Contains(target.Permissions, staffpermission.JobsRead))
			assert.Equal(t, change.disabled, target.DisabledAt != nil)
		})
	}
}

func TestDisablingAStaffMemberRetainsTheIdentityAndRecordsIt(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	h.clock.Set(h.clock.Now().Truncate(time.Second))
	manager := h.actor(t, fixtures.StaffEnrolledEmail)
	before := h.member(t, fixtures.StaffAlsoCustomerID)

	err := manager.StaffMembersDisable(t.Context(), disableParams(fixtures.StaffAlsoCustomerID))

	require.NoError(t, err)
	disabled := h.member(t, fixtures.StaffAlsoCustomerID)
	require.NotNil(t, disabled.DisabledAt)
	assert.True(t, disabled.DisabledAt.Equal(h.clock.Now()))
	assert.Equal(t, before.SessionEpoch+1, disabled.SessionEpoch)
	assert.Equal(t, before.Email, disabled.Email)
	assert.Equal(t, before.Permissions, disabled.Permissions)
	recorded := h.auditLog(t, staffDisable)
	permissionsBefore := lo.Map(before.Permissions, func(p staffpermission.Permission, _ int) any { return string(p) })
	want := map[string]any{
		staffmember.FieldID: events.Became(float64(fixtures.StaffAlsoCustomerID)), staffmember.FieldEmail: events.Became(fixtures.StaffAlsoCustomerEmail),
		staffmember.FieldDisabledAt:  events.Became(disabled.DisabledAt.In(h.clock.Now().Location()).Format(time.RFC3339Nano)),
		staffmember.FieldPermissions: events.Change(permissionsBefore, []any{}),
	}
	assert.Equal(t, []staffAudit{{By: fixtures.StaffEnrolledID, Diff: want}}, recorded)
}

func TestADisabledStaffMemberCannotSignIn(t *testing.T) {
	h := newHarness(t)
	anonymous := h.env.StaffAnonymous(t)
	form := &staffapi.StaffLoginInput{Email: fixtures.StaffDisabledEmail, Password: fixtures.StaffDisabledPassword}

	_, err := anonymous.StaffSessionCreate(t.Context(), form)

	requireProblem(t, err, http.StatusUnauthorized)
}

func TestDisablingAStaffMemberEndsTheirSessions(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffAlsoCustomerEmail)
	h.disable(t, fixtures.StaffAlsoCustomerID)

	_, err := staff.StaffMeGet(t.Context())

	requireProblem(t, err, http.StatusUnauthorized)
}

func TestDisablingAStaffMemberEndsTheirOutstandingLoginChallenge(t *testing.T) {
	h := newHarness(t)
	form := &staffapi.StaffSecondFactorInput{
		Challenge: h.loginChallenge(t, fixtures.StaffAlsoCustomerEmail, fixtures.StaffAlsoCustomerPassword),
		Code:      h.code(t, fixtures.StaffAlsoCustomerTotpSecret),
	}
	h.disable(t, fixtures.StaffAlsoCustomerID)
	anonymous := h.env.StaffAnonymous(t)

	_, err := anonymous.StaffSessionSecondFactorCreate(t.Context(), form)

	requireProblem(t, err, http.StatusUnauthorized)
}

// The audit log names the Staff member who made a change after they are disabled.
func TestTheAuditLogKeepsADisabledStaffMembersIdentity(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	// test writes: the invitation and the disabling after it are the rule under test, what the log then names
	_, err := h.staff().IssueInvitation(t.Context(), h.session(t, h.signedIn(t, fixtures.StaffGrantDelegateEmail)), staffmembers.InvitationInput{Email: "invited-by-disabled@example.com"})
	require.NoError(t, err)
	h.disable(t, fixtures.StaffGrantDelegateID)
	manager := h.actor(t, fixtures.StaffEnrolledEmail)
	params := staffapi.StaffInstanceListAuditEntriesParams{
		Action: staffapi.NewOptString(string(staffapi.InstanceAuditActionInstanceStaffInvitationCreate)),
	}

	entries, err := manager.StaffInstanceListAuditEntries(t.Context(), params)

	require.NoError(t, err)
	actors := lo.Map(entries.Items, func(e staffapi.StaffInstanceAuditEntryResource, _ int) staffapi.EmailAddress {
		return e.Actor.Value.Email
	})
	assert.Equal(t, []staffapi.EmailAddress{fixtures.StaffGrantDelegateEmail}, actors)
}

// Neither a pending invitation, an account that never confirmed its authenticator
// (StaffUnconfirmedManager) nor a disabled one (StaffDisabledManager) stands in for the last member
// who can manage access.
func TestTheLastAccessManagerIsKept(t *testing.T) {
	changes := map[string]func(t *testing.T, c *staffapi.Client) error{
		"disabled": func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			return c.StaffMembersDisable(t.Context(), disableParams(fixtures.StaffEnrolledID))
		},
	}
	for _, permission := range accessManagerGrants() {
		changes["losing "+string(permission)] = func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			return c.StaffMembersRevoke(t.Context(), revokeParams(fixtures.StaffEnrolledID, permission))
		}
	}
	for name, change := range changes {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, testhelper.WithoutSystemSender())
			// test writes: the pending invitation with every manager grant is part of the rule under test
			_, err := h.staff().IssueInvitation(t.Context(), h.manager(t), staffmembers.InvitationInput{
				Email: "pending-access-manager@example.com", Permissions: []staffpermission.Permission{
					staffpermission.StaffInvitationsCreate, staffpermission.StaffMembersRead,
					staffpermission.StaffGrantsGrant, staffpermission.StaffGrantsRevoke,
				},
			})
			require.NoError(t, err)
			manager := h.actor(t, fixtures.StaffEnrolledEmail)
			before := h.member(t, fixtures.StaffEnrolledID)

			err = change(t, manager)

			requireProblem(t, err, http.StatusConflict)
			after := h.member(t, fixtures.StaffEnrolledID)
			assert.Equal(t, before.Permissions, after.Permissions)
			assert.Nil(t, after.DisabledAt)
			recorded := h.auditLog(t, staffDisable)
			assert.Empty(t, recorded)
			revoked := h.auditLog(t, staffRevoke)
			assert.Empty(t, revoked)
		})
	}
}
