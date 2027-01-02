package staff_test

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/staffinvitation"
	"github.com/getsphericon/sphericon/ent/staffmember"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/staffinvitationdelivery"
	"github.com/getsphericon/sphericon/internal/vocabulary/staffpermission"
)

const (
	invitationCreate   = "instance.staff_invitation_create"
	invitationReissue  = "instance.staff_invitation_reissue"
	invitationCancel   = "instance.staff_invitation_cancel"
	invitationActivate = "instance.staff_invitation_activate"
)

const staffInvitationSubject = "You're invited to join Staff on Sphericon"

// activationChallenge is the challenge of the attempt under way on the fixture invitations.
func activationChallenge(token string) string { return token + "-challenge" }

// linkToken is the token of an activation link.
func linkToken(t *testing.T, address string) string {
	t.Helper()
	link, err := url.Parse(address)
	require.NoError(t, err)
	assert.Equal(t, "/console/activate", link.Path)
	require.NotEmpty(t, link.Fragment)
	return link.Fragment
}

// mailedToken is the token of the link in an invitation mail.
func mailedToken(t *testing.T, body string) string {
	t.Helper()
	_, rest, found := strings.Cut(body, "\n\n")
	require.True(t, found, "the invitation email includes the activation link")
	address, _, _ := strings.Cut(rest, "\n\n")
	return linkToken(t, strings.TrimSpace(address))
}

func invitationMailSubjects(messages []messaging.EmailMessage) []string {
	return lo.Map(messages, func(message messaging.EmailMessage, _ int) string { return message.Subject })
}

// invitationsOf are the invitations of the address.
func (h *harness) invitationsOf(t *testing.T, address string) []*ent.StaffInvitation {
	t.Helper()
	email, err := emailaddress.Parse(address)
	require.NoError(t, err)
	rows, err := h.env.DB.StaffInvitation.Query().Where(staffinvitation.Email(email)).All(t.Context())
	require.NoError(t, err)
	return rows
}

// invitation is the invitation with this id.
func (h *harness) invitation(t *testing.T, id int64) *ent.StaffInvitation {
	t.Helper()
	row, err := h.env.DB.StaffInvitation.Get(t.Context(), id)
	require.NoError(t, err)
	return row
}

// account reports whether a Staff account of the address exists.
func (h *harness) account(t *testing.T, address string) bool {
	t.Helper()
	email, err := emailaddress.Parse(address)
	require.NoError(t, err)
	exists, err := h.env.DB.StaffMember.Query().Where(staffmember.Email(email)).Exist(t.Context())
	require.NoError(t, err)
	return exists
}

// issue invites the address as StaffEnrolled does.
func (h *harness) issue(t *testing.T, address string) *ent.StaffInvitation {
	t.Helper()
	// test writes: the invitation and the mail it queues are part of the rule under test, no row holds the job
	issued, err := h.staff().IssueInvitation(t.Context(), h.manager(t), staffmembers.InvitationInput{Email: address})
	require.NoError(t, err)
	return issued.Invitation
}

func invitationID(id int64) staffapi.EntityID { return testhelper.EID[staffapi.EntityID](id) }

// confirmation of the fixture attempt under way, with the code of its authenticator.
func (h *harness) activationConfirm(t *testing.T) *staffapi.StaffActivationConfirmInput {
	t.Helper()
	return &staffapi.StaffActivationConfirmInput{
		Challenge: activationChallenge(fixtures.StaffInvitationActivatingToken),
		Code:      h.code(t, fixtures.StaffInvitationActivatingTotpSecret),
	}
}

