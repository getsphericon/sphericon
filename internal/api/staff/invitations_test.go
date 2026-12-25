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
	require.True(t, issued.ActivationURL.IsSet())
	link, err := url.Parse(issued.ActivationURL.Value)
	require.NoError(t, err)
	assert.Equal(t, "/console/activate", link.Path)
	assert.NotEmpty(t, link.Fragment)
	return link.Fragment
}

// invite issues an invitation of email with permissions through c.
func invite(t *testing.T, c *staffapi.Client, email string, permissions ...staffapi.StaffPermission) *staffapi.StaffInvitationIssued {
	t.Helper()
	// test writes: issuing the Staff invitation is the operation under test: every caller asserts the link, its delivery, its lapse or its cancellation
	issued, err := c.StaffInvitationsCreate(t.Context(), &staffapi.StaffInvitationInput{
		Email: staffapi.EmailAddress(email), Permissions: append([]staffapi.StaffPermission{}, permissions...),
	})
	require.NoError(t, err)
	return issued
}

// activate runs the whole activation of the invitation behind token: the password, the code of the
// enrolment and the confirmation. It returns the session cookie of the new Staff member.
func (h *harness) activate(t *testing.T, token, password string) *http.Cookie {
	t.Helper()
	anonymous := h.env.StaffAnonymous(t)
	// test writes: the activation of the invitation is the operation under test of its caller: it asserts that the session it opens holds only the grants the invitation carried
	attempt, err := anonymous.StaffActivationCreate(t.Context(), &staffapi.StaffActivationStartInput{Token: token, Password: password})
	require.NoError(t, err)
	// test writes: the activation of the invitation is the operation under test of its caller: it asserts that the session it opens holds only the grants the invitation carried
	active, err := anonymous.StaffActivationConfirmationCreate(t.Context(), &staffapi.StaffActivationConfirmInput{
		Challenge: attempt.Challenge, Code: h.code(t, attempt.Enrolment.Secret),
	})
	require.NoError(t, err)
	return parseCookie(t, active.SetCookie)
}

func TestStaffCanIssueAnInvitationAndCopyItsLink(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	inviter := h.console(t)
	anonymous := h.env.StaffAnonymous(t)
	req := &staffapi.StaffInvitationInput{Email: "Invitee@example.com", Permissions: []staffapi.StaffPermission{}}
	requireProblem(t, testhelper.ErrOf(anonymous.StaffInvitationsCreate(t.Context(), req)), http.StatusUnauthorized)

	issued, err := inviter.StaffInvitationsCreate(t.Context(), req)
	require.NoError(t, err)
	assert.EqualValues(t, "invitee@example.com", issued.Invitation.Email)
	assert.Equal(t, staffapi.StaffInvitationDeliveryCopy, issued.Delivery)
	assert.Equal(t, staffapi.StaffInvitationDeliveryStateCopy, issued.Invitation.DeliveryState)
	expires := time.Time(issued.Invitation.ExpiresAt)
	expectedExpiry := h.clock.Now().Add(24 * time.Hour).Truncate(time.Second)
	assert.WithinDuration(t, expectedExpiry, expires, 0)
	token := staffInvitationToken(t, issued)
	duplicate := &staffapi.StaffInvitationInput{Email: "INVITEE@example.com", Permissions: []staffapi.StaffPermission{}}
	requireProblem(t, testhelper.ErrOf(inviter.StaffInvitationsCreate(t.Context(), duplicate)), http.StatusConflict)

	list, err := inviter.StaffInvitationsList(t.Context())
	require.NoError(t, err)
	assert.Contains(t, list.Items, issued.Invitation)
	inspect := &staffapi.StaffInvitationLinkInput{Token: token}
	recipient, err := anonymous.StaffActivationLookupCreate(t.Context(), inspect)
	require.NoError(t, err)
	assert.EqualValues(t, "invitee@example.com", recipient.Email)

	entries := auditPage(t, inviter, staffapi.StaffInstanceListAuditEntriesParams{
		Action: staffapi.NewOptString(string(staffapi.InstanceAuditActionInstanceStaffInvitationCreate)),
	})
	entry := auditEntryWithDiff(t, entries.Items, `{"id":{"to":`+strconv.FormatInt(testhelper.Key(issued.Invitation.ID), 10)+`},"email":{"to":"invitee@example.com"},"permissions":{"to":[]}}`)
	assert.Equal(t, testhelper.EID[staffapi.EntityID](fixtures.StaffEnrolledID), entry.Actor.Value.ID)
	assert.Equal(t, staffapi.InstanceAuditActionInstanceStaffInvitationCreate, entry.Action)
}

