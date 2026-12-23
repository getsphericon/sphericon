package signup_test

import (
	"context"
	"errors"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/authattempt"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/internal/domain/identity/consentrecords"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/signup"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupswitch"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/infra/throttle"
	"github.com/getsphericon/sphericon/internal/kernel/authtoken"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// requests are the events a Sign-up publishes for its mail, read from what the publish left in
// the queue: the request of a verification link, the claim of a Taken address, the completed
// Sign-up.
type requests struct{ env *testhelper.TestEnv }

// published are the mail events published so far, oldest first.
func (q requests) published(t *testing.T) []events.DomainEvent {
	t.Helper()
	envelopes := q.env.QueuedEnvelopes(t, identityevents.NameUserVerificationRequested, identityevents.NameUserAddressClaimed, identityevents.NameUserSignedUp)
	out := make([]events.DomainEvent, 0, len(envelopes))
	for i := range envelopes {
		ev, err := q.env.Bus.Registry().Decode(envelopes[i])
		require.NoError(t, err)
		out = append(out, ev)
	}
	return out
}

// verificationRequested is the request of a verification link for the User id at email, at the
// registration's session epoch.
func verificationRequested(id int64, email string, epoch int64) *identityevents.LinkRequested {
	return &identityevents.LinkRequested{
		Action: identityevents.NameUserVerificationRequested, UserID: id, Email: email,
		SessionEpoch: epoch, Deliver: true,
	}
}

type rig struct {
	clock    *testhelper.Clock
	env      *testhelper.TestEnv
	db       *ent.Client
	queue    requests
	module   *signup.Registration
	pending  *signup.PendingSignup
	users    *users.Module
	consents *consentrecords.Module
	links    *users.Links
}

type registrationConfig struct {
	signUp       signup.SignUpConfig
	signUpSwitch *signupswitch.Module
}

type option func(*registrationConfig)

// verificationOff runs the rig on an Instance that does not require email verification.
func verificationOff(cfg *registrationConfig) {
	cfg.signUp.RequireVerification = false
}

// newRig builds the module over the fixtures, with a mail budget of budget per address.
func newRig(t *testing.T, budget int, opts ...option) rig {
	t.Helper()
	env := testhelper.Setup(t)
	return build(t, env, budget, opts...)
}

// newRacingRig builds the module with a first lookup that misses, as the lookup of a Sign-up that
// lost a race on a new address did before the winner's User was written, on a committed env: the
// create that meets the winner's row fails a statement, which inside the one transaction of the
// ordinary tests would abort everything after it.
func newRacingRig(t *testing.T) rig {
	t.Helper()
	env := testhelper.Setup(t, testhelper.Committed())
	r := build(t, env, 5)
	looked := false
	r.module.SetLookup(func(ctx context.Context, email emailaddress.Address) (*ent.User, bool, error) {
		if !looked {
			looked = true
			return nil, false, nil
		}
		u, err := r.users.UserByEmail(ctx, email)
		if ent.IsNotFound(err) {
			return nil, false, nil
		}
		return u, err == nil, err
	})
	return r
}

// signUpClosed runs the rig on an Instance whose sign-up is closed: a switch of the self-hosted Mode,
// which no Staff member has set, closes it while the Instance has Users. The switch is the Instance's
// one row and what the refusals here assert is the Sign-up's answer to it, so the test reads a closed
// switch and writes none (signupswitch's own tests set it).
func signUpClosed(env *testhelper.TestEnv) option {
	return func(cfg *registrationConfig) { cfg.signUpSwitch = signupswitch.New(env.DB, false) }
}

// signUpOpen runs the rig on an Instance whose sign-up is open: a Mode that opens it by default, which
// no Staff member has changed, so the test reads an open switch and writes none.
func signUpOpen(env *testhelper.TestEnv) option {
	return func(cfg *registrationConfig) { cfg.signUpSwitch = signupswitch.New(env.DB, true) }
}

// build is the Sign-up over env, with a mail budget of budget per address.
func build(t *testing.T, env *testhelper.TestEnv, budget int, opts ...option) rig {
	t.Helper()
	client, bus := env.DB, env.Bus
	consents := testhelper.ConsentRecords(client, bus)
	acc := users.New(client, bus, testhelper.Passwords(), consents, testhelper.Module[*users.Joining](env), time.Now)
	clock := testhelper.NewClock(time.Now())
	attempts := throttle.NewAttempts(client, clock.Now, throttle.WithRule(throttle.KindSignUp, throttle.ResetRule(budget)))
	q := requests{env: env}
	links := users.NewLinks(acc, authtoken.New("secret", time.Now))
	cfg := registrationConfig{
		signUp:       signup.SignUpConfig{Links: links, Budget: attempts, RequireVerification: true},
		signUpSwitch: testhelper.Module[*signupswitch.Module](env),
	}
	for _, o := range opts {
		o(&cfg)
	}
	members := memberships.New(testhelper.UnscopedOf(client), bus, workspaces.New(client, bus, time.Now), time.Now)
	enrollment := signup.NewEnrollment(bus, acc, members, suspension.NewDefaultSendCap(client, false), cfg.signUpSwitch, nil)
	module := signup.NewRegistration(bus, acc, consents, testhelper.Passwords(), enrollment, cfg.signUp)
	pending := signup.NewPendingSignup(acc, users.NewInvitedAccounts(acc, testhelper.Module[*invitations.Module](env), members), links, consents, enrollment)
	return rig{clock: clock, env: env, db: client, queue: q, module: module, pending: pending, users: acc, consents: consents, links: links}
}

func (r rig) signUp(t *testing.T, name, email, password string) signup.SignUpResult {
	t.Helper()
	// test writes: SignUp is the operation under test: every caller asserts the User, the event or the budget it leaves
	res, err := r.module.SignUp(t.Context(), signup.SignUpInput{Name: name, Email: email, Password: password, SignupItems: requiredAnswers})
	require.NoError(t, err)
	return res
}

func (r rig) user(t *testing.T, email string) *ent.User {
	t.Helper()
	u, err := r.db.User.Query().Where(user.Email(emailaddress.Address(email))).Only(t.Context())
	require.NoError(t, err)
	return u
}

// budgetTaken reports whether a slot of the address's mail budget was taken.
func (r rig) budgetTaken(t *testing.T, email string) bool {
	t.Helper()
	taken, err := r.db.AuthAttempt.Query().Where(authattempt.Email(email), authattempt.KindEQ(throttle.KindSignUp)).Exist(t.Context())
	require.NoError(t, err)
	return taken
}

const password = "form-password-1"

// ADR 0031: a new, an Unverified and a Verified address answer alike and cost the same
// work: a budget slot, one Sign-up browser and exactly one published event each. Only the
// event says which it was, and only the address's owner reads its mail.
func TestEverySignUpDoesTheSameWorkWhateverTheAddress(t *testing.T) {
	r := newRig(t, 5)
	john := r.user(t, fixtures.OwnerJohnEmail)

	fresh := r.signUp(t, "Grace", "grace@example.com", password)
	unverified := r.signUp(t, "Mallory", fixtures.FreshUnverifiedUserEmail, password)
	verified := r.signUp(t, "Mallory", fixtures.OwnerJohnEmail, password)

	assert.NotEmpty(t, unverified.Browser)
	const cookie = `^[0-9a-f]{64}$`
	assert.Regexp(t, cookie, fresh.Browser)
	assert.Regexp(t, cookie, verified.Browser, "the taken address's cookie looks like a new one's")
	johns, err := r.links.SignUpBrowser(john.PasswordHash)
	require.NoError(t, err)
	assert.NotEqual(t, johns, verified.Browser, "and stands for no stored password")
	taken := r.budgetTaken(t, "grace@example.com")
	assert.True(t, taken)
	taken = r.budgetTaken(t, fixtures.FreshUnverifiedUserEmail)
	assert.True(t, taken)
	taken = r.budgetTaken(t, fixtures.OwnerJohnEmail)
	assert.True(t, taken)
	grace := r.user(t, "grace@example.com")
	published := r.queue.published(t)
	assert.Equal(t, []events.DomainEvent{
		verificationRequested(grace.ID, "grace@example.com", 0),
		verificationRequested(fixtures.FreshUnverifiedUserID, fixtures.FreshUnverifiedUserEmail, 1),
		&identityevents.AddressClaimed{Email: fixtures.OwnerJohnEmail, Deliver: true},
	}, published, "one event each, and the taken address's asks for no link")
	after := r.user(t, fixtures.OwnerJohnEmail)
	assert.Equal(t, john.PasswordHash, after.PasswordHash, "a Verified User's password is never replaced")
	assert.Equal(t, john.Name, after.Name)
}

func TestASignUpOfANewAddressCreatesAnUnverifiedUserAndMailsItsLink(t *testing.T) {
	r := newRig(t, 5)

	r.signUp(t, "  Grace  ", "  grace@example.com ", password)

	u := r.user(t, "grace@example.com")
	assert.Equal(t, "Grace", u.Name)
	assert.Nil(t, u.EmailVerifiedAt)
	assert.True(t, credentials.VerifyPassword(u.PasswordHash, password))
	published := r.queue.published(t)
	assert.Equal(t, []events.DomainEvent{verificationRequested(u.ID, "grace@example.com", 0)}, published,
		"the link is the User's")
}

// ADR 0030: a repeated Sign-up of an Unverified address replaces its password, which ends
// the earlier links, and keeps the name it was first given.
func TestARepeatedSignUpOfAnUnverifiedAddressReplacesItsPassword(t *testing.T) {
	r := newRig(t, 5)
	before := r.user(t, fixtures.FreshUnverifiedUserEmail)

	r.signUp(t, "Mallory", fixtures.FreshUnverifiedUserEmail, password)

	after := r.user(t, fixtures.FreshUnverifiedUserEmail)
	assert.True(t, credentials.VerifyPassword(after.PasswordHash, password))
	assert.Equal(t, before.Name, after.Name)
	assert.Nil(t, after.EmailVerifiedAt)
}

// Two Sign-ups of one new address race: the loser's lookup missed, its create meets the
// winner's row on the unique email, and it ends as a repeated Sign-up of the winner.
func TestASignUpThatLosesARaceEndsAsARepeatedSignUpOfTheWinner(t *testing.T) {
	r := newRacingRig(t)

	res := r.signUp(t, "Mallory", fixtures.FreshUnverifiedUserEmail, password)

	assert.NotEmpty(t, res.Browser)
	winner := r.user(t, fixtures.FreshUnverifiedUserEmail)
	assert.True(t, credentials.VerifyPassword(winner.PasswordHash, password), "the loser replaced the winner's password")
	published := r.queue.published(t)
	assert.Equal(t, []events.DomainEvent{verificationRequested(winner.ID, fixtures.FreshUnverifiedUserEmail, 1)}, published)
}

func TestAClosedSignUpRefusesBeforeTheFormOrTheBudgetIsTouched(t *testing.T) {
	env := testhelper.Setup(t)
	r := build(t, env, 1, signUpClosed(env))

	_, err := r.module.SignUp(t.Context(), signup.SignUpInput{Name: "", Email: "not-an-address", Password: "", SignupItems: requiredAnswers})

	require.ErrorIs(t, err, signup.ErrSignupClosed)
	_, err = r.module.SignUp(t.Context(), signup.SignUpInput{Name: "Grace", Email: "grace@example.com", Password: "grace-password-1", SignupItems: requiredAnswers})
	require.ErrorIs(t, err, signup.ErrSignupClosed, "the budget of the address is untouched, so it is still closed rather than throttled")
}

func TestARefusedFormNamesEveryFieldAndCostsNothing(t *testing.T) {
	r := newRig(t, 5)

	_, err := r.module.SignUp(t.Context(), signup.SignUpInput{Name: "  ", Email: "not-an-address", Password: "short", SignupItems: requiredAnswers})

	fields, ok := errors.AsType[*validation.FieldsError](err)
	require.True(t, ok, "got %v", err)
	refused := slices.Sorted(maps.Keys(fields.Messages()))
	assert.Equal(t, []string{"email", "name", "password"}, refused)
	assert.Equal(t, "check the name, email and password", fields.Detail(), "the form's labels, in its order")
	published := r.queue.published(t)
	assert.Empty(t, published)
	taken := r.budgetTaken(t, "not-an-address")
	assert.False(t, taken)
}

// ADR 0030: with verification off the User is Verified at once and welcomed, and no Sign-up
// browser is drawn: no link follows.
func TestWithVerificationOffASignUpMakesAVerifiedUserAndWelcomesIt(t *testing.T) {
	r := newRig(t, 5, verificationOff)

	res := r.signUp(t, "Grace", "grace@example.com", password)

	assert.Empty(t, res.Browser)
	u := r.user(t, "grace@example.com")
	assert.NotNil(t, u.EmailVerifiedAt)
	published := r.queue.published(t)
	assert.Equal(t, []events.DomainEvent{&identityevents.UserSignedUp{UserID: u.ID, Email: "grace@example.com", Name: "Grace"}}, published)
}

// ADR 0031's one exception: with no mail to tell the owner, a Taken address is the answer.
func TestWithVerificationOffATakenAddressIsTheAnswer(t *testing.T) {
	r := newRig(t, 5, verificationOff)
	john := r.user(t, fixtures.OwnerJohnEmail)

	_, err := r.module.SignUp(t.Context(), signup.SignUpInput{Name: "Mallory", Email: fixtures.OwnerJohnEmail, Password: password, SignupItems: requiredAnswers})

	require.ErrorIs(t, err, users.ErrEmailTaken)
	published := r.queue.published(t)
	assert.Empty(t, published)
	stored := r.user(t, fixtures.OwnerJohnEmail)
	assert.Equal(t, john.PasswordHash, stored.PasswordHash)
}

func TestTheSignUpBrowserStandsForThePasswordStoredLast(t *testing.T) {
	r := newRig(t, 5)
	first := r.signUp(t, "Grace", "grace@example.com", password)
	r.clock.Advance(time.Minute)
	latest := r.signUp(t, "Grace", "grace@example.com", password)

	own, err := r.links.SignUpBrowser(r.user(t, "grace@example.com").PasswordHash)

	require.NoError(t, err)
	assert.Equal(t, own, latest.Browser)
	assert.NotEqual(t, own, first.Browser, "the same password typed again is stored anew")
}

// A Sign-up without verification asks the switch in the transaction that creates the User (ADR
// 0237), so a sign-up closed by then creates nobody.
func TestASignUpWithoutVerificationCreatesNobodyOnAClosedInstance(t *testing.T) {
	env := testhelper.Setup(t)
	r := build(t, env, 5, verificationOff, signUpClosed(env))

	_, err := r.module.SignUpVerified(t.Context(), users.NewUser{Name: "Nora", Email: "nora@example.com", PasswordHash: "x"})

	require.ErrorIs(t, err, signup.ErrSignupClosed)
	exists, err := r.db.User.Query().Where(user.Email("nora@example.com")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, exists)
}
