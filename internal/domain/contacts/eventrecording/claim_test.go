package eventrecording_test

import (
	"context"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/foxcpp/go-mockdns"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/addresscheck"
	"github.com/getsphericon/sphericon/internal/kernel/batch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
)

// person is what a claim leaves on the Contact it creates.
type person struct {
	SubjectID, Email, Phone string
	Source                  contactsource.Source
}

func personOf(c *ent.Contact) person {
	return person{SubjectID: lo.FromPtr(c.SubjectID), Email: lo.FromPtr(c.Email).String(), Phone: lo.FromPtr(c.Phone), Source: c.Source}
}

// createdSince are the Contacts of Acme newer than the newest one of before, oldest first.
func createdSince(t *testing.T, env *testhelper.TestEnv, before int64) []person {
	t.Helper()
	rows, err := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.AcmeID), contact.IDGT(before)).Order(ent.Asc(contact.FieldID)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(c *ent.Contact, _ int) person { return personOf(c) })
}

func newestContact(t *testing.T, env *testhelper.TestEnv) int64 {
	t.Helper()
	id, err := env.Unscoped.Contact.Query().Order(ent.Desc(contact.FieldID)).FirstID(t.Context())
	require.NoError(t, err)
	return id
}

// A live Event of someone new creates the Contact its keys name, as a claim without consent, and
// is that Contact's (ADR 0396).
func TestRecordClaimsAContactForSomeoneNew(t *testing.T) {
	for name, tc := range map[string]struct {
		in   eventrecording.Input
		want person
	}{
		"by subject id": {eventrecording.Input{SubjectID: "new-1"}, person{SubjectID: "new-1", Source: contactsource.DataSource}},
		"by email":      {eventrecording.Input{Email: new("New@example.com")}, person{Email: "new@example.com", Source: contactsource.DataSource}},
		"by phone":      {eventrecording.Input{Phone: new("+1 415 555 0199")}, person{Phone: "+14155550199", Source: contactsource.DataSource}},
		"without a phone that cannot be read": {
			eventrecording.Input{SubjectID: "new-1", Phone: new("555")}, person{SubjectID: "new-1", Source: contactsource.DataSource},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			before := newestContact(t, env)
			tc.in.Action, tc.in.ClientEventID = "signup", "signup-1"

			for range 2 {
				require.NoError(t, newModule(env).Record(t.Context(), env.DB.Scoped(fixtures.AcmeID), []eventrecording.Input{tc.in}))
			}

			created := createdSince(t, env, before)
			assert.Equal(t, []person{tc.want}, created, "the repeat creates none")
			claimed := newestContact(t, env)
			attached := lo.Map(queuedCollected(t, env), func(e *events.CollectedEvent, _ int) int64 { return e.ContactID })
			assert.Equal(t, []int64{claimed}, attached, "the Event is the new Contact's")
		})
	}
}

// Two Events of one new person in a batch are of one Contact.
func TestRecordClaimsOneContactForTheEventsOfABatch(t *testing.T) {
	env := testhelper.Setup(t)
	before := newestContact(t, env)

	require.NoError(t, newModule(env).Record(t.Context(), env.DB.Scoped(fixtures.AcmeID), []eventrecording.Input{
		{Email: new("new@example.com"), Action: "signup"},
		{Email: new("new@example.com"), Action: "page_view"},
	}))

	created := createdSince(t, env, before)
	assert.Equal(t, []person{{Email: "new@example.com", Source: contactsource.DataSource}}, created)
	got := queuedCollected(t, env)
	contactIDs := lo.Map(got, func(e *events.CollectedEvent, _ int) int64 { return e.ContactID })
	claimed := newestContact(t, env)
	assert.Equal(t, []int64{claimed, claimed}, contactIDs)
}

// An Event changes nothing on the Contact it finds: a key the Contact lacks is not filled.
func TestRecordLeavesAKnownContactAsItIs(t *testing.T) {
	env := testhelper.Setup(t)
	before := newestContact(t, env)
	alice, err := env.Unscoped.Contact.Get(t.Context(), fixtures.ContactAliceID)
	require.NoError(t, err)

	require.NoError(t, newModule(env).Record(t.Context(), env.DB.Scoped(fixtures.AcmeID), []eventrecording.Input{
		{SubjectID: "another-id", Email: new(fixtures.ContactAliceEmail), Phone: new("+14155550199"), Action: "signup"},
	}))

	after, err := env.Unscoped.Contact.Get(t.Context(), fixtures.ContactAliceID)
	require.NoError(t, err)
	assert.Equal(t, personOf(alice), personOf(after))
	created := createdSince(t, env, before)
	assert.Empty(t, created)
}