func TestStaffCanIssueAnInvitationAndCopyItsLink(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	h.clock.Set(h.clock.Now().Truncate(time.Second))
	inviter := h.actor(t, fixtures.StaffEnrolledEmail)
	form := fakeStaffInvitationForm(gofakeit.New(1))
	form.Email = "Invitee@example.com"

	issued, err := inviter.StaffInvitationsCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, staffapi.EmailAddress("invitee@example.com"), issued.Invitation.Email)
	assert.Equal(t, staffapi.StaffInvitationDeliveryCopy, issued.Delivery)
	assert.Equal(t, staffapi.StaffInvitationDeliveryStateCopy, issued.Invitation.DeliveryState)
	assert.True(t, time.Time(issued.Invitation.ExpiresAt).Equal(h.clock.Now().Add(24*time.Hour)))
	require.True(t, issued.ActivationURL.IsSet())
	token := linkToken(t, issued.ActivationURL.Value)
	row := h.invitation(t, testhelper.Key(issued.Invitation.ID))
	assert.Equal(t, credentials.HashSecret(token), row.TokenHash)
	recorded := h.auditLog(t, invitationCreate)
	want := map[string]any{
		staffinvitation.FieldID: events.Became(float64(row.ID)), staffinvitation.FieldEmail: events.Became("invitee@example.com"), staffinvitation.FieldPermissions: events.Became([]any{}),
	}
	assert.Equal(t, []staffAudit{{By: fixtures.StaffEnrolledID, Diff: want}}, recorded)
}

func TestAnAnonymousRequestCannotInvite(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	anonymous := h.env.StaffAnonymous(t)
	form := fakeStaffInvitationForm(gofakeit.New(1))

	_, err := anonymous.StaffInvitationsCreate(t.Context(), form)

	requireProblem(t, err, http.StatusUnauthorized)
	invited := h.invitationsOf(t, string(form.Email))
	assert.Empty(t, invited)
}

func TestAnInvitedAddressCannotBeInvitedAgain(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	inviter := h.actor(t, fixtures.StaffEnrolledEmail)
	form := fakeStaffInvitationForm(gofakeit.New(1))
	form.Email = staffapi.EmailAddress(strings.ToUpper(fixtures.StaffInvitationPendingEmail))
	before := h.invitation(t, fixtures.StaffInvitationPendingID)

	_, err := inviter.StaffInvitationsCreate(t.Context(), form)

	requireProblem(t, err, http.StatusConflict)
	rows := h.invitationsOf(t, fixtures.StaffInvitationPendingEmail)
	ids := lo.Map(rows, func(r *ent.StaffInvitation, _ int) int64 { return r.ID })
	assert.Equal(t, []int64{fixtures.StaffInvitationPendingID}, ids)
	assert.Equal(t, before.TokenHash, rows[0].TokenHash)
}

func TestAnAddressWithAStaffAccountCannotBeInvited(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	inviter := h.actor(t, fixtures.StaffEnrolledEmail)
	form := fakeStaffInvitationForm(gofakeit.New(1))
	form.Email = fixtures.StaffAlsoCustomerEmail

	_, err := inviter.StaffInvitationsCreate(t.Context(), form)

	requireProblem(t, err, http.StatusConflict)
	invited := h.invitationsOf(t, fixtures.StaffAlsoCustomerEmail)
	assert.Empty(t, invited)
}

// The list holds the expired invitations too, so that Staff may reissue them.
func TestThePendingInvitationsAreListedLatestChangedFirst(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	inviter := h.actor(t, fixtures.StaffEnrolledEmail)

	list, err := inviter.StaffInvitationsList(t.Context())

	require.NoError(t, err)
	listed := lo.Map(list.Items, func(i staffapi.StaffInvitationResource, _ int) int64 { return testhelper.Key(i.ID) })
	named := []int64{
		fixtures.StaffInvitationPendingID, fixtures.StaffInvitationActivatingID,
		fixtures.StaffInvitationLapsedID, fixtures.StaffInvitationUndeliveredID,
	}
	ids := namedIn(listed, named...)
	assert.Equal(t, named, ids)
	rows := lo.KeyBy(list.Items, func(i staffapi.StaffInvitationResource) int64 { return testhelper.Key(i.ID) })
	activating := rows[fixtures.StaffInvitationActivatingID]
	assert.Equal(t, staffapi.EmailAddress(fixtures.StaffInvitationActivatingEmail), activating.Email)
	assert.Equal(t, []staffapi.StaffPermission{staffapi.StaffPermissionJobsRead}, activating.Permissions)
	assert.Equal(t, staffapi.StaffInvitationDeliveryStateCopy, activating.DeliveryState)
	assert.Equal(t, staffapi.StaffInvitationDeliveryStateFailed, rows[fixtures.StaffInvitationUndeliveredID].DeliveryState)
}

