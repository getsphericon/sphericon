package jobs_test

import (
	"cmp"
	"context"
	"errors"
	"io"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contactsource"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/visitsource"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contactmerge"
	"github.com/getsphericon/sphericon/internal/usecase/trackingwithdrawal"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The first and the last Source of Acme's Alice (GLOSSARY: Source, ADR 0425), found from her visits and
// leads by the job each of them queues, and read as a customer reads them.

const (
	sitePage = "https://dest.test/x"
	aDay     = 24 * time.Hour

	scannerUA = "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)"
)

// entry is a visit that started that long ago, to sitePage unless page is another.
type entry struct {
	page       string
	ago        time.Duration
	referrer   string
	campaign   map[string]any
	visitor    string // anonymous when set
	contact    int64  // Alice when neither is set
	repeatable string
}

func enters(t *testing.T, env *testhelper.TestEnv, e entry) {
	t.Helper()
	properties := map[string]any{"url": cmp.Or(e.page, sitePage)}
	maps.Copy(properties, e.campaign)
	if e.referrer != "" {
		properties["referrer"] = e.referrer
	}
	// test writes: the visits whose Sources the callers assert
	publishEvent(t, env, &contactevents.VisitStarted{
		WorkspaceID: fixtures.AcmeID, ContactID: lo.Ternary(e.visitor == "", cmp.Or(e.contact, fixtures.ContactAliceID), 0), VisitorID: e.visitor,
		Properties: properties, OccurredAt: time.Now().Add(-e.ago), DedupID: e.repeatable,
	})
}

func findSources(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	env.PerformEnqueuedJobs(t, contactsources.FindArgs{}, contactsources.FindAllArgs{})
}

func sourcesOfAlice(t *testing.T, env *testhelper.TestEnv) (first, last externalapi.NilContactSource) {
	t.Helper()
	return twoSourcesOf(t, env, fixtures.ContactAliceID)
}

// twoSourcesOf are the first and the last Source of the Contact as the external API answers them.
func twoSourcesOf(t *testing.T, env *testhelper.TestEnv, contactID int64) (first, last externalapi.NilContactSource) {
	t.Helper()
	got, err := env.ExternalScoped(t, apitokens.ScopeContactsRead).ContactsGet(t.Context(), externalapi.ContactsGetParams{
		ContactID: testhelper.EID[externalapi.EntityID](contactID),
	})
	require.NoError(t, err)
	return got.Response.FirstSource, got.Response.LastSource
}

// kindsOfAlice are the kinds of the two, as "first, last".
func kindsOfAlice(t *testing.T, env *testhelper.TestEnv) string {
	t.Helper()
	return kindsOf(t, env, fixtures.ContactAliceID)
}

func kindsOf(t *testing.T, env *testhelper.TestEnv, contactID int64) string {
	t.Helper()
	first, last := twoSourcesOf(t, env, contactID)
	return string(first.Value.Kind) + ", " + string(last.Value.Kind)
}

var (
	bySearch  = entry{ago: 6 * aDay, referrer: "https://www.google.com/"}
	byAd      = entry{ago: 4 * aDay, campaign: map[string]any{"utm_source": "facebook", "utm_medium": "cpc", "utm_id": "120", "utm_campaign": "Spring"}}
	directly  = entry{ago: 2 * aDay}
	fromLogin = entry{ago: aDay, referrer: "https://accounts.google.com/", campaign: map[string]any{"utm_source": "google", "utm_medium": "cpc"}}
	fromSite  = entry{ago: aDay / 2, referrer: "https://help.dest.test/", campaign: map[string]any{"utm_source": "bing", "utm_medium": "cpc"}}
)

// A direct visit, a return from a sign-in page and a move inside the site change no last Source, in
// whatever order the visits come and the jobs run.
func TestTheSourcesAreTheSameInWhateverOrderTheVisitsCome(t *testing.T) {
	inOrder := []entry{bySearch, byAd, directly, fromLogin, fromSite}
	backwards := slices.Clone(inOrder)
	slices.Reverse(backwards)
	for name, visits := range map[string][]entry{
		"in order": inOrder, "backwards": backwards, "mixed": {directly, fromSite, byAd, fromLogin, bySearch},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			for _, v := range visits {
				enters(t, env, v)
			}
			env.PerformEnqueuedJobsNewestFirst(t, contactsources.FindArgs{})

			first, last := sourcesOfAlice(t, env)
			assert.Equal(t, externalapi.ContactSourceKindOrganicSearch, first.Value.Kind)
			assert.Equal(t, "https://www.google.com/", first.Value.Referrer.Value)
			assert.Equal(t, externalapi.ContactSourceKindPaidSocial, last.Value.Kind)
			assert.Equal(t, "120", last.Value.CampaignID.Value)
			assert.Equal(t, "Spring", last.Value.CampaignName.Value)
			assert.True(t, last.Value.UtmTerm.Null, "what the address did not give")
		})
	}
}

