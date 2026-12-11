package staff_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/staffinvitation"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func staffInvitationToken(t *testing.T, issued *staffapi.StaffInvitationIssued) string {
	t.Helper()
	require.True(t, issued.ActivationUrl.IsSet())
	link, err := url.Parse(issued.ActivationUrl.Value)
	require.NoError(t, err)
	assert.Equal(t, "/console/activate", link.Path)
	assert.NotEmpty(t, link.Fragment)
	return link.Fragment
}

func TestStaffCanIssueAnInvitationAndCopyItsLink(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	actor := h.session(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword, fixtures.StaffEnrolledTotpSecret)
	inviter := h.env.StaffWithToken(t, actor.Value)
	anonymous := h.env.StaffAnonymous(t)
	req := &staffapi.StaffInvitationInput{Email: "Invitee@example.com", Permissions: []staffapi.StaffPermission{}}
	requireProblem(t, errOf(anonymous.StaffInvitationsCreate(t.Context(), req)), http.StatusUnauthorized)

	issued, err := inviter.StaffInvitationsCreate(t.Context(), req)
	require.NoError(t, err)
	assert.EqualValues(t, "invitee@example.com", issued.Invitation.Email)
	assert.Equal(t, staffapi.StaffInvitationDeliveryCopy, issued.Delivery)
	assert.Equal(t, staffapi.StaffInvitationDeliveryStatusCopy, issued.Invitation.DeliveryStatus)
	expires := time.Time(issued.Invitation.ExpiresAt)
	expectedExpiry := h.clock.Now().Add(24 * time.Hour).Truncate(time.Second)
	assert.WithinDuration(t, expectedExpiry, expires, 0)
	token := staffInvitationToken(t, issued)
	duplicate := &staffapi.StaffInvitationInput{Email: "INVITEE@example.com", Permissions: []staffapi.StaffPermission{}}
	requireProblem(t, errOf(inviter.StaffInvitationsCreate(t.Context(), duplicate)), http.StatusConflict)

	list, err := inviter.StaffInvitationsList(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []staffapi.StaffInvitationResource{issued.Invitation}, list.Items)
	inspect := &staffapi.StaffInvitationLinkInput{Token: token}
	recipient, err := anonymous.StaffActivationInspect(t.Context(), inspect)
	require.NoError(t, err)
	assert.EqualValues(t, "invitee@example.com", recipient.Email)

	entries := auditPage(t, inviter, staffapi.StaffInstanceListAuditEntriesParams{
		Action: staffapi.NewOptString(string(staffapi.InstanceAuditActionInstanceStaffInvitationCreate)),
	})
	require.NotEmpty(t, entries.Items)
	entry := entries.Items[0]
	assert.Equal(t, testhelper.EID[staffapi.EntityId](fixtures.StaffEnrolledID), entry.Actor.Value.ID)
	assert.Equal(t, staffapi.InstanceAuditActionInstanceStaffInvitationCreate, entry.Action)
	audit, err := json.Marshal(entry.Diff)
	require.NoError(t, err)
	assert.JSONEq(t, `{"id":{"to":`+strconv.FormatInt(testhelper.Key(issued.Invitation.ID), 10)+`},"email":{"to":"invitee@example.com"},"permissions":{"to":[]}}`, string(audit))
}