// History creates nobody: an Event of someone unknown is stored without a Contact.
func TestABackfillClaimsNoContact(t *testing.T) {
	env := testhelper.Setup(t)
	before := newestContact(t, env)

	require.NoError(t, newModule(env).Record(t.Context(), env.DB.Scoped(fixtures.AcmeID), []eventrecording.Input{
		{Email: new("new@example.com"), Action: "old_signup", Backfill: true, OccurredAt: testNow.AddDate(-1, 0, 0)},
	}))

	created := createdSince(t, env, before)
	assert.Empty(t, created)
	stored := lo.Map(env.StoredEvents(t, "old_signup"), func(e *ent.Event, _ int) *int64 { return e.ContactID })
	assert.Equal(t, []*int64{nil}, stored)
}

// An Event that would be of nobody is refused with the reason, and creates nothing.
func TestRecordRefusesAnEventWithNoUsableKey(t *testing.T) {
	resolver := dnstest.Resolver(t, map[string]mockdns.Zone{"nullmx.test.": {MX: []net.MX{{Host: ".", Pref: 0}}}})
	env := testhelper.Setup(t, testhelper.WithMailResolver(resolver))
	before := newestContact(t, env)
	m := newModule(env)

	for name, tc := range map[string]struct {
		in   eventrecording.Input
		want string
	}{
		"no key":                    {eventrecording.Input{SubjectID: " ", Email: new("")}, "subjectId, an email or a phone"},
		"a domain that has no mail": {eventrecording.Input{Email: new("ann@nullmx.test")}, "does not accept mail"},
	} {
		tc.in.Action = "signup"
		err := m.Record(t.Context(), env.DB.Scoped(fixtures.AcmeID), []eventrecording.Input{tc.in})
		reason := rejected(t, err)
		assert.Contains(t, reason, tc.want, name)
	}
	err := m.Record(t.Context(), env.DB.Scoped(fixtures.AcmeID), []eventrecording.Input{{Phone: new("555"), Action: "signup"}})
	require.ErrorIs(t, err, contacts.ErrPhoneCountryRequired)

	created := createdSince(t, env, before)
	assert.Empty(t, created)
}

// The domains of a batch's addresses are read together, each once: a thousand Events do not wait for
// a thousand lookups in turn.
func TestRecordEachReadsTheDomainsOfABatchOnce(t *testing.T) {
	resolver := &countingResolver{Resolver: dnstest.Resolver(t, map[string]mockdns.Zone{"mx.test.": {MX: []net.MX{{Host: "mail.mx.test.", Pref: 10}}}})}
	env := testhelper.Setup(t, testhelper.WithMailResolver(resolver))

	recorded, err := newModule(env).RecordEach(t.Context(), env.DB.Scoped(fixtures.AcmeID), []eventrecording.Input{
		{Email: new("ann@mx.test"), Action: "signup"},
		{Email: new("bob@mx.test"), Action: "signup"},
		{Email: new(fixtures.ContactAliceEmail), Action: "signup"},
	})
	require.NoError(t, err)

	errs := lo.Map(recorded.Items, func(it batch.Item[struct{}], _ int) error { return it.Err })
	assert.Equal(t, []error{nil, nil, nil}, errs)
	assert.Equal(t, []string{"mx.test"}, resolver.asked, "a known person's domain is not read")
}

// countingResolver records the domains whose mail exchangers were asked for.
type countingResolver struct {
	addresscheck.Resolver

	mu    sync.Mutex
	asked []string
}

func (r *countingResolver) LookupMX(ctx context.Context, name string) ([]*net.MX, error) {
	r.mu.Lock()
	r.asked = append(r.asked, name)
	r.mu.Unlock()
	return r.Resolver.LookupMX(ctx, name)
}

// Two requests that bring one new person at once are both accepted, and both Events are of the one
// Contact.
func TestTwoEventsOfOneNewPersonAtOnceShareTheContact(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	acme := env.DB.Scoped(fixtures.AcmeID)
	var winner int64
	release := env.HoldOpen(t, acme, func(ts *ent.Scoped, _ events.Publisher) error {
		// test writes: the first request's Contact in flight is the hold the second meets at
		c, err := ts.Contact().Create().SetSubjectID("new-1").SetSource(contactsource.DataSource).Save(t.Context())
		if err == nil {
			winner = c.ID
		}
		return err
	})

	outcomes := env.QueueBehind(t, release, testhelper.Writer{Name: "second", Run: func() error {
		return newModule(env).Record(t.Context(), acme, []eventrecording.Input{{SubjectID: "new-1", Action: "race_signup", OccurredAt: testNow.Add(-time.Hour)}})
	}})

	require.NoError(t, outcomes["second"])
	stored := lo.Map(env.StoredEvents(t, "race_signup"), func(e *ent.Event, _ int) int64 { return lo.FromPtr(e.ContactID) })
	assert.Equal(t, []int64{winner}, stored)
}