func TestAnInvitationLinkNamesItsRecipient(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	anonymous := h.env.StaffAnonymous(t)
	form := &staffapi.StaffInvitationLinkInput{Token: fixtures.StaffInvitationPendingToken}

	recipient, err := anonymous.StaffActivationLookupCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, staffapi.EmailAddress(fixtures.StaffInvitationPendingEmail), recipient.Email)
}

// A start replaces the password, secret and challenge together, and opens no account: the
// authenticator is not proven yet.
func TestStartingAnActivationReplacesTheEarlierAttempt(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	anonymous := h.env.StaffAnonymous(t)
	form := &staffapi.StaffActivationStartInput{Token: fixtures.StaffInvitationActivatingToken, Password: fakeStaffPassword(gofakeit.New(1))}
	before := h.invitation(t, fixtures.StaffInvitationActivatingID)

	attempt, err := anonymous.StaffActivationCreate(t.Context(), form)

	require.NoError(t, err)
	after := h.invitation(t, fixtures.StaffInvitationActivatingID)
	assert.Equal(t, credentials.HashSecret(attempt.Challenge), after.ChallengeHash)
	assert.NotEqual(t, before.PasswordHash, after.PasswordHash)
	stored := credentials.VerifyPassword(after.PasswordHash, form.Password)
	assert.True(t, stored, "the password asked for is the one stored")
	secret, err := testhelper.Cipher(t).Decrypt(after.TotpSecretEncrypted)
	require.NoError(t, err)
	assert.Equal(t, attempt.Enrolment.Secret, string(secret))
	exists := h.account(t, fixtures.StaffInvitationActivatingEmail)
	assert.False(t, exists)
}

func TestAReplacedActivationAttemptCannotBeConfirmed(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	// test writes: the newer attempt is part of the rule under test, what it ends
	_, err := h.staff().StartActivation(t.Context(), staffmembers.ActivationInput{Token: fixtures.StaffInvitationActivatingToken, Password: fakeStaffPassword(gofakeit.New(1))})
	require.NoError(t, err)
	anonymous := h.env.StaffAnonymous(t)

	_, err = anonymous.StaffActivationConfirmationCreate(t.Context(), h.activationConfirm(t))

	requireProblem(t, err, http.StatusUnauthorized)
	exists := h.account(t, fixtures.StaffInvitationActivatingEmail)
	assert.False(t, exists)
}

func TestAWrongCodeDoesNotActivate(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	anonymous := h.env.StaffAnonymous(t)
	form := h.activationConfirm(t)
	form.Code = "invalid"

	_, err := anonymous.StaffActivationConfirmationCreate(t.Context(), form)

	requireProblem(t, err, http.StatusUnauthorized)
	exists := h.account(t, fixtures.StaffInvitationActivatingEmail)
	assert.False(t, exists)
	h.invitation(t, fixtures.StaffInvitationActivatingID)
}

// The account holds the grants the invitation carried, and the session is its own.
func TestTheConfirmedActivationOpensAnAccountAndASession(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	anonymous := h.env.StaffAnonymous(t)

	active, err := anonymous.StaffActivationConfirmationCreate(t.Context(), h.activationConfirm(t))

	require.NoError(t, err)
	assert.Equal(t, staffapi.EmailAddress(fixtures.StaffInvitationActivatingEmail), active.Response.Email)
	session := h.session(t, parseCookie(t, active.SetCookie))
	assert.Equal(t, fixtures.StaffInvitationActivatingEmail, session.Member.Email.String())
	assert.Equal(t, []staffpermission.Permission{staffpermission.JobsRead}, session.Member.Permissions)
	assert.NotNil(t, session.Member.TotpConfirmedAt)
	secret := h.authenticatorSecret(t, session.Member.ID)
	assert.Equal(t, fixtures.StaffInvitationActivatingTotpSecret, secret)
	rows := h.invitationsOf(t, fixtures.StaffInvitationActivatingEmail)
	assert.Empty(t, rows)
	recorded := h.auditLog(t, invitationActivate)
	want := map[string]any{
		staffinvitation.FieldID: events.Became(float64(fixtures.StaffInvitationActivatingID)), staffinvitation.FieldEmail: events.Became(fixtures.StaffInvitationActivatingEmail),
		staffinvitation.FieldPermissions: events.Became([]any{"jobs.read"}),
	}
	assert.Equal(t, []staffAudit{{By: session.Member.ID, Diff: want}}, recorded)
}