func TestStaffInvitationRestartAndActivationRequireTOTP(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	actor := h.session(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword, fixtures.StaffEnrolledTotpSecret)
	email := "new-staff@example.com"
	password := "a password set by the new Staff member"
	inviter := h.env.StaffWithToken(t, actor.Value)
	issued, err := inviter.StaffInvitationsCreate(t.Context(), &staffapi.StaffInvitationInput{Email: staffapi.EmailAddress(email), Permissions: []staffapi.StaffPermission{staffapi.StaffPermissionJobsRead}})
	require.NoError(t, err)
	token := staffInvitationToken(t, issued)
	anonymous := h.env.StaffAnonymous(t)
	recipient, err := anonymous.StaffActivationInspect(t.Context(), &staffapi.StaffInvitationLinkInput{Token: token})
	require.NoError(t, err)
	assert.EqualValues(t, email, recipient.Email)

	start := &staffapi.StaffActivationStartInput{Token: token, Password: password}
	earlier, err := anonymous.StaffActivationStart(t.Context(), start)
	require.NoError(t, err)
	requireProblem(t, errOf(h.passwordStep(t, email, password)), http.StatusUnauthorized)

	later, err := anonymous.StaffActivationStart(t.Context(), start)
	require.NoError(t, err)
	earlierCode := h.code(t, earlier.Enrolment.Secret)
	stale := &staffapi.StaffActivationConfirmInput{Challenge: earlier.Challenge, Code: earlierCode}
	requireProblem(t, errOf(anonymous.StaffActivationConfirm(t.Context(), stale)), http.StatusUnauthorized)

	confirm := &staffapi.StaffActivationConfirmInput{Challenge: later.Challenge, Code: "invalid"}
	requireProblem(t, errOf(anonymous.StaffActivationConfirm(t.Context(), confirm)), http.StatusUnauthorized)
	confirm.Code = h.code(t, later.Enrolment.Secret)
	active, err := anonymous.StaffActivationConfirm(t.Context(), confirm)
	require.NoError(t, err)
	assert.EqualValues(t, email, active.Response.Email)
	cookie := parseCookie(t, active.SetCookie)
	member, err := h.me(t, cookie.Value)
	require.NoError(t, err)
	assert.EqualValues(t, email, member.Email)
	assert.Equal(t, []staffapi.StaffPermission{staffapi.StaffPermissionJobsRead}, member.Permissions)
	requireProblem(t, errOf(anonymous.StaffActivationConfirm(t.Context(), confirm)), http.StatusUnauthorized)
	requireProblem(t, errOf(anonymous.StaffActivationInspect(t.Context(), &staffapi.StaffInvitationLinkInput{Token: token})), http.StatusBadRequest)

	next := h.challenge(t, email, password)
	assert.Equal(t, staffapi.StaffLoginOutcomeChallenge, next.Outcome)
	requireProblem(t, errOf(h.secondStep(t, next.Challenge, confirm.Code)), http.StatusUnauthorized)
	h.clock.Advance(time.Minute)
	nextCode := h.code(t, later.Enrolment.Secret)
	_, err = h.secondStep(t, next.Challenge, nextCode)
	require.NoError(t, err)
}

func TestStaffInvitationReissueAndCancellationInvalidateActivation(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	actor := h.session(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword, fixtures.StaffEnrolledTotpSecret)
	inviter := h.env.StaffWithToken(t, actor.Value)
	anonymous := h.env.StaffAnonymous(t)
	email := "invite-cancel@example.com"
	issued, err := inviter.StaffInvitationsCreate(t.Context(), &staffapi.StaffInvitationInput{
		Email:       staffapi.EmailAddress(email),
		Permissions: []staffapi.StaffPermission{staffapi.StaffPermissionJobsRead},
	})
	require.NoError(t, err)
	token := staffInvitationToken(t, issued)
	start := staffapi.StaffActivationStartInput{Token: token, Password: "an activation password"}
	first, err := anonymous.StaffActivationStart(t.Context(), &start)
	require.NoError(t, err)

	reissued, err := inviter.StaffInvitationsReissue(t.Context(), staffapi.StaffInvitationsReissueParams{ID: issued.Invitation.ID})
	require.NoError(t, err)
	assert.Equal(t, issued.Invitation.ID, reissued.Invitation.ID)
	assert.Equal(t, issued.Invitation.Email, reissued.Invitation.Email)
	assert.Equal(t, issued.Invitation.Permissions, reissued.Invitation.Permissions)
	requireProblem(t, errOf(anonymous.StaffActivationStart(t.Context(), &start)), http.StatusBadRequest)
	firstCode := h.code(t, first.Enrolment.Secret)
	stale := &staffapi.StaffActivationConfirmInput{Challenge: first.Challenge, Code: firstCode}
	requireProblem(t, errOf(anonymous.StaffActivationConfirm(t.Context(), stale)), http.StatusUnauthorized)

	start.Token = staffInvitationToken(t, reissued)
	second, err := anonymous.StaffActivationStart(t.Context(), &start)
	require.NoError(t, err)
	err = inviter.StaffInvitationsCancel(t.Context(), staffapi.StaffInvitationsCancelParams{ID: issued.Invitation.ID})
	require.NoError(t, err)
	secondCode := h.code(t, second.Enrolment.Secret)
	canceled := &staffapi.StaffActivationConfirmInput{Challenge: second.Challenge, Code: secondCode}
	requireProblem(t, errOf(anonymous.StaffActivationConfirm(t.Context(), canceled)), http.StatusUnauthorized)
	requireProblem(t, errOf(anonymous.StaffActivationStart(t.Context(), &start)), http.StatusBadRequest)
	requireProblem(t, errOf(h.passwordStep(t, email, start.Password)), http.StatusUnauthorized)
	list, err := inviter.StaffInvitationsList(t.Context())
	require.NoError(t, err)
	assert.Empty(t, list.Items)
}

