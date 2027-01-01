package collect_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/visitor"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A Link identity token (ADR 0160) binds the Visitor the tracker presents it with to the recipient's
// Contact as a claim binds (ADR 0171): only an anonymous Visitor or one already that Contact's, its
// anonymous Events stitched, none of its Bindings handed over. The collect call answers 204
// whatever it binds. Trailhead has the Link identity tokens on, Acme has them off.

// linkToken is the Link identity token a tracked link's click gives the Contact, for a message sent at sentAt.
func linkToken(t *testing.T, env *testhelper.TestEnv, workspaceID, contactID int64, sentAt time.Time) string {
	t.Helper()
	token, err := env.Tracker.LinkIdentityToken(messagetoken.LinkIdentity{WorkspaceID: workspaceID, ContactID: contactID}, sentAt)
	require.NoError(t, err)
	return token
}

func fakeLinkIdentityForm(_ *gofakeit.Faker, visitorID, token string) *collectapi.CollectLinkIdentityInput {
	return &collectapi.CollectLinkIdentityInput{VisitorID: visitorID, Token: token}
}

// visitorContact is the Contact the Workspace's Visitor is bound to, 0 while it is anonymous or not seen.
func visitorContact(t *testing.T, env *testhelper.TestEnv, workspaceID int64, visitorID string) int64 {
	t.Helper()
	vis, err := env.Unscoped.Visitor.Query().Where(visitor.WorkspaceID(workspaceID), visitor.VisitorID(visitorID)).Only(t.Context())
	if ent.IsNotFound(err) {
		return 0
	}
	require.NoError(t, err)
	return lo.FromPtr(vis.ContactID)
}

// An anonymous Visitor arriving with a valid token is bound to the Contact, and its earlier
// anonymous page views become the Contact's.
func TestALinkIdentityTokenBindsAnAnonymousVisitorAndStitchesItsPageViews(t *testing.T) {
	env := testhelper.Setup(t)
	token := linkToken(t, env, fixtures.TrailheadID, fixtures.ContactTrailheadReaderID, time.Now())
	form := fakeLinkIdentityForm(gofakeit.New(1), fixtures.VisitorTrailheadAnonymousVisitorID, token)

	err := env.CollectWithKey(t, fixtures.TrailheadCollectKey).CollectLinkIdentitiesCreate(t.Context(), form)

	require.NoError(t, err)
	bound := visitorContact(t, env, fixtures.TrailheadID, fixtures.VisitorTrailheadAnonymousVisitorID)
	assert.Equal(t, int64(fixtures.ContactTrailheadReaderID), bound)
	stitched := env.Unscoped.Event.GetX(t.Context(), fixtures.EventTrailheadAnonymousVisitID)
	assert.Equal(t, new(int64(fixtures.ContactTrailheadReaderID)), stitched.ContactID)
	other := env.Unscoped.Event.Query().Where(event.VisitorID(fixtures.VisitorTrailheadSecondVisitorID)).OnlyX(t.Context())
	assert.Nil(t, other.ContactID, "another device stays anonymous")
}

// A token that stands binds nobody in a Workspace whose Link identity tokens are off, as after it turns
// them off.
func TestALinkIdentityTokenBindsNothingWhereTheWorkspaceHasThemOff(t *testing.T) {
	env := testhelper.Setup(t)
	token := linkToken(t, env, fixtures.AcmeID, fixtures.ContactBobID, time.Now())
	form := fakeLinkIdentityForm(gofakeit.New(1), fixtures.EventAnonymousFirstVisitorID, token)

	err := env.CollectAcme(t).CollectLinkIdentitiesCreate(t.Context(), form)

	require.NoError(t, err)
	bound := visitorContact(t, env, fixtures.AcmeID, fixtures.EventAnonymousFirstVisitorID)
	assert.Zero(t, bound)
}

// A Visitor of another Contact stays where it is.
func TestALinkIdentityTokenLeavesAVisitorOfAnotherContact(t *testing.T) {
	env := testhelper.Setup(t)
	token := linkToken(t, env, fixtures.TrailheadID, fixtures.ContactTrailheadReaderID, time.Now())
	form := fakeLinkIdentityForm(gofakeit.New(1), fixtures.VisitorTrailheadOtherVisitorID, token)

	err := env.CollectWithKey(t, fixtures.TrailheadCollectKey).CollectLinkIdentitiesCreate(t.Context(), form)

	require.NoError(t, err)
	bound := visitorContact(t, env, fixtures.TrailheadID, fixtures.VisitorTrailheadOtherVisitorID)
	assert.Equal(t, int64(fixtures.ContactTrailheadOtherID), bound)
}

// A claimed Identify leaves a Visitor of another Contact where it is too: a wrong binding (a forwarded
// message) is corrected only by a proven Identify.
func TestAClaimedIdentifyLeavesAVisitorOfAnotherContact(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeCollectIdentifyForm(gofakeit.New(1))
	form.VisitorID = fixtures.VisitorTrailheadOtherVisitorID
	form.Email = collectapi.NewOptNilEmailAddress(fixtures.ContactTrailheadReaderEmail)

	err := env.CollectWithKey(t, fixtures.TrailheadCollectKey).CollectIdentifyCreate(t.Context(), form)

	require.NoError(t, err)
	bound := visitorContact(t, env, fixtures.TrailheadID, fixtures.VisitorTrailheadOtherVisitorID)
	assert.Equal(t, int64(fixtures.ContactTrailheadOtherID), bound)
}