// activated activates the fixture invitation under way.
func (h *harness) activated(t *testing.T) *staffapi.StaffActivationConfirmInput {
	t.Helper()
	confirm := h.activationConfirm(t)
	// test writes: the activation that spends the link and the code is part of the rule under test
	_, err := h.staff().ConfirmActivation(t.Context(), confirm.Challenge, confirm.Code)
	require.NoError(t, err)
	return confirm
}

func TestASpentActivationChallengeIsRefused(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	confirm := h.activated(t)
	anonymous := h.env.StaffAnonymous(t)

	_, err := anonymous.StaffActivationConfirmationCreate(t.Context(), confirm)

	requireProblem(t, err, http.StatusUnauthorized)
}

func TestASpentInvitationLinkNamesNoOne(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	h.activated(t)
	anonymous := h.env.StaffAnonymous(t)
	form := &staffapi.StaffInvitationLinkInput{Token: fixtures.StaffInvitationActivatingToken}

	_, err := anonymous.StaffActivationLookupCreate(t.Context(), form)

	requireProblem(t, err, http.StatusBadRequest)
}

func TestTheActivationCodeCannotSignInAgain(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	confirm := h.activated(t)
	form := &staffapi.StaffSecondFactorInput{
		Challenge: h.loginChallenge(t, fixtures.StaffInvitationActivatingEmail, fixtures.StaffInvitationActivatingPassword),
		Code:      confirm.Code,
	}
	anonymous := h.env.StaffAnonymous(t)

	_, err := anonymous.StaffSessionSecondFactorCreate(t.Context(), form)

	requireProblem(t, err, http.StatusUnauthorized)
}

// A blank code is refused under its field before the activation counts it. The request is raw,
// since the client checks the contract's bound itself.
func TestStaffActivationRefusesABlankCodeUnderItsField(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	form := h.activationConfirm(t)
	form.Code = ""

	rec := post(t, h.env.Server, "/ui-staff/activation-confirmations", testhelper.JSONOf(t, form))

	assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	assert.Contains(t, rec.Body.String(), `"pointer":"/code"`)
	exists := h.account(t, fixtures.StaffInvitationActivatingEmail)
	assert.False(t, exists)
}

// reissueEntry is the audit entry of a reissue of the fixture invitation under way by StaffEnrolled.
func reissueEntry() staffAudit {
	return staffAudit{By: fixtures.StaffEnrolledID, Diff: map[string]any{
		staffinvitation.FieldID: events.Became(float64(fixtures.StaffInvitationActivatingID)), staffinvitation.FieldEmail: events.Became(fixtures.StaffInvitationActivatingEmail),
		staffinvitation.FieldPermissions: events.Change([]any{"jobs.read"}, []any{"jobs.read"}),
	}}
}

// A reissue keeps the invitation and drops the link and the attempt under way.
func TestStaffInvitationReissueReplacesTheLink(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	inviter := h.actor(t, fixtures.StaffEnrolledEmail)
	params := staffapi.StaffInvitationsReissueParams{InvitationID: invitationID(fixtures.StaffInvitationActivatingID)}

	reissued, err := inviter.StaffInvitationsReissue(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, params.InvitationID, reissued.Invitation.ID)
	assert.Equal(t, staffapi.EmailAddress(fixtures.StaffInvitationActivatingEmail), reissued.Invitation.Email)
	assert.Equal(t, []staffapi.StaffPermission{staffapi.StaffPermissionJobsRead}, reissued.Invitation.Permissions)
	token := linkToken(t, reissued.ActivationURL.Value)
	assert.NotEqual(t, fixtures.StaffInvitationActivatingToken, token)
	row := h.invitation(t, fixtures.StaffInvitationActivatingID)
	assert.Equal(t, credentials.HashSecret(token), row.TokenHash)
	assert.Empty(t, row.ChallengeHash)
	assert.Empty(t, row.PasswordHash)
	assert.Empty(t, row.TotpSecretEncrypted)
	recorded := h.auditLog(t, invitationReissue)
	want := reissueEntry()
	assert.Equal(t, []staffAudit{want}, recorded)
}

// reissued reissues the fixture invitation under way.
func (h *harness) reissued(t *testing.T) {
	t.Helper()
	// test writes: the reissue is part of the rule under test, what it ends
	_, err := h.staff().ReissueInvitation(t.Context(), h.manager(t), fixtures.StaffInvitationActivatingID)
	require.NoError(t, err)
}