// A late visit is found each time its job runs, and a visit reported twice is one.
func TestAVisitThatComesLateMovesTheSources(t *testing.T) {
	env := testhelper.Setup(t)
	enters(t, env, directly)
	findSources(t, env)
	found := kindsOfAlice(t, env)
	require.Equal(t, "direct, direct", found)

	late := byAd
	late.repeatable = "visit-1"
	enters(t, env, late)
	enters(t, env, late)
	findSources(t, env)
	env.RetryJobs(t, contactsources.FindArgs{})
	findSources(t, env)

	again := kindsOfAlice(t, env)
	assert.Equal(t, "paid_social, paid_social", again)
}

func TestAContactWithNoVisitHasNoSourceWhichIsNotDirect(t *testing.T) {
	env := testhelper.Setup(t)
	enters(t, env, fromLogin)
	findSources(t, env)

	first, last := sourcesOfAlice(t, env)

	assert.True(t, first.Null)
	assert.True(t, last.Null)
}

// Identify brings the earlier visits of each browser, whichever is identified first.
func TestIdentifyBringsTheEarlierVisitsOfEachVisitor(t *testing.T) {
	for name, order := range map[string][]string{"phone first": {"v-phone", "v-laptop"}, "laptop first": {"v-laptop", "v-phone"}} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			onPhone, onLaptop := bySearch, byAd
			onPhone.visitor, onLaptop.visitor = "v-phone", "v-laptop"
			enters(t, env, onPhone)
			enters(t, env, onLaptop)
			enters(t, env, directly)
			findSources(t, env)
			found := kindsOfAlice(t, env)
			require.Equal(t, "direct, direct", found)

			for _, visitor := range order {
				identifyAs(t, env, visitors.Ref{VisitorID: visitor})
			}
			findSources(t, env)

			again := kindsOfAlice(t, env)
			assert.Equal(t, "organic_search, paid_social", again)
		})
	}
}

// The Contact a Merge keeps has the first Source of the one and the last of the other, whichever is kept,
// and nothing is left of the Sources of the one that goes.
func TestAMergeFindsTheSourcesInTheVisitsOfBoth(t *testing.T) {
	for name, pair := range map[string]struct{ kept, gone int64 }{
		"the older visit joins the newer": {kept: fixtures.ContactAliceID, gone: fixtures.ContactBobID},
		"the newer visit joins the older": {kept: fixtures.ContactBobID, gone: fixtures.ContactAliceID},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			older := bySearch
			older.contact = fixtures.ContactBobID
			enters(t, env, older)
			enters(t, env, byAd)
			findSources(t, env)
			found := foundOf(t, env)
			require.Equal(t, []int64{fixtures.ContactAliceID, fixtures.ContactBobID}, found)

			// test writes: the Merge is the operation under test
			err := mergeInto(t, env, pair.kept, pair.gone)()
			require.NoError(t, err)
			findSources(t, env)

			got := kindsOf(t, env, pair.kept)
			assert.Equal(t, "organic_search, paid_social", got)
			left := foundOf(t, env)
			assert.Equal(t, []int64{pair.kept}, left)
		})
	}
}