func TestStaffInvitationRestartAndActivationRequireTOTP(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	email := "new-staff@example.com"
	password := "a password set by the new Staff member"
	issued := invite(t, h.console(t), email, staffapi.StaffPermissionJobsRead)
	token := staffInvitationToken(t, issued)
	anonymous := h.env.StaffAnonymous(t)
	recipient, err := anonymous.StaffActivationLookupCreate(t.Context(), &staffapi.StaffInvitationLinkInput{Token: token})
	require.NoError(t, err)
	assert.EqualValues(t, email, recipient.Email)

	start := &staffapi.StaffActivationStartInput{Token: token, Password: password}
	earlier, err := anonymous.StaffActivationCreate(t.Context(), start)
	require.NoError(t, err)
	requireProblem(t, testhelper.ErrOf(h.passwordStep(t, email, password)), http.StatusUnauthorized)

	later, err := anonymous.StaffActivationCreate(t.Context(), start)
	require.NoError(t, err)
	earlierCode := h.code(t, earlier.Enrolment.Secret)
	stale := &staffapi.StaffActivationConfirmInput{Challenge: earlier.Challenge, Code: earlierCode}
	requireProblem(t, testhelper.ErrOf(anonymous.StaffActivationConfirmationCreate(t.Context(), stale)), http.StatusUnauthorized)

	confirm := &staffapi.StaffActivationConfirmInput{Challenge: later.Challenge, Code: "invalid"}
	requireProblem(t, testhelper.ErrOf(anonymous.StaffActivationConfirmationCreate(t.Context(), confirm)), http.StatusUnauthorized)
	confirm.Code = h.code(t, later.Enrolment.Secret)
	active, err := anonymous.StaffActivationConfirmationCreate(t.Context(), confirm)
	require.NoError(t, err)
	assert.EqualValues(t, email, active.Response.Email)
	cookie := parseCookie(t, active.SetCookie)
	member, err := h.me(t, cookie.Value)
	require.NoError(t, err)
	assert.EqualValues(t, email, member.Email)
	assert.Equal(t, []staffapi.StaffPermission{staffapi.StaffPermissionJobsRead}, member.Permissions)
	requireProblem(t, testhelper.ErrOf(anonymous.StaffActivationConfirmationCreate(t.Context(), confirm)), http.StatusUnauthorized)
	requireProblem(t, testhelper.ErrOf(anonymous.StaffActivationLookupCreate(t.Context(), &staffapi.StaffInvitationLinkInput{Token: token})), http.StatusBadRequest)

	next := h.challenge(t, email, password)
	assert.Equal(t, staffapi.StaffLoginOutcomeChallenge, next.Outcome)
	requireProblem(t, testhelper.ErrOf(h.secondStep(t, next.Challenge, confirm.Code)), http.StatusUnauthorized)
	h.clock.Advance(time.Minute)
	nextCode := h.code(t, later.Enrolment.Secret)
	_, err = h.secondStep(t, next.Challenge, nextCode)
	require.NoError(t, err)
}

// A blank code is refused under its field before the activation counts it. The request is raw,
// since the client checks the contract's bound itself.
func TestStaffActivationRefusesABlankCodeUnderItsField(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	issued := invite(t, h.console(t), "blank-code@example.com")
	start := &staffapi.StaffActivationStartInput{Token: staffInvitationToken(t, issued), Password: "an activation password"}
	attempt, err := h.env.StaffAnonymous(t).StaffActivationCreate(t.Context(), start)
	require.NoError(t, err)

	rec := post(t, h.env.Server, "/ui-staff/activation-confirmations", `{"challenge":"`+attempt.Challenge+`","code":""}`)

	assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	assert.Contains(t, rec.Body.String(), `"pointer":"/code"`)
}