// canceled cancels the fixture invitation under way.
func (h *harness) canceled(t *testing.T) {
	t.Helper()
	session := h.manager(t)
	// test writes: the cancellation is part of the rule under test, what it ends
	require.NoError(t, h.staff().CancelInvitation(t.Context(), session, fixtures.StaffInvitationActivatingID))
}

func TestAnEndedInvitationLinkStartsNoActivation(t *testing.T) {
	for name, end := range map[string]func(*harness, *testing.T){"reissued": (*harness).reissued, "canceled": (*harness).canceled} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, testhelper.WithoutSystemSender())
			end(h, t)
			anonymous := h.env.StaffAnonymous(t)
			form := &staffapi.StaffActivationStartInput{Token: fixtures.StaffInvitationActivatingToken, Password: fakeStaffPassword(gofakeit.New(1))}

			_, err := anonymous.StaffActivationCreate(t.Context(), form)

			requireProblem(t, err, http.StatusBadRequest)
		})
	}
}

func TestAnEndedActivationAttemptCannotBeConfirmed(t *testing.T) {
	for name, end := range map[string]func(*harness, *testing.T){"reissued": (*harness).reissued, "canceled": (*harness).canceled} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, testhelper.WithoutSystemSender())
			end(h, t)
			anonymous := h.env.StaffAnonymous(t)

			_, err := anonymous.StaffActivationConfirmationCreate(t.Context(), h.activationConfirm(t))

			requireProblem(t, err, http.StatusUnauthorized)
			exists := h.account(t, fixtures.StaffInvitationActivatingEmail)
			assert.False(t, exists)
		})
	}
}

func TestStaffInvitationCancelRemovesItAndRecordsIt(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	inviter := h.actor(t, fixtures.StaffEnrolledEmail)
	params := staffapi.StaffInvitationsCancelParams{InvitationID: invitationID(fixtures.StaffInvitationActivatingID)}

	err := inviter.StaffInvitationsCancel(t.Context(), params)

	require.NoError(t, err)
	rows := h.invitationsOf(t, fixtures.StaffInvitationActivatingEmail)
	assert.Empty(t, rows)
	recorded := h.auditLog(t, invitationCancel)
	want := map[string]any{
		staffinvitation.FieldID: events.Became(float64(fixtures.StaffInvitationActivatingID)), staffinvitation.FieldEmail: events.Became(fixtures.StaffInvitationActivatingEmail),
		staffinvitation.FieldPermissions: events.Change([]any{"jobs.read"}, nil),
	}
	assert.Equal(t, []staffAudit{{By: fixtures.StaffEnrolledID, Diff: want}}, recorded)
}

func TestALapsedInvitationActivatesNothing(t *testing.T) {
	calls := map[string]struct {
		status int
		send   func(t *testing.T, h *harness, c *staffapi.Client) error
	}{
		"confirm": {http.StatusUnauthorized, func(t *testing.T, h *harness, c *staffapi.Client) error {
			t.Helper()
			return testhelper.ErrOf(c.StaffActivationConfirmationCreate(t.Context(), &staffapi.StaffActivationConfirmInput{
				Challenge: activationChallenge(fixtures.StaffInvitationLapsedToken), Code: h.code(t, fixtures.StaffInvitationLapsedTotpSecret),
			}))
		}},
		"start": {http.StatusBadRequest, func(t *testing.T, _ *harness, c *staffapi.Client) error {
			t.Helper()
			return testhelper.ErrOf(c.StaffActivationCreate(t.Context(), &staffapi.StaffActivationStartInput{
				Token: fixtures.StaffInvitationLapsedToken, Password: fakeStaffPassword(gofakeit.New(1)),
			}))
		}},
		"look up": {http.StatusBadRequest, func(t *testing.T, _ *harness, c *staffapi.Client) error {
			t.Helper()
			return testhelper.ErrOf(c.StaffActivationLookupCreate(t.Context(), &staffapi.StaffInvitationLinkInput{Token: fixtures.StaffInvitationLapsedToken}))
		}},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, testhelper.WithoutSystemSender())
			anonymous := h.env.StaffAnonymous(t)

			err := call.send(t, h, anonymous)

			requireProblem(t, err, call.status)
			exists := h.account(t, fixtures.StaffInvitationLapsedEmail)
			assert.False(t, exists)
		})
	}
}