// A Find that read the visits before the Merge waits for the Contact the Merge holds, here while the Merge
// waits for an Event it moves. Neither fails, and the job of the Merge has the last word.
func TestAMergeAndAFindOfTheSameContactBothEnd(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	acme := env.DB.Scoped(fixtures.AcmeID)
	older := bySearch
	older.contact = fixtures.ContactBobID
	enters(t, env, older)
	enters(t, env, byAd)
	env.DeleteJobs(t, contactsources.FindArgs{})
	merge := testhelper.Writer{Name: "merge", Run: mergeInto(t, env, fixtures.ContactAliceID, fixtures.ContactBobID)}
	release := env.HoldOpen(t, acme, func(ts *ent.Scoped) error {
		_, err := ts.Event().Query().Where(event.ContactID(fixtures.ContactBobID)).ForUpdate().IDs(t.Context())
		return err
	})
	find := testhelper.Writer{Name: "find", Run: func() error {
		// test writes: the Find that races the Merge is the operation under test
		return testhelper.Module[*contactsources.Module](env).Find(t.Context(), acme, fixtures.ContactAliceID)
	}}

	errs := env.QueueBehind(t, release, merge, find)

	require.NoError(t, errs[merge.Name])
	require.NoError(t, errs[find.Name])
	findSources(t, env)
	got := kindsOfAlice(t, env)
	assert.Equal(t, "organic_search, paid_social", got)
}

// mergeInto previews the Merge of the Contact gone into kept and returns what confirms it.
func mergeInto(t *testing.T, env *testhelper.TestEnv, kept, gone int64) func() error {
	t.Helper()
	merges, acme := testhelper.Module[*contactmerge.UseCase](env), env.DB.Scoped(fixtures.AcmeID)
	choice := contactmerge.Choice{OtherID: gone}
	preview, err := merges.Preview(t.Context(), acme, kept, choice)
	require.NoError(t, err)
	return func() error {
		// test writes: the Merge is the operation under test, checked by every caller
		return merges.Merge(t.Context(), acme, kept, contactmerge.Confirmation{Choice: choice, Token: preview.Token, UserID: fixtures.OwnerJohnID})
	}
}

// The visit a click on a Broadcast's link opens is of that Broadcast, also when the browser is
// identified only later. The visit after it is not.
func TestAVisitAfterAClickIsOfTheMessage(t *testing.T) {
	env := testhelper.Setup(t)
	aliceClicks(t, env)
	enters(t, env, entry{visitor: "v-mail", referrer: "https://mail.example.com/"})
	identifyAs(t, env, visitors.Ref{VisitorID: "v-mail"})
	findSources(t, env)

	_, opened := sourcesOfAlice(t, env)
	enters(t, env, entry{ago: -time.Minute, referrer: "https://blog.example.org/"})
	findSources(t, env)
	first, next := sourcesOfAlice(t, env)

	msg, err := env.DB.Scoped(fixtures.AcmeID).OutboundMessage().Get(t.Context(), fixtures.OutboundMessageTrackingSampleID)
	require.NoError(t, err)
	assert.Equal(t, externalapi.ContactSourceKindMessage, opened.Value.Kind)
	assert.Equal(t, testhelper.EID[externalapi.EntityID](*msg.BroadcastID), opened.Value.BroadcastID.Value)
	assert.Equal(t, externalapi.ContactSourceKindMessage, first.Value.Kind)
	assert.Equal(t, externalapi.ContactSourceKindReferral, next.Value.Kind, "the click opened the visit before")
}

func TestAVisitAfterAClickOnAnAutomationsMessageIsOfTheAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	clicksOn(t, env, fixtures.OutboundMessageAutomationTrackedID, browserUA)
	enters(t, env, entry{})
	findSources(t, env)

	_, last := sourcesOfAlice(t, env)

	msg, err := env.DB.Scoped(fixtures.AcmeID).OutboundMessage().Get(t.Context(), fixtures.OutboundMessageAutomationTrackedID)
	require.NoError(t, err)
	assert.Equal(t, externalapi.ContactSourceKindMessage, last.Value.Kind)
	assert.Equal(t, testhelper.EID[externalapi.EntityID](*msg.AutomationID), last.Value.AutomationID.Value)
	assert.True(t, last.Value.BroadcastID.Null)
}