func TestStaffReissuingAnInvitationChecksFreshTOTPAfterWaitingForDelivery(t *testing.T) {
	h := newHarness(t, testhelper.Committed(), testhelper.WithoutSystemSender())
	session := h.session(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword, fixtures.StaffEnrolledTotpSecret)
	inviter := h.env.StaffWithToken(t, session.Value)
	issued, err := inviter.StaffInvitationsCreate(t.Context(), &staffapi.StaffInvitationInput{
		Email:       "waiting-invitation@example.com",
		Permissions: []staffapi.StaffPermission{staffapi.StaffPermissionJobsRead},
	})
	require.NoError(t, err)

	// Delivery holds this row across the send. Make reissue wait on it until the confirmation expires.
	tx, err := h.env.DB.Tx(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback() })
	_, err = tx.StaffInvitation.Query().Where(staffinvitation.ID(testhelper.Key(issued.Invitation.ID))).ForUpdate().Only(t.Context())
	require.NoError(t, err)
	errs := h.env.QueueBehind(t, func() {
		h.clock.Advance(6 * time.Minute)
		require.NoError(t, tx.Commit())
	}, testhelper.Writer{Name: "reissue", Run: func() error {
		return errOf(inviter.StaffInvitationsReissue(t.Context(), staffapi.StaffInvitationsReissueParams{ID: issued.Invitation.ID}))
	}})
	refusal := requireProblem(t, errs["reissue"], http.StatusForbidden)
	assert.Equal(t, staffapi.ProblemCodeStaffTotpReconfirmationRequired, refusal.Code)
	list, err := inviter.StaffInvitationsList(t.Context())
	require.NoError(t, err)
	assert.Contains(t, list.Items, issued.Invitation)
}

func TestStaffInvitationExpiresDuringAnActivationAttempt(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	actor := h.session(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword, fixtures.StaffEnrolledTotpSecret)
	inviter := h.env.StaffWithToken(t, actor.Value)
	anonymous := h.env.StaffAnonymous(t)
	invited, err := inviter.StaffInvitationsCreate(t.Context(), &staffapi.StaffInvitationInput{Email: "invite-expiry@example.com", Permissions: []staffapi.StaffPermission{}})
	require.NoError(t, err)
	token := staffInvitationToken(t, invited)
	h.clock.Advance(24*time.Hour - time.Minute)
	start := &staffapi.StaffActivationStartInput{Token: token, Password: "an activation password"}
	attempt, err := anonymous.StaffActivationStart(t.Context(), start)
	require.NoError(t, err)
	h.clock.Advance(time.Minute)
	code := h.code(t, attempt.Enrolment.Secret)
	confirm := &staffapi.StaffActivationConfirmInput{Challenge: attempt.Challenge, Code: code}
	requireProblem(t, errOf(anonymous.StaffActivationConfirm(t.Context(), confirm)), http.StatusUnauthorized)
	requireProblem(t, errOf(anonymous.StaffActivationStart(t.Context(), start)), http.StatusBadRequest)
}

func TestOnlyOneCompetingStaffActivationConsumesTheInvitation(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender(), testhelper.Committed())
	actor := h.session(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword, fixtures.StaffEnrolledTotpSecret)
	inviter := h.env.StaffWithToken(t, actor.Value)
	anonymous := h.env.StaffAnonymous(t)
	invited, err := inviter.StaffInvitationsCreate(t.Context(), &staffapi.StaffInvitationInput{Email: "invite-race@example.com", Permissions: []staffapi.StaffPermission{}})
	require.NoError(t, err)
	token := staffInvitationToken(t, invited)
	start := &staffapi.StaffActivationStartInput{Token: token, Password: "an activation password"}
	attempt, err := anonymous.StaffActivationStart(t.Context(), start)
	require.NoError(t, err)
	code := h.code(t, attempt.Enrolment.Secret)
	confirm := &staffapi.StaffActivationConfirmInput{Challenge: attempt.Challenge, Code: code}
	activate := func() error {
		_, err := anonymous.StaffActivationConfirm(t.Context(), confirm)
		return err
	}
	errs := h.env.QueueBehindKey(t, staffmembers.AccessLockKey,
		testhelper.Writer{Name: "first", Run: activate},
		testhelper.Writer{Name: "second", Run: activate})
	require.NoError(t, errs["first"])
	requireProblem(t, errs["second"], http.StatusUnauthorized)
}