func TestStaffInvitationExpiresDuringAnActivationAttempt(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	h.clock.Set(h.invitation(t, fixtures.StaffInvitationActivatingID).ExpiresAt)
	anonymous := h.env.StaffAnonymous(t)

	_, err := anonymous.StaffActivationConfirmationCreate(t.Context(), h.activationConfirm(t))

	requireProblem(t, err, http.StatusUnauthorized)
	exists := h.account(t, fixtures.StaffInvitationActivatingEmail)
	assert.False(t, exists)
}

func TestStaffInvitationActionsNeedTheirOwnGrants(t *testing.T) {
	calls := map[string]func(t *testing.T, c *staffapi.Client) error{
		"create": func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			return testhelper.ErrOf(c.StaffInvitationsCreate(t.Context(), fakeStaffInvitationForm(gofakeit.New(1))))
		},
		"list": func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			return testhelper.ErrOf(c.StaffInvitationsList(t.Context()))
		},
		"cancel": func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			return c.StaffInvitationsCancel(t.Context(), staffapi.StaffInvitationsCancelParams{InvitationID: invitationID(fixtures.StaffInvitationPendingID)})
		},
		"reissue": func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			return testhelper.ErrOf(c.StaffInvitationsReissue(t.Context(), staffapi.StaffInvitationsReissueParams{InvitationID: invitationID(fixtures.StaffInvitationPendingID)}))
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, testhelper.WithoutSystemSender())
			reader := h.actor(t, fixtures.StaffAlsoCustomerEmail)
			before := h.invitation(t, fixtures.StaffInvitationPendingID)

			err := call(t, reader)

			requireProblem(t, err, http.StatusForbidden)
			invitation := h.invitation(t, fixtures.StaffInvitationPendingID)
			assert.Equal(t, before.TokenHash, invitation.TokenHash)
			invited := h.invitationsOf(t, string(fakeStaffInvitationForm(gofakeit.New(1)).Email))
			assert.Empty(t, invited)
		})
	}
}

// An initial grant is one its inviter holds.
func TestAnInvitationCannotConferAGrantTheInviterDoesNotHold(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	limited := h.actor(t, fixtures.StaffGrantDelegateEmail)
	form := fakeStaffInvitationForm(gofakeit.New(1))
	form.Permissions = []staffapi.StaffPermission{staffapi.StaffPermissionJobsRead}

	_, err := limited.StaffInvitationsCreate(t.Context(), form)

	requireProblem(t, err, http.StatusForbidden)
	invited := h.invitationsOf(t, string(form.Email))
	assert.Empty(t, invited)
}

func TestAnInvitationWithGrantsRequiresRecentTOTP(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	inviter := h.actor(t, fixtures.StaffEnrolledEmail)
	form := fakeStaffInvitationForm(gofakeit.New(1))
	form.Permissions = []staffapi.StaffPermission{staffapi.StaffPermissionJobsRead}
	h.clock.Advance(5 * time.Minute)

	_, err := inviter.StaffInvitationsCreate(t.Context(), form)

	requireReconfirmation(t, err)
	invited := h.invitationsOf(t, string(form.Email))
	assert.Empty(t, invited)
}

func TestAReconfirmedSessionInvitesWithGrants(t *testing.T) {
	h := newHarness(t, testhelper.WithoutSystemSender())
	cookie := h.signedIn(t, fixtures.StaffEnrolledEmail)
	h.clock.Advance(5 * time.Minute)
	fresh := h.reconfirmed(t, cookie, fixtures.StaffEnrolledTotpSecret)
	form := fakeStaffInvitationForm(gofakeit.New(1))
	form.Permissions = []staffapi.StaffPermission{staffapi.StaffPermissionJobsRead}

	issued, err := fresh.StaffInvitationsCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, form.Permissions, issued.Invitation.Permissions)
	invitation := h.invitation(t, testhelper.Key(issued.Invitation.ID))
	assert.Equal(t, []staffpermission.Permission{staffpermission.JobsRead}, invitation.Permissions)
}