// A scanner that follows the link brings nobody, and a click made on the site does not claim an
// arrival from a search on another page just after it. The page the link leads to is the message's,
// whatever page the webmail sent the person through.
func TestAVisitIsOfAMessageOnlyWhenItsLinkBroughtIt(t *testing.T) {
	for name, tc := range map[string]struct {
		userAgent, page, referrer, want string
	}{
		"a scanner's click":        {userAgent: scannerUA, want: "direct, direct"},
		"an arrival from a search": {userAgent: browserUA, page: "https://dest.test/pricing", referrer: "https://www.google.com/", want: "organic_search, organic_search"},
		"the page of the link":     {userAgent: browserUA, page: sitePage, referrer: "https://www.google.com/", want: "message, message"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			clicksOn(t, env, fixtures.OutboundMessageTrackingSampleID, tc.userAgent)
			enters(t, env, entry{page: tc.page, referrer: tc.referrer})
			findSources(t, env)

			got := kindsOfAlice(t, env)

			assert.Equal(t, tc.want, got)
		})
	}
}

// A refusal of tracking deletes the clicks of the messages before it, and the visit is no more of one.
func TestARefusalOfTrackingTakesTheMessageFromTheSource(t *testing.T) {
	env := testhelper.Setup(t)
	aliceClicks(t, env)
	enters(t, env, entry{})
	findSources(t, env)
	found := kindsOfAlice(t, env)
	require.Equal(t, "message, message", found)
	msg, err := env.DB.Scoped(fixtures.AcmeID).OutboundMessage().Query().Where(outboundmessage.ID(fixtures.OutboundMessageTrackingSampleID)).Only(t.Context())
	require.NoError(t, err)

	// test writes: the reach-back of the refusal is what changes the Sources
	err = testhelper.Module[*trackingwithdrawal.UseCase](env).Withdraw(t.Context(), env.DB.Scoped(fixtures.AcmeID),
		trackingwithdrawal.Refusal{Channel: channels.Email, Destination: msg.Destination})
	require.NoError(t, err)
	findSources(t, env)

	again := kindsOfAlice(t, env)
	assert.Equal(t, "direct, direct", again)
}

func TestALeadOfAnAdPlatformsFormIsAPaidSourceWithItsCampaign(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the lead whose Source is asserted
	publishEvent(t, env, &events.CollectedEvent{
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Action: visitsource.ActionLead, OccurredAt: time.Now().Add(-aDay),
		Properties: map[string]any{"leadId": "l-1", "platform": "ig", "campaignId": "120", "campaignName": "Spring"},
	})
	findSources(t, env)

	first, last := sourcesOfAlice(t, env)
	assert.Equal(t, externalapi.ContactSourceKindPaidSocial, first.Value.Kind)
	assert.Equal(t, "120", first.Value.CampaignID.Value)
	assert.Equal(t, "Spring", last.Value.CampaignName.Value)
}

// A last Source behind more direct visits than one read takes is still found.
func TestTheLastSourceIsFoundBehindALongHistoryOfDirectVisits(t *testing.T) {
	env := testhelper.Setup(t)
	enters(t, env, byAd)
	require.NoError(t, env.Bus.WithinTx(t.Context(), func(tx *ent.Client) error {
		return env.Bus.PublishManyIn(t.Context(), tx, lo.Times(250, func(i int) events.Publication {
			return events.Publication{Event: &contactevents.VisitStarted{
				WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Properties: map[string]any{"url": sitePage},
				OccurredAt: time.Now().Add(-time.Duration(i) * time.Minute),
			}}
		}))
	}))

	findSources(t, env)

	found := kindsOfAlice(t, env)
	assert.Equal(t, "paid_social, paid_social", found)
}

// A change of the referrers the Workspace leaves out applies to the visits before it, both ways.
func TestAChangeOfTheExcludedReferrersFindsTheSourcesAgain(t *testing.T) {
	env := testhelper.Setup(t)
	exclude := func(hosts ...siteapi.ListedHostname) {
		leaveOut(t, env, hosts...)
		findSources(t, env)
	}
	enters(t, env, byAd)
	enters(t, env, entry{ago: aDay, referrer: "https://secure.bank.example/3ds"})
	findSources(t, env)
	found := kindsOfAlice(t, env)
	require.Equal(t, "paid_social, referral", found)

	exclude("bank.example")
	again := kindsOfAlice(t, env)
	assert.Equal(t, "paid_social, paid_social", again)

	exclude()
	back := kindsOfAlice(t, env)
	assert.Equal(t, "paid_social, referral", back)
}