func TestStaffInvitationReissueAndCancellationInvalidateActivation(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	inviter := h.console(t)
	anonymous := h.env.StaffAnonymous(t)
	email := "invite-cancel@example.com"
	issued := invite(t, inviter, email, staffapi.StaffPermissionJobsRead)
	token := staffInvitationToken(t, issued)
	start := staffapi.StaffActivationStartInput{Token: token, Password: "an activation password"}
	first, err := anonymous.StaffActivationCreate(t.Context(), &start)
	require.NoError(t, err)

	reissued, err := inviter.StaffInvitationsReissue(t.Context(), staffapi.StaffInvitationsReissueParams{InvitationID: issued.Invitation.ID})
	require.NoError(t, err)
	assert.Equal(t, issued.Invitation.ID, reissued.Invitation.ID)
	assert.Equal(t, issued.Invitation.Email, reissued.Invitation.Email)
	assert.Equal(t, issued.Invitation.Permissions, reissued.Invitation.Permissions)
	requireProblem(t, testhelper.ErrOf(anonymous.StaffActivationCreate(t.Context(), &start)), http.StatusBadRequest)
	firstCode := h.code(t, first.Enrolment.Secret)
	stale := &staffapi.StaffActivationConfirmInput{Challenge: first.Challenge, Code: firstCode}
	requireProblem(t, testhelper.ErrOf(anonymous.StaffActivationConfirmationCreate(t.Context(), stale)), http.StatusUnauthorized)

	start.Token = staffInvitationToken(t, reissued)
	second, err := anonymous.StaffActivationCreate(t.Context(), &start)
	require.NoError(t, err)
	err = inviter.StaffInvitationsCancel(t.Context(), staffapi.StaffInvitationsCancelParams{InvitationID: issued.Invitation.ID})
	require.NoError(t, err)
	secondCode := h.code(t, second.Enrolment.Secret)
	canceled := &staffapi.StaffActivationConfirmInput{Challenge: second.Challenge, Code: secondCode}
	requireProblem(t, testhelper.ErrOf(anonymous.StaffActivationConfirmationCreate(t.Context(), canceled)), http.StatusUnauthorized)
	requireProblem(t, testhelper.ErrOf(anonymous.StaffActivationCreate(t.Context(), &start)), http.StatusBadRequest)
	requireProblem(t, testhelper.ErrOf(h.passwordStep(t, email, start.Password)), http.StatusUnauthorized)
	list, err := inviter.StaffInvitationsList(t.Context())
	require.NoError(t, err)
	assert.NotContains(t, lo.Map(list.Items, func(i staffapi.StaffInvitationResource, _ int) staffapi.EntityID { return i.ID }), issued.Invitation.ID, "the canceled invitation is not pending")
}

func TestStaffReissuingAnInvitationChecksFreshTOTPAfterWaitingForDelivery(t *testing.T) {
	h := newHarness(t, testhelper.Committed(), testhelper.WithoutSystemSender())
	inviter := h.console(t)
	issued := invite(t, inviter, "waiting-invitation@example.com", staffapi.StaffPermissionJobsRead)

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
		return testhelper.ErrOf(inviter.StaffInvitationsReissue(t.Context(), staffapi.StaffInvitationsReissueParams{InvitationID: issued.Invitation.ID}))
	}})
	requireActivityReconfirmation(t, errs["reissue"])
	list, err := inviter.StaffInvitationsList(t.Context())
	require.NoError(t, err)
	assert.Contains(t, list.Items, issued.Invitation)
}

func TestStaffInvitationExpiresDuringAnActivationAttempt(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	inviter := h.console(t)
	anonymous := h.env.StaffAnonymous(t)
	invited := invite(t, inviter, "invite-expiry@example.com")
	token := staffInvitationToken(t, invited)
	h.clock.Advance(24*time.Hour - time.Minute)
	start := &staffapi.StaffActivationStartInput{Token: token, Password: "an activation password"}
	attempt, err := anonymous.StaffActivationCreate(t.Context(), start)
	require.NoError(t, err)
	h.clock.Advance(time.Minute)
	code := h.code(t, attempt.Enrolment.Secret)
	confirm := &staffapi.StaffActivationConfirmInput{Challenge: attempt.Challenge, Code: code}
	requireProblem(t, testhelper.ErrOf(anonymous.StaffActivationConfirmationCreate(t.Context(), confirm)), http.StatusUnauthorized)
	requireProblem(t, testhelper.ErrOf(anonymous.StaffActivationCreate(t.Context(), start)), http.StatusBadRequest)
}