func TestAnInvitationIsMailedAndShowsNoLink(t *testing.T) {
	h := newHarness(t)
	inviter := h.actor(t, fixtures.StaffEnrolledEmail)
	form := fakeStaffInvitationForm(gofakeit.New(1))
	form.Email = "invitation-mail@example.com"

	issued, err := inviter.StaffInvitationsCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, staffapi.StaffInvitationDeliveryEmail, issued.Delivery)
	assert.Equal(t, staffapi.StaffInvitationDeliveryStateQueued, issued.Invitation.DeliveryState)
	assert.False(t, issued.ActivationURL.IsSet())
	mails := h.env.SystemMail.To(string(form.Email))
	subjects := invitationMailSubjects(mails)
	require.Equal(t, []string{staffInvitationSubject}, subjects)
	token := mailedToken(t, mails[0].Text)
	invitation := h.invitation(t, testhelper.Key(issued.Invitation.ID))
	assert.Equal(t, credentials.HashSecret(token), invitation.TokenHash)
}

// The mails queued for replaced links are not sent.
func TestOnlyTheCurrentInvitationLinkIsMailed(t *testing.T) {
	h := newHarness(t)
	const email = fixtures.StaffInvitationActivatingEmail
	// the earlier reissue queues a mail of the link the request replaces
	h.reissued(t)
	inviter := h.actor(t, fixtures.StaffEnrolledEmail)
	params := staffapi.StaffInvitationsReissueParams{InvitationID: invitationID(fixtures.StaffInvitationActivatingID)}

	latest, err := inviter.StaffInvitationsReissue(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, params.InvitationID, latest.Invitation.ID)
	assert.Equal(t, staffapi.StaffInvitationDeliveryEmail, latest.Delivery)
	assert.False(t, latest.ActivationURL.IsSet())
	mails := h.env.SystemMail.To(email)
	subjects := invitationMailSubjects(mails)
	require.Equal(t, []string{staffInvitationSubject}, subjects)
	token := mailedToken(t, mails[0].Text)
	invitation := h.invitation(t, fixtures.StaffInvitationActivatingID)
	assert.Equal(t, credentials.HashSecret(token), invitation.TokenHash)
	recorded := h.auditLog(t, invitationReissue)
	want := reissueEntry()
	require.Equal(t, []staffAudit{want, want}, recorded)
	log := testhelper.Document(t, recorded)
	assert.NotContains(t, log, token)
}

// A reissue starts a new delivery, whether the earlier link was sent or its sending failed.
func TestAReissuedInvitationIsMailedAgain(t *testing.T) {
	const email = "invitation-mail@example.com"
	tests := map[string]struct {
		earlier  func(t *testing.T, h *harness) (int64, string)
		subjects []string
	}{
		"after the mail was sent": {func(t *testing.T, h *harness) (int64, string) {
			t.Helper()
			issued := h.issue(t, email)
			sent := h.env.SystemMail.To(email)
			subjects := invitationMailSubjects(sent)
			require.Equal(t, []string{staffInvitationSubject}, subjects)
			return issued.ID, email
		}, []string{staffInvitationSubject, staffInvitationSubject}},
		"after the sending failed": {func(t *testing.T, _ *harness) (int64, string) {
			t.Helper()
			return fixtures.StaffInvitationUndeliveredID, fixtures.StaffInvitationUndeliveredEmail
		}, []string{staffInvitationSubject}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			id, address := tc.earlier(t, h)
			inviter := h.actor(t, fixtures.StaffEnrolledEmail)
			params := staffapi.StaffInvitationsReissueParams{InvitationID: invitationID(id)}

			_, err := inviter.StaffInvitationsReissue(t.Context(), params)

			require.NoError(t, err)
			mails := h.env.SystemMail.To(address)
			subjects := invitationMailSubjects(mails)
			require.Equal(t, tc.subjects, subjects)
			latest := lo.LastOrEmpty(mails)
			token := mailedToken(t, latest.Text)
			invitation := h.invitation(t, id)
			assert.Equal(t, credentials.HashSecret(token), invitation.TokenHash)
			assert.Equal(t, staffinvitationdelivery.Sent, invitation.DeliveryState)
		})
	}
}