func TestStaffInvitationActionsAndInitialGrantsAreIndependentlyAuthorized(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	actor := h.session(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword, fixtures.StaffEnrolledTotpSecret)
	inviter := h.env.StaffWithToken(t, actor.Value)
	readerCookie := h.session(t, fixtures.StaffAlsoCustomerEmail, fixtures.StaffAlsoCustomerPassword, fixtures.StaffAlsoCustomerTotpSecret)
	reader := h.env.StaffWithToken(t, readerCookie.Value)
	anonymous := h.env.StaffAnonymous(t)
	req := &staffapi.StaffInvitationInput{Email: "limited-staff@example.com", Permissions: []staffapi.StaffPermission{
		staffapi.StaffPermissionStaffInvitationsCreate,
		staffapi.StaffPermissionStaffGrantsGrant,
	}}
	requireProblem(t, errOf(reader.StaffInvitationsCreate(t.Context(), req)), http.StatusForbidden)
	invited, err := inviter.StaffInvitationsCreate(t.Context(), req)
	require.NoError(t, err)
	requireProblem(t, errOf(reader.StaffInvitationsList(t.Context())), http.StatusForbidden)
	requireProblem(t, reader.StaffInvitationsCancel(t.Context(), staffapi.StaffInvitationsCancelParams{ID: invited.Invitation.ID}), http.StatusForbidden)
	requireProblem(t, errOf(reader.StaffInvitationsReissue(t.Context(), staffapi.StaffInvitationsReissueParams{ID: invited.Invitation.ID})), http.StatusForbidden)
	token := staffInvitationToken(t, invited)
	start := &staffapi.StaffActivationStartInput{Token: token, Password: "an activation password"}
	attempt, err := anonymous.StaffActivationStart(t.Context(), start)
	require.NoError(t, err)
	code := h.code(t, attempt.Enrolment.Secret)
	activated, err := anonymous.StaffActivationConfirm(t.Context(), &staffapi.StaffActivationConfirmInput{Challenge: attempt.Challenge, Code: code})
	require.NoError(t, err)
	cookie := parseCookie(t, activated.SetCookie)
	limited := h.env.StaffWithToken(t, cookie.Value)
	outsideGrants := &staffapi.StaffInvitationInput{Email: "outside-grants@example.com", Permissions: []staffapi.StaffPermission{staffapi.StaffPermissionJobsRead}}
	requireProblem(t, errOf(limited.StaffInvitationsCreate(t.Context(), outsideGrants)), http.StatusForbidden)

	h.clock.Advance(5 * time.Minute)
	problem := requireProblem(t, errOf(inviter.StaffInvitationsCreate(t.Context(), outsideGrants)), http.StatusForbidden)
	assert.Equal(t, staffapi.ProblemCodeStaffTotpReconfirmationRequired, problem.Code)
	newCode := h.code(t, fixtures.StaffEnrolledTotpSecret)
	confirmed, err := inviter.StaffAuthReconfirmTOTP(t.Context(), &staffapi.StaffReconfirmTOTPInput{Code: newCode})
	require.NoError(t, err)
	fresh := parseCookie(t, confirmed.SetCookie)
	_, err = h.env.StaffWithToken(t, fresh.Value).StaffInvitationsCreate(t.Context(), outsideGrants)
	require.NoError(t, err)
}