func TestOnlyOneCompetingStaffActivationConsumesTheInvitation(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender(), testhelper.Committed())
	inviter := h.console(t)
	anonymous := h.env.StaffAnonymous(t)
	invited := invite(t, inviter, "invite-race@example.com")
	token := staffInvitationToken(t, invited)
	start := &staffapi.StaffActivationStartInput{Token: token, Password: "an activation password"}
	attempt, err := anonymous.StaffActivationCreate(t.Context(), start)
	require.NoError(t, err)
	code := h.code(t, attempt.Enrolment.Secret)
	confirm := &staffapi.StaffActivationConfirmInput{Challenge: attempt.Challenge, Code: code}
	activate := func() error {
		_, err := anonymous.StaffActivationConfirmationCreate(t.Context(), confirm)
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
	inviter := h.console(t)
	readerCookie := h.signedIn(t, fixtures.StaffAlsoCustomerEmail)
	reader := h.env.StaffWithToken(t, readerCookie.Value)
	req := &staffapi.StaffInvitationInput{Email: "limited-staff@example.com", Permissions: []staffapi.StaffPermission{
		staffapi.StaffPermissionStaffInvitationsCreate,
		staffapi.StaffPermissionStaffGrantsGrant,
	}}
	requireProblem(t, testhelper.ErrOf(reader.StaffInvitationsCreate(t.Context(), req)), http.StatusForbidden)
	invited, err := inviter.StaffInvitationsCreate(t.Context(), req)
	require.NoError(t, err)
	requireProblem(t, testhelper.ErrOf(reader.StaffInvitationsList(t.Context())), http.StatusForbidden)
	requireProblem(t, reader.StaffInvitationsCancel(t.Context(), staffapi.StaffInvitationsCancelParams{InvitationID: invited.Invitation.ID}), http.StatusForbidden)
	requireProblem(t, testhelper.ErrOf(reader.StaffInvitationsReissue(t.Context(), staffapi.StaffInvitationsReissueParams{InvitationID: invited.Invitation.ID})), http.StatusForbidden)
	cookie := h.activate(t, staffInvitationToken(t, invited), "an activation password")
	limited := h.env.StaffWithToken(t, cookie.Value)
	outsideGrants := &staffapi.StaffInvitationInput{Email: "outside-grants@example.com", Permissions: []staffapi.StaffPermission{staffapi.StaffPermissionJobsRead}}
	requireProblem(t, testhelper.ErrOf(limited.StaffInvitationsCreate(t.Context(), outsideGrants)), http.StatusForbidden)

	h.clock.Advance(5 * time.Minute)
	requireActivityReconfirmation(t, testhelper.ErrOf(inviter.StaffInvitationsCreate(t.Context(), outsideGrants)))
	newCode := h.code(t, fixtures.StaffEnrolledTotpSecret)
	confirmed, err := inviter.StaffSessionTotpConfirmationCreate(t.Context(), &staffapi.StaffReconfirmTOTPInput{Code: newCode})
	require.NoError(t, err)
	fresh := parseCookie(t, confirmed.SetCookie)
	_, err = h.env.StaffWithToken(t, fresh.Value).StaffInvitationsCreate(t.Context(), outsideGrants)
	require.NoError(t, err)
}