// A site the Workspace lists for its Link identity tokens is its own, whatever its domain.
func TestAMoveBetweenTheWorkspacesOwnSitesIsNoSource(t *testing.T) {
	env := testhelper.Setup(t)
	enters(t, env, byAd)
	enters(t, env, entry{ago: aDay, referrer: "https://www.dest.example/cart"})
	findSources(t, env)
	found := kindsOfAlice(t, env)
	require.Equal(t, "paid_social, referral", found)

	linkTo(t, env, "dest.test", "dest.example")
	findSources(t, env)

	again := kindsOfAlice(t, env)
	assert.Equal(t, "paid_social, paid_social", again)
}

// leaveOut sets the excluded referrers of Acme.
func leaveOut(t *testing.T, env *testhelper.TestEnv, hosts ...siteapi.ListedHostname) {
	t.Helper()
	err := setExcludedReferrers(t, env.SiteActor(t, fixtures.OwnerJohnEmail), hosts...)
	require.NoError(t, err)
}

func setExcludedReferrers(t *testing.T, owner *siteapi.Client, hosts ...siteapi.ListedHostname) error {
	t.Helper()
	// test writes: the setting whose effect on the earlier visits is asserted
	_, err := owner.SiteWorkspacesSetExcludedReferrers(t.Context(),
		&siteapi.SiteSetExcludedReferrersInput{ExcludedReferrers: hosts},
		siteapi.SiteWorkspacesSetExcludedReferrersParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	return err
}

// linkTo sets the sites of Acme's Link identity tokens.
func linkTo(t *testing.T, env *testhelper.TestEnv, hosts ...siteapi.ListedHostname) {
	t.Helper()
	// test writes: the setting whose effect on the earlier visits is asserted
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteWorkspacesSetLinkIdentity(t.Context(),
		&siteapi.SiteSetLinkIdentityInput{LinkIdentityEnabled: true, LinkIdentityHosts: hosts},
		siteapi.SiteWorkspacesSetLinkIdentityParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
}

// A lead recorded before the Sources were gives them with the next change of the hosts left out.
func TestAChangeFindsTheSourcesOfWhatWasRecordedBefore(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the lead recorded before the Sources were
	publishEvent(t, env, &events.CollectedEvent{
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Action: visitsource.ActionLead, OccurredAt: time.Now().Add(-300 * aDay),
		Properties: map[string]any{"leadId": "l-1", "platform": "ig"},
	})
	env.DeleteJobs(t, contactsources.FindArgs{})

	leaveOut(t, env, "bank.example")
	env.PerformEnqueuedJobs(t, contactsources.FindAllArgs{})

	got := kindsOfAlice(t, env)
	assert.Equal(t, "paid_social, paid_social", got)
}

// Another order of the same hosts, or a host moved to the other list, leaves out nothing new.
func TestTheSameHostsLeftOutFindNothingAgain(t *testing.T) {
	env := testhelper.Setup(t)
	linkTo(t, env, "dest.test", "dest.example")
	env.DeleteJobs(t, contactsources.FindAllArgs{})

	linkTo(t, env, "dest.example", "dest.test")
	leaveOut(t, env, "dest.test")

	queued := env.JobsOf(t, contactsources.FindAllArgs{}.Kind())
	assert.Empty(t, queued)
}

// Of two saves at once the later one compares its hosts with those the earlier one left, so putting back the
// list both of them started from still finds the Sources again.
func TestASaveBehindAnotherComparesWithItsHosts(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	save := func(name string, hosts ...siteapi.ListedHostname) testhelper.Writer {
		return testhelper.Writer{Name: name, Run: func() error { return setExcludedReferrers(t, owner, hosts...) }}
	}

	errs := env.QueueBehindWorkspaceLock(t, env.DB.Scoped(fixtures.AcmeID), save("adds a host", "bank.example"), save("puts the list back"))

	require.NoError(t, errs["adds a host"])
	require.NoError(t, errs["puts the list back"])
	queued := env.JobsOf(t, contactsources.FindAllArgs{}.Kind())
	leftOut := lo.Map(queued, func(args map[string]any, _ int) any { return args["leftOut"] })
	assert.Equal(t, []any{[]any{"bank.example"}, nil}, leftOut)
}

// A try whose time is up queues the one that goes on after the Contact it did, and a later change of the
// hosts ends the search of the one before.
func TestALaterChangeEndsTheSearchOfTheOneBefore(t *testing.T) {
	env := testhelper.Setup(t)
	sources, acme := testhelper.Module[*contactsources.Module](env), env.DB.Scoped(fixtures.AcmeID)
	visitsOf(t, env, fixtures.ContactAliceID, fixtures.ContactBobID)
	env.DeleteJobs(t, contactsources.FindArgs{})
	older := contactsources.FindAllArgs{WorkspaceID: fixtures.AcmeID, LeftOut: []string{"bank.example"}}
	leaveOut(t, env, "bank.example")
	env.DeleteJobs(t, contactsources.FindAllArgs{})

	// test writes: a try with no time left is the operation under test
	err := sources.FindAll(t.Context(), acme, older, time.Now().Add(-time.Hour))
	require.NoError(t, err)

	found := foundOf(t, env)
	assert.Equal(t, []int64{fixtures.ContactAliceID}, found)
	next := env.JobsOf(t, older.Kind())
	goesOn := []map[string]any{{"workspaceId": float64(fixtures.AcmeID), "leftOut": []any{"bank.example"}, "after": float64(fixtures.ContactAliceID)}}
	assert.Equal(t, goesOn, next)

	leaveOut(t, env, "other.example")
	env.DeleteJobs(t, contactsources.FindAllArgs{})
	older.After = fixtures.ContactAliceID
	// test writes: the next try of the older search is what must do nothing
	err = sources.FindAll(t.Context(), acme, older, time.Now().Add(time.Hour))
	require.NoError(t, err)

	still := foundOf(t, env)
	assert.Equal(t, []int64{fixtures.ContactAliceID}, still)
	queued := env.JobsOf(t, older.Kind())
	assert.Empty(t, queued)
}

// A Contact whose Sources cannot be found stops none of the others, and has them once its own job can.
func TestAContactThatFailsStopsNoOther(t *testing.T) {
	env := testhelper.Setup(t)
	visitsOf(t, env, fixtures.ContactAliceID, fixtures.ContactBobID)
	env.DeleteJobs(t, contactsources.FindArgs{})
	failing := true
	env.Unscoped.ContactSource.Use(func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, mutation ent.Mutation) (ent.Value, error) {
			id, _ := mutation.Field(contactsource.FieldContactID)
			if failing && id == int64(fixtures.ContactAliceID) {
				return nil, errors.New("the row cannot be written")
			}
			return next.Mutate(ctx, mutation)
		})
	})

	leaveOut(t, env, "bank.example")
	env.PerformEnqueuedJobs(t, contactsources.FindAllArgs{})

	others := foundOf(t, env)
	assert.Equal(t, []int64{fixtures.ContactBobID}, others)

	failing = false
	env.PerformEnqueuedJobs(t, contactsources.FindArgs{})
	all := foundOf(t, env)
	assert.Equal(t, []int64{fixtures.ContactAliceID, fixtures.ContactBobID}, all)
}