func TestStaffInvitationsMailOnlyTheCurrentLink(t *testing.T) {
	h := newHarness(t)
	actor := h.session(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword, fixtures.StaffEnrolledTotpSecret)
	inviter := h.env.StaffWithToken(t, actor.Value)
	anonymous := h.env.StaffAnonymous(t)
	const email = "invitation-mail@example.com"
	issued, err := inviter.StaffInvitationsCreate(t.Context(), &staffapi.StaffInvitationInput{
		Email: email, Permissions: []staffapi.StaffPermission{},
	})
	require.NoError(t, err)
	assert.Equal(t, staffapi.StaffInvitationDeliveryEmail, issued.Delivery)
	assert.Equal(t, staffapi.StaffInvitationDeliveryStatusQueued, issued.Invitation.DeliveryStatus)
	assert.False(t, issued.ActivationUrl.IsSet())
	first := staffInvitationMailToken(t, h, email)

	second, err := inviter.StaffInvitationsReissue(t.Context(), staffapi.StaffInvitationsReissueParams{ID: issued.Invitation.ID})
	require.NoError(t, err)
	assert.Equal(t, staffapi.StaffInvitationDeliveryEmail, second.Delivery)
	assert.False(t, second.ActivationUrl.IsSet())
	latest, err := inviter.StaffInvitationsReissue(t.Context(), staffapi.StaffInvitationsReissueParams{ID: issued.Invitation.ID})
	require.NoError(t, err)
	assert.Equal(t, issued.Invitation.ID, latest.Invitation.ID)
	assert.Equal(t, staffapi.StaffInvitationDeliveryEmail, latest.Delivery)

	mails := h.env.SystemMail.To(email)
	require.Equal(t, []string{staffInvitationSubject, staffInvitationSubject}, invitationMailSubjects(mails), "issuing and reissuing mail the current link only")
	current := invitationMailLink(t, mails[1].Text).Fragment
	assert.NotEqual(t, first, current)
	requireProblem(t, errOf(anonymous.StaffActivationInspect(t.Context(), &staffapi.StaffInvitationLinkInput{Token: first})), http.StatusBadRequest)
	recipient, err := anonymous.StaffActivationInspect(t.Context(), &staffapi.StaffInvitationLinkInput{Token: current})
	require.NoError(t, err)
	assert.EqualValues(t, email, recipient.Email)

	entries := auditPage(t, inviter, staffapi.StaffInstanceListAuditEntriesParams{
		Action: staffapi.NewOptString(string(staffapi.InstanceAuditActionInstanceStaffInvitationReissue)),
	})
	require.NotEmpty(t, entries.Items)
	audit, err := json.Marshal(entries.Items)
	require.NoError(t, err)
	assert.NotContains(t, string(audit), current)
}

func staffInvitationMailToken(t *testing.T, h *harness, email string) string {
	t.Helper()
	mail := h.env.SystemMail.To(email)
	require.Equal(t, []string{staffInvitationSubject}, invitationMailSubjects(mail))
	return invitationMailLink(t, mail[0].Text).Fragment
}

const staffInvitationSubject = "You're invited to join Staff on Sphericon"

func invitationMailSubjects(messages []messaging.EmailMessage) []string {
	return lo.Map(messages, func(message messaging.EmailMessage, _ int) string { return message.Subject })
}

func invitationMailLink(t *testing.T, body string) *url.URL {
	t.Helper()
	_, rest, found := strings.Cut(body, "\n\n")
	require.True(t, found, "the invitation email includes the activation link")
	address, _, _ := strings.Cut(rest, "\n\n")
	link, err := url.Parse(strings.TrimSpace(address))
	require.NoError(t, err)
	assert.Equal(t, "/console/activate", link.Path)
	require.NotEmpty(t, link.Fragment)
	return link
}