func TestStaffInvitationsMailOnlyTheCurrentLink(t *testing.T) {
	h := newHarness(t)
	inviter := h.console(t)
	anonymous := h.env.StaffAnonymous(t)
	const email = "invitation-mail@example.com"
	issued := invite(t, inviter, email)
	assert.Equal(t, staffapi.StaffInvitationDeliveryEmail, issued.Delivery)
	assert.Equal(t, staffapi.StaffInvitationDeliveryStateQueued, issued.Invitation.DeliveryState)
	assert.False(t, issued.ActivationURL.IsSet())
	first := staffInvitationMailToken(t, h, email)

	second, err := inviter.StaffInvitationsReissue(t.Context(), staffapi.StaffInvitationsReissueParams{InvitationID: issued.Invitation.ID})
	require.NoError(t, err)
	assert.Equal(t, staffapi.StaffInvitationDeliveryEmail, second.Delivery)
	assert.False(t, second.ActivationURL.IsSet())
	latest, err := inviter.StaffInvitationsReissue(t.Context(), staffapi.StaffInvitationsReissueParams{InvitationID: issued.Invitation.ID})
	require.NoError(t, err)
	assert.Equal(t, issued.Invitation.ID, latest.Invitation.ID)
	assert.Equal(t, staffapi.StaffInvitationDeliveryEmail, latest.Delivery)

	mails := h.env.SystemMail.To(email)
	require.Equal(t, []string{staffInvitationSubject, staffInvitationSubject}, invitationMailSubjects(mails), "issuing and reissuing mail the current link only")
	current := invitationMailLink(t, mails[1].Text).Fragment
	assert.NotEqual(t, first, current)
	requireProblem(t, testhelper.ErrOf(anonymous.StaffActivationLookupCreate(t.Context(), &staffapi.StaffInvitationLinkInput{Token: first})), http.StatusBadRequest)
	recipient, err := anonymous.StaffActivationLookupCreate(t.Context(), &staffapi.StaffInvitationLinkInput{Token: current})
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
	h := newHarness(t)
	// Give the inviter no access to the Job queue. The original Staff member retries jobs.
	operator := h.console(t)
	delegatedSession := h.signedIn(t, fixtures.StaffInvitationManagerEmail)
	inviter := h.env.StaffWithToken(t, delegatedSession.Value)
	denied := jobsUI(t, h.env.Server, delegatedSession, http.MethodGet, "/ui-staff/jobs/api/jobs")
	assert.Equal(t, http.StatusForbidden, denied.Code)
	const email = "invite-retry@example.com"
	issued := invite(t, inviter, email)
	h.env.SystemMail.SetErr(errors.New("provider diagnostic could echo the activation link"))
	assert.Empty(t, h.env.SystemMail.To(email))

	pendingFailure, err := inviter.StaffInvitationsList(t.Context())
	require.NoError(t, err)
	failed := issued.Invitation
	failed.DeliveryState = staffapi.StaffInvitationDeliveryStateFailed
	assert.Contains(t, pendingFailure.Items, failed)

	list, err := operator.StaffJobsList(t.Context(), staffapi.StaffJobsListParams{State: staffapi.NewOptString("retryable")})
	require.NoError(t, err)
	index := slices.IndexFunc(list.Items, func(row staffapi.StaffJob) bool { return row.Kind == (staffmembers.DeliverInvitationArgs{}).Kind() })
	require.NotEqual(t, -1, index, "the job queue lists the failed invitation send")
	id := list.Items[index].ID
	detail, err := operator.StaffJobsGet(t.Context(), staffapi.StaffJobsGetParams{JobID: id})
	require.NoError(t, err)
	diagnostic, err := json.Marshal(detail)
	require.NoError(t, err)
	assert.NotContains(t, string(diagnostic), "staff invitation delivery failed at the System sender")
	assert.NotContains(t, string(diagnostic), "provider diagnostic")
	assert.NotContains(t, string(diagnostic), "/console/activate")

	h.env.SystemMail.SetErr(nil)
	require.NoError(t, operator.StaffJobsRetry(t.Context(), staffapi.StaffJobsRetryParams{JobID: id}))
	token := staffInvitationMailToken(t, h, email)
	assert.NotContains(t, string(diagnostic), token)
	recipient, err := h.env.StaffAnonymous(t).StaffActivationLookupCreate(t.Context(), &staffapi.StaffInvitationLinkInput{Token: token})
	require.NoError(t, err)
	assert.EqualValues(t, email, recipient.Email)
	pending, err := inviter.StaffInvitationsList(t.Context())
	require.NoError(t, err)
	sent := issued.Invitation
	sent.DeliveryState = staffapi.StaffInvitationDeliveryStateSent
	assert.Contains(t, pending.Items, sent)
}

func TestStaffInvitationDeliverySkipsCanceledAndExpiredLinks(t *testing.T) {
	h := newHarness(t)
	inviter := h.console(t)
	const canceled = "invite-mail-canceled@example.com"
	const expired = "invite-mail-expired@example.com"
	cancelling := invite(t, inviter, canceled)
	err := inviter.StaffInvitationsCancel(t.Context(), staffapi.StaffInvitationsCancelParams{InvitationID: cancelling.Invitation.ID})
	require.NoError(t, err)
	assert.Empty(t, h.env.SystemMail.To(canceled))
	invite(t, inviter, expired)
	h.clock.Advance(24 * time.Hour)
	assert.Empty(t, h.env.SystemMail.To(expired))
}