// visitsOf records a visit of each of the Contacts of Acme.
func visitsOf(t *testing.T, env *testhelper.TestEnv, contactIDs ...int64) {
	t.Helper()
	for _, id := range contactIDs {
		// test writes: the visits whose Sources the callers assert
		publishEvent(t, env, &contactevents.VisitStarted{
			WorkspaceID: fixtures.AcmeID, ContactID: id, Properties: map[string]any{"url": sitePage}, OccurredAt: time.Now().Add(-aDay),
		})
	}
}

// foundOf are those of Alice and Bob whose Sources are kept.
func foundOf(t *testing.T, env *testhelper.TestEnv) []int64 {
	t.Helper()
	rows := env.DB.Scoped(fixtures.AcmeID).ContactSource().Query().
		Where(contactsource.ContactIDIn(fixtures.ContactAliceID, fixtures.ContactBobID)).AllX(t.Context())
	ids := lo.Uniq(lo.Map(rows, func(r *ent.ContactSource, _ int) int64 { return r.ContactID }))
	slices.Sort(ids)
	return ids
}

// The visits of a Contact stay its own, and so do its Sources, when another who was identified in the same
// browser later is erased. The visits there of nobody go.
func TestAnErasureLeavesTheVisitsOfWhoUsedTheBrowserBefore(t *testing.T) {
	env := testhelper.Setup(t)
	browser := visitors.Ref{VisitorID: "v-shared"}
	before := byAd
	before.visitor = browser.VisitorID
	enters(t, env, before)
	identifyAs(t, env, browser)
	findSources(t, env)
	found := kindsOfAlice(t, env)
	require.Equal(t, "paid_social, paid_social", found)
	identifyContact(t, env, browser, fixtures.ContactBobID)
	nobodys := directly
	nobodys.visitor = browser.VisitorID
	enters(t, env, nobodys)

	// test writes: the Erasure is the operation under test
	err := env.ExternalScoped(t, apitokens.ScopeContactsErase).ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{
		ContactID: testhelper.EID[externalapi.EntityID](fixtures.ContactBobID),
	})
	require.NoError(t, err)
	leaveOut(t, env, "bank.example")
	findSources(t, env)

	again := kindsOfAlice(t, env)
	assert.Equal(t, "paid_social, paid_social", again)
	left, err := env.DB.Scoped(fixtures.AcmeID).Event().Query().
		Where(event.VisitorID(browser.VisitorID), event.Action(systemevent.VisitStarted)).All(t.Context())
	require.NoError(t, err)
	owners := lo.Map(left, func(e *ent.Event, _ int) int64 { return lo.FromPtr(e.ContactID) })
	assert.Equal(t, []int64{fixtures.ContactAliceID}, owners)
}