// A Telegram chat started from the Visitor before the token binds it stays out of the Contact's
// Bindings: no telegram.bound is recorded.
func TestALinkIdentityTokenHandsTheContactNoneOfTheVisitorsChats(t *testing.T) {
	env := testhelper.Setup(t)
	token := linkToken(t, env, fixtures.TrailheadID, fixtures.ContactTrailheadReaderID, time.Now())
	form := fakeLinkIdentityForm(gofakeit.New(1), fixtures.VisitorTrailheadChatVisitorID, token)

	err := env.CollectWithKey(t, fixtures.TrailheadCollectKey).CollectLinkIdentitiesCreate(t.Context(), form)

	require.NoError(t, err)
	bound := visitorContact(t, env, fixtures.TrailheadID, fixtures.VisitorTrailheadChatVisitorID)
	assert.Equal(t, int64(fixtures.ContactTrailheadReaderID), bound)
	chat := env.Unscoped.Binding.GetX(t.Context(), fixtures.BindingTrailheadVisitorChatID)
	assert.Nil(t, chat.ContactID, "the chat stays the Visitor's")
	readers := env.Unscoped.Binding.Query().Where(binding.ContactID(fixtures.ContactTrailheadReaderID)).IDsX(t.Context())
	assert.Empty(t, readers)
	boundEvents := env.QueuedMatching(t, systemevent.TelegramBound, nil)
	assert.Empty(t, boundEvents)
}

// A token that does not stand binds nothing, and the call answers as for one that does.
func TestATokenThatDoesNotStandBindsNothing(t *testing.T) {
	reader := messagetoken.LinkIdentity{WorkspaceID: fixtures.TrailheadID, ContactID: fixtures.ContactTrailheadReaderID}
	for name, token := range map[string]func(t *testing.T, env *testhelper.TestEnv) string{
		"expired": func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return linkToken(t, env, reader.WorkspaceID, reader.ContactID, time.Now().Add(-8*24*time.Hour))
		},
		// Another Workspace's signature over this Workspace's Contact.
		"another's": func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return linkToken(t, env, fixtures.GlobexID, reader.ContactID, time.Now())
		},
		"a bad signature": func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			forged, err := messagetoken.New(env.Cipher, "another-secret", "https://app.test", time.Now).LinkIdentityToken(reader, time.Now())
			require.NoError(t, err)
			return forged
		},
		"an unsubscribe": func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			unsubscribe, err := env.Tracker.UnsubscribeURL(linktarget.Unsubscribe{
				Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: fixtures.ContactTrailheadReaderEmail,
				WorkspaceID: reader.WorkspaceID, ContactID: reader.ContactID,
			})
			require.NoError(t, err)
			return unsubscribe[len(env.Tracker.Origin())+len("/e/u/"):]
		},
		"a confirmation": func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			confirm, err := env.Tracker.ConfirmURL(linktarget.Confirmation{
				Destination: fixtures.ContactTrailheadReaderEmail, WorkspaceID: reader.WorkspaceID, ContactID: reader.ContactID,
			})
			require.NoError(t, err)
			return confirm[len(env.Tracker.Origin())+len("/e/confirm/"):]
		},
		"a gone Contact's": func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return linkToken(t, env, reader.WorkspaceID, 999999, time.Now())
		},
		"not a token": func(*testing.T, *testhelper.TestEnv) string { return "garbage" },
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			form := fakeLinkIdentityForm(gofakeit.New(1), fixtures.VisitorTrailheadAnonymousVisitorID, token(t, env))

			err := env.CollectWithKey(t, fixtures.TrailheadCollectKey).CollectLinkIdentitiesCreate(t.Context(), form)

			require.NoError(t, err)
			bound := visitorContact(t, env, fixtures.TrailheadID, fixtures.VisitorTrailheadAnonymousVisitorID)
			assert.Zero(t, bound)
		})
	}
}

// A request whose User-Agent names a known crawler binds nothing.
func TestALinkIdentityTokenFromACrawlerBindsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	// CollectVia carries Acme's key, which the editor replaces with Trailhead's.
	crawler := env.CollectVia(t, collectapi.WithRequestEditor(func(ctx context.Context, req *http.Request) error {
		req.Header.Set("X-Collect-Key", fixtures.TrailheadCollectKey)
		return testhelper.WithUserAgent("Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)")(ctx, req)
	}))
	token := linkToken(t, env, fixtures.TrailheadID, fixtures.ContactTrailheadReaderID, time.Now())
	form := fakeLinkIdentityForm(gofakeit.New(1), fixtures.VisitorTrailheadAnonymousVisitorID, token)

	err := crawler.CollectLinkIdentitiesCreate(t.Context(), form)

	require.NoError(t, err)
	bound := visitorContact(t, env, fixtures.TrailheadID, fixtures.VisitorTrailheadAnonymousVisitorID)
	assert.Zero(t, bound)
}