func TestStaffInvitationDeliveryFailureIsVisibleAndRetriesTheSameInvitation(t *testing.T) {
	h := newHarness(t, testhelper.Committed())
	session := h.session(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword, fixtures.StaffEnrolledTotpSecret)
	// Give the inviter no access to the Job queue. The original Staff member retries jobs.
	operator := h.env.StaffWithToken(t, session.Value)
	const delegated = "invitation-manager@example.com"
	_, err := operator.StaffInvitationsCreate(t.Context(), &staffapi.StaffInvitationInput{
		Email: delegated, Permissions: []staffapi.StaffPermission{
			staffapi.StaffPermissionStaffInvitationsRead,
			staffapi.StaffPermissionStaffInvitationsCreate,
		},
	})
	require.NoError(t, err)
	token := staffInvitationMailToken(t, h, delegated)
	anonymous := h.env.StaffAnonymous(t)
	attempt, err := anonymous.StaffActivationStart(t.Context(), &staffapi.StaffActivationStartInput{
		Token: token, Password: "a password for the delegated invitation manager",
	})
	require.NoError(t, err)
	active, err := anonymous.StaffActivationConfirm(t.Context(), &staffapi.StaffActivationConfirmInput{
		Challenge: attempt.Challenge, Code: h.code(t, attempt.Enrolment.Secret),
	})
	require.NoError(t, err)
	delegatedSession := parseCookie(t, active.SetCookie)
	inviter := h.env.StaffWithToken(t, delegatedSession.Value)
	denied := jobsUI(t, h.env.Server, delegatedSession, http.MethodGet, "/staff/jobs/api/jobs")
	assert.Equal(t, http.StatusForbidden, denied.Code)
	const email = "invite-retry@example.com"
	issued, err := inviter.StaffInvitationsCreate(t.Context(), &staffapi.StaffInvitationInput{
		Email: email, Permissions: []staffapi.StaffPermission{},
	})
	require.NoError(t, err)
	h.env.SystemMail.SetErr(errors.New("provider diagnostic could echo the activation link"))
	assert.Empty(t, h.env.SystemMail.To(email))

	pendingFailure, err := inviter.StaffInvitationsList(t.Context())
	require.NoError(t, err)
	failed := issued.Invitation
	failed.DeliveryStatus = staffapi.StaffInvitationDeliveryStatusFailed
	assert.Equal(t, []staffapi.StaffInvitationResource{failed}, pendingFailure.Items)

	list, err := operator.StaffJobsList(t.Context(), staffapi.StaffJobsListParams{State: staffapi.NewOptString("retryable")})
	require.NoError(t, err)
	index := slices.IndexFunc(list.Items, func(row staffapi.StaffJob) bool { return row.Kind == (staffmembers.DeliverInvitationArgs{}).Kind() })
	require.NotEqual(t, -1, index, "the job queue lists the failed invitation send")
	id := list.Items[index].ID
	detail, err := operator.StaffJobsGet(t.Context(), staffapi.StaffJobsGetParams{ID: id})
	require.NoError(t, err)
	diagnostic, err := json.Marshal(detail)
	require.NoError(t, err)
	assert.NotContains(t, string(diagnostic), "staff invitation delivery failed at the System sender")
	assert.NotContains(t, string(diagnostic), "provider diagnostic")
	assert.NotContains(t, string(diagnostic), "/console/activate")

	h.env.SystemMail.SetErr(nil)
	require.NoError(t, operator.StaffJobsRetry(t.Context(), staffapi.StaffJobsRetryParams{ID: id}))
	token = staffInvitationMailToken(t, h, email)
	assert.NotContains(t, string(diagnostic), token)
	recipient, err := h.env.StaffAnonymous(t).StaffActivationInspect(t.Context(), &staffapi.StaffInvitationLinkInput{Token: token})
	require.NoError(t, err)
	assert.EqualValues(t, email, recipient.Email)
	pending, err := inviter.StaffInvitationsList(t.Context())
	require.NoError(t, err)
	sent := issued.Invitation
	sent.DeliveryStatus = staffapi.StaffInvitationDeliveryStatusSent
	assert.Equal(t, []staffapi.StaffInvitationResource{sent}, pending.Items)
}

func TestStaffInvitationDeliverySkipsCanceledAndExpiredLinks(t *testing.T) {
	h := newHarness(t)
	session := h.session(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword, fixtures.StaffEnrolledTotpSecret)
	inviter := h.env.StaffWithToken(t, session.Value)
	const canceled = "invite-mail-canceled@example.com"
	const expired = "invite-mail-expired@example.com"
	cancelling, err := inviter.StaffInvitationsCreate(t.Context(), &staffapi.StaffInvitationInput{
		Email: canceled, Permissions: []staffapi.StaffPermission{},
	})
	require.NoError(t, err)
	err = inviter.StaffInvitationsCancel(t.Context(), staffapi.StaffInvitationsCancelParams{ID: cancelling.Invitation.ID})
	require.NoError(t, err)
	assert.Empty(t, h.env.SystemMail.To(canceled))
	_, err = inviter.StaffInvitationsCreate(t.Context(), &staffapi.StaffInvitationInput{
		Email: expired, Permissions: []staffapi.StaffPermission{},
	})
	require.NoError(t, err)
	h.clock.Advance(24 * time.Hour)
	assert.Empty(t, h.env.SystemMail.To(expired))
}