// The Data export of who uses the browser next holds its anonymous visits, and none of the Contact's
// who used it before.
func TestADataExportLeavesOutTheVisitsOfWhoUsedTheBrowserBefore(t *testing.T) {
	env := testhelper.Setup(t)
	browser := visitors.Ref{VisitorID: "v-shared"}
	before := byAd
	before.visitor, before.page = browser.VisitorID, "https://dest.test/before"
	enters(t, env, before)
	identifyAs(t, env, browser)
	identifyContact(t, env, browser, fixtures.ContactBobID)
	nobodys := directly
	nobodys.visitor, nobodys.page = browser.VisitorID, "https://dest.test/nobody"
	enters(t, env, nobodys)

	// test writes: the Data export is the operation under test; it records its Audit entry
	res, err := env.ExternalScoped(t, apitokens.ScopeContactsExport).ContactDataExportsCreate(t.Context(), externalapi.ContactDataExportsCreateParams{
		ContactID: testhelper.EID[externalapi.EntityID](fixtures.ContactBobID),
	})
	require.NoError(t, err)
	download, ok := res.(*externalapi.ContactDataExportsCreateOKHeaders)
	require.True(t, ok, "%T", res)
	export, err := io.ReadAll(download.Response)
	require.NoError(t, err)

	assert.Contains(t, string(export), nobodys.page)
	assert.NotContains(t, string(export), before.page)
}

// A Contact whose only visit is a Source no more has none.
func TestAContactLeftWithNoVisitThatCountsLosesItsSources(t *testing.T) {
	env := testhelper.Setup(t)
	enters(t, env, entry{ago: aDay, referrer: "https://secure.bank.example/3ds"})
	findSources(t, env)
	found := foundOf(t, env)
	require.Equal(t, []int64{fixtures.ContactAliceID}, found)

	leaveOut(t, env, "bank.example")
	findSources(t, env)

	left := foundOf(t, env)
	assert.Empty(t, left)
}

// An Erasure leaves nothing of the Sources, nor does a job that was waiting as it ran.
func TestAnErasureLeavesNoSource(t *testing.T) {
	env := testhelper.Setup(t)
	enters(t, env, byAd)
	findSources(t, env)
	enters(t, env, bySearch)

	// test writes: the Erasure is the operation under test
	err := env.ExternalScoped(t, apitokens.ScopeContactsErase).ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{
		ContactID: testhelper.EID[externalapi.EntityID](fixtures.ContactAliceID),
	})
	require.NoError(t, err)
	findSources(t, env)

	left, err := env.DB.Scoped(fixtures.AcmeID).ContactSource().Query().Where(contactsource.ContactID(fixtures.ContactAliceID)).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, left)
	visits, err := env.DB.Scoped(fixtures.AcmeID).Event().Query().Where(event.Action(systemevent.VisitStarted)).All(t.Context())
	require.NoError(t, err)
	for _, visit := range visits {
		assert.Nil(t, visit.ContactID)
		assert.Empty(t, visit.Properties, "nothing says where the person came from")
	}
}