// failedDelivery invites the address while the System sender fails, and works the delivery.
func (h *harness) failedDelivery(t *testing.T, email string) *ent.StaffInvitation {
	t.Helper()
	h.env.SystemMail.SetErr(errors.New("provider diagnostic could echo the activation link"))
	issued := h.issue(t, email)
	sent := h.env.SystemMail.To(email)
	require.Empty(t, sent)
	return issued
}

func TestTheJobQueueDoesNotShowWhyAnInvitationFailed(t *testing.T) {
	h := newHarness(t)
	h.failedDelivery(t, "invite-retry@example.com")
	params := staffapi.StaffJobsGetParams{JobID: testhelper.EID[staffapi.EntityID](h.jobID(t, staffmembers.DeliverInvitationArgs{}))}
	operator := h.actor(t, fixtures.StaffEnrolledEmail)

	detail, err := operator.StaffJobsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, staffmembers.DeliverInvitationArgs{}.Kind(), detail.Kind)
	diagnostic := testhelper.Document(t, detail)
	assert.NotContains(t, diagnostic, "staff invitation delivery failed at the System sender")
	assert.NotContains(t, diagnostic, "provider diagnostic")
	assert.NotContains(t, diagnostic, "/console/activate")
}

func TestTheJobQueueListsAFailedInvitationDelivery(t *testing.T) {
	h := newHarness(t)
	h.failedDelivery(t, "invite-retry@example.com")
	// a waiting job of another kind, which the filter leaves out
	h.env.EnqueueJob(t, jobs.ReleaseCheckArgs{})
	job := h.jobID(t, staffmembers.DeliverInvitationArgs{})
	params := staffapi.StaffJobsListParams{State: staffapi.NewOptString("retryable")}
	operator := h.actor(t, fixtures.StaffEnrolledEmail)

	list, err := operator.StaffJobsList(t.Context(), params)

	require.NoError(t, err)
	kinds := lo.Map(list.Items, func(row staffapi.StaffJob, _ int) string { return row.Kind })
	assert.Equal(t, []string{staffmembers.DeliverInvitationArgs{}.Kind()}, kinds)
	ids := lo.Map(list.Items, func(row staffapi.StaffJob, _ int) int64 { return testhelper.Key(row.ID) })
	assert.Equal(t, []int64{job}, ids)
	listed := testhelper.Document(t, list)
	assert.NotContains(t, listed, "provider diagnostic")
	assert.NotContains(t, listed, "/console/activate")
}

func TestARetriedInvitationDeliveryMailsTheSameInvitation(t *testing.T) {
	h := newHarness(t)
	const email = "invite-retry@example.com"
	issued := h.failedDelivery(t, email)
	h.env.SystemMail.SetErr(nil)
	params := staffapi.StaffJobsRetryParams{JobID: testhelper.EID[staffapi.EntityID](h.jobID(t, staffmembers.DeliverInvitationArgs{}))}
	operator := h.actor(t, fixtures.StaffEnrolledEmail)

	err := operator.StaffJobsRetry(t.Context(), params)

	require.NoError(t, err)
	mails := h.env.SystemMail.To(email)
	subjects := invitationMailSubjects(mails)
	require.Equal(t, []string{staffInvitationSubject}, subjects)
	row := h.invitation(t, issued.ID)
	token := mailedToken(t, mails[0].Text)
	assert.Equal(t, credentials.HashSecret(token), row.TokenHash)
	assert.Equal(t, staffinvitationdelivery.Sent, row.DeliveryState)
}

func TestAStaffMemberWhoInvitesHasNoJobQueue(t *testing.T) {
	h := newHarness(t)
	session := h.signedIn(t, fixtures.StaffInvitationManagerEmail)

	rec := jobsUI(t, h.env.Server, session, http.MethodGet, "/ui-staff/jobs/api/jobs")

	assert.Equal(t, http.StatusForbidden, rec.Code)
}

func TestACanceledInvitationIsNotMailed(t *testing.T) {
	h := newHarness(t)
	const email = "invite-mail-canceled@example.com"
	issued := h.issue(t, email)
	inviter := h.actor(t, fixtures.StaffEnrolledEmail)
	params := staffapi.StaffInvitationsCancelParams{InvitationID: invitationID(issued.ID)}

	err := inviter.StaffInvitationsCancel(t.Context(), params)

	require.NoError(t, err)
	sent := h.env.SystemMail.To(email)
	assert.Empty(t, sent)
}
