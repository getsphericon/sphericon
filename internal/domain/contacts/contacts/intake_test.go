package contacts_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/foxcpp/go-mockdns"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/contacts/tags"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/batch"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestUpsertBatchRunsEachItemIndependentlyAndInOrder(t *testing.T) {
	env := testhelper.Setup(t)
	intake := testhelper.Module[*contacts.Intake](env)

	out, err := intake.UpsertBatch(t.Context(), scoped.New(env.DB, fixtures.AcmeID), createdvia.Manual, []contacts.IntakeInput{
		{Email: new("batch.new@example.com"), CustomFields: map[string]any{"source": "import"}},
		{Email: new(fixtures.ContactAliceEmail), FirstName: patch.Set("Alicia")},
		{FirstName: patch.Set("No identity")},
	})
	require.NoError(t, err)
	written := itemEmails(out)
	require.Equal(t, []string{"batch.new@example.com", fixtures.ContactAliceEmail, ""}, written)

	require.NoError(t, out.Items[0].Err)
	assert.True(t, out.Items[0].Value.Created)
	assert.Equal(t, "import", out.Items[0].Value.Contact.CustomFields["source"])
	env.QueuedOne(t, systemevent.ContactCreated, map[string]any{"contactId": out.Items[0].Value.Contact.ID})

	require.NoError(t, out.Items[1].Err)
	assert.False(t, out.Items[1].Value.Created)
	assert.EqualValues(t, fixtures.ContactAliceID, out.Items[1].Value.Contact.ID)
	assert.Equal(t, "Alicia", lo.FromPtr(out.Items[1].Value.Contact.FirstName), "an asserted attribute overwrites")

	require.ErrorIs(t, out.Items[2].Err, contacts.ErrIdentityRequired, "a failing item does not stop the batch")
}

// itemEmails is the address of each item's Contact, in the batch's order: "" for an item refused.
func itemEmails(out batch.Result[contacts.Result]) []string {
	return lo.Map(out.Items, func(it batch.Item[contacts.Result], _ int) string {
		if it.Err != nil {
			return ""
		}
		return lo.FromPtr(it.Value.Contact.Email).String()
	})
}

// mailZones are the domains of the address check tests: one with a mail exchanger, one with a
// null MX, a disposable provider's and one whose server fails; any other name is NXDOMAIN.
func mailZones(t *testing.T) *countingResolver {
	t.Helper()
	return &countingResolver{Resolver: dnstest.Resolver(t, map[string]mockdns.Zone{
		"mx.test.":        {MX: []net.MX{{Host: "mail.mx.test.", Pref: 10}}},
		"nullmx.test.":    {MX: []net.MX{{Host: ".", Pref: 0}}},
		"mailinator.com.": {MX: []net.MX{{Host: "mail.mailinator.com.", Pref: 10}}},
		"broken.test.":    {Err: errors.New("server failure")},
		// Misspellings of big mailbox domains that have mail of their own.
		"gmial.com.":   {MX: []net.MX{{Host: "mail.gmial.com.", Pref: 10}}},
		"hotmail.con.": {MX: []net.MX{{Host: "mail.hotmail.con.", Pref: 10}}},
	})}
}

func TestUpsertBatchRefusesANewAddressAtADomainWithoutMail(t *testing.T) {
	env := testhelper.Setup(t)
	intake := contacts.NewIntake(contacts.New(env.Bus, tags.New(), testhelper.Module[*confirmations.Module](env), testhelper.Module[*unsubscribes.Module](env), mailZones(t), time.Now), testhelper.Module[*engagementtracking.Module](env))

	out, err := intake.UpsertBatch(t.Context(), scoped.New(env.DB, fixtures.AcmeID), createdvia.API, []contacts.IntakeInput{
		{Email: new("ann@nullmx.test")},
		{Email: new("bob@missing.test")},
		{Email: new("cat@mx.test")},
	})
	require.NoError(t, err)
	written := itemEmails(out)
	require.Equal(t, []string{"", "", "cat@mx.test"}, written)

	require.ErrorIs(t, out.Items[0].Err, contacts.ErrEmailDomainNoMail, "a null MX")
	require.ErrorIs(t, out.Items[1].Err, contacts.ErrEmailDomainNoMail, "NXDOMAIN")
	require.NoError(t, out.Items[2].Err)
	assert.True(t, out.Items[2].Value.Created)
	for _, address := range []string{"ann@nullmx.test", "bob@missing.test"} {
		held, err := env.Unscoped.Contact.Query().Where(contact.EmailEQ(emailaddress.Address(address))).Exist(t.Context())
		require.NoError(t, err)
		assert.False(t, held, "%s was not stored", address)
	}
}

func TestUpsertBatchUpdatesAnAddressTheWorkspaceHoldsWhateverItsDomain(t *testing.T) {
	env := testhelper.Setup(t)
	intake := contacts.NewIntake(contacts.New(env.Bus, tags.New(), testhelper.Module[*confirmations.Module](env), testhelper.Module[*unsubscribes.Module](env), mailZones(t), time.Now), testhelper.Module[*engagementtracking.Module](env))

	// example.com is outside the zones, so it is NXDOMAIN here; Alice holds the address already.
	out, err := intake.UpsertBatch(t.Context(), scoped.New(env.DB, fixtures.AcmeID), createdvia.API, []contacts.IntakeInput{
		{Email: new(fixtures.ContactAliceEmail), FirstName: patch.Set("Alicia")},
	})
	require.NoError(t, err)

	require.NoError(t, out.Items[0].Err)
	assert.EqualValues(t, fixtures.ContactAliceID, out.Items[0].Value.Contact.ID)
	assert.Equal(t, "Alicia", lo.FromPtr(out.Items[0].Value.Contact.FirstName))
}

func TestUpsertBatchAcceptsAnAddressWhoseDomainDNSDoesNotAnswer(t *testing.T) {
	env := testhelper.Setup(t)
	intake := contacts.NewIntake(contacts.New(env.Bus, tags.New(), testhelper.Module[*confirmations.Module](env), testhelper.Module[*unsubscribes.Module](env), mailZones(t), time.Now), testhelper.Module[*engagementtracking.Module](env))

	out, err := intake.UpsertBatch(t.Context(), scoped.New(env.DB, fixtures.AcmeID), createdvia.API, []contacts.IntakeInput{
		{Email: new("dan@broken.test")},
	})
	require.NoError(t, err)

	require.NoError(t, out.Items[0].Err)
	assert.True(t, out.Items[0].Value.Created)
}

func TestUpsertBatchFlagsDisposableAndRoleAddresses(t *testing.T) {
	env := testhelper.Setup(t)
	intake := contacts.NewIntake(contacts.New(env.Bus, tags.New(), testhelper.Module[*confirmations.Module](env), testhelper.Module[*unsubscribes.Module](env), mailZones(t), time.Now), testhelper.Module[*engagementtracking.Module](env))

	out, err := intake.UpsertBatch(t.Context(), scoped.New(env.DB, fixtures.AcmeID), createdvia.API, []contacts.IntakeInput{
		{Email: new("eve@mailinator.com")},
		{Email: new("info@mx.test")},
		{Email: new("fay@mx.test")},
	})
	require.NoError(t, err)

	require.NoError(t, out.Items[0].Err)
	assert.Equal(t, []contacts.Warning{contacts.WarningDisposableEmail, contacts.WarningEmailNotVerified}, out.Items[0].Value.Warnings)
	require.NoError(t, out.Items[1].Err)
	assert.Equal(t, []contacts.Warning{contacts.WarningRoleEmail, contacts.WarningEmailNotVerified}, out.Items[1].Value.Warnings)
	require.NoError(t, out.Items[2].Err)
	assert.Equal(t, []contacts.Warning{contacts.WarningEmailNotVerified}, out.Items[2].Value.Warnings)
}

// A likely typo of a big mailbox domain is warned with the suggested address (ADR 0238), and the
// address is stored uncorrected, in the lower case every address is kept in. A typo at a domain without mail is refused as any address there is.
func TestUpsertBatchWarnsOfALikelyTypoAndStoresTheAddressAsSent(t *testing.T) {
	env := testhelper.Setup(t)
	intake := contacts.NewIntake(contacts.New(env.Bus, tags.New(), testhelper.Module[*confirmations.Module](env), testhelper.Module[*unsubscribes.Module](env), mailZones(t), time.Now), testhelper.Module[*engagementtracking.Module](env))

	out, err := intake.UpsertBatch(t.Context(), scoped.New(env.DB, fixtures.AcmeID), createdvia.API, []contacts.IntakeInput{
		{Email: new("Jane.Doe@gmial.com")},
		{Email: new("bob@hotmail.con")},
		{Email: new("fay@mx.test")},
		{Email: new("kim@yaho.com")},
	})
	require.NoError(t, err)
	require.NoError(t, out.Items[0].Err)
	require.NoError(t, out.Items[1].Err)
	require.NoError(t, out.Items[2].Err)
	written := itemEmails(out)

	// gmial.com is on the disposable list as well: the typo warning stands beside that one.
	assert.Equal(t, []contacts.Warning{contacts.WarningDisposableEmail, contacts.WarningEmailTypo, contacts.WarningEmailNotVerified}, out.Items[0].Value.Warnings)
	assert.Equal(t, "jane.doe@gmail.com", out.Items[0].Value.SuggestedEmail)
	assert.Equal(t, []string{"jane.doe@gmial.com", "bob@hotmail.con", "fay@mx.test", ""}, written)
	assert.Equal(t, []contacts.Warning{contacts.WarningEmailTypo, contacts.WarningEmailNotVerified}, out.Items[1].Value.Warnings)
	assert.Equal(t, "bob@hotmail.com", out.Items[1].Value.SuggestedEmail)
	assert.Equal(t, []contacts.Warning{contacts.WarningEmailNotVerified}, out.Items[2].Value.Warnings)
	assert.Empty(t, out.Items[2].Value.SuggestedEmail)
	require.ErrorIs(t, out.Items[3].Err, contacts.ErrEmailDomainNoMail, "a typo without mail")
}

func TestUpsertBatchLooksUpEachDomainOnce(t *testing.T) {
	env := testhelper.Setup(t)
	zones := mailZones(t)
	intake := contacts.NewIntake(contacts.New(env.Bus, tags.New(), testhelper.Module[*confirmations.Module](env), testhelper.Module[*unsubscribes.Module](env), zones, time.Now), testhelper.Module[*engagementtracking.Module](env))

	out, err := intake.UpsertBatch(t.Context(), scoped.New(env.DB, fixtures.AcmeID), createdvia.API, []contacts.IntakeInput{
		{Email: new("gus@mx.test")},
		{Email: new("Hal@MX.test")},
		{Email: new("ivy@mx.test")},
	})
	require.NoError(t, err)

	for _, item := range out.Items {
		require.NoError(t, item.Err)
	}
	assert.Equal(t, map[string]int{"mx.test": 1}, zones.mxLookups())
}

// countingResolver counts the MX lookups of each name it passes on.
type countingResolver struct {
	*net.Resolver

	mu    sync.Mutex
	names map[string]int
}

func (r *countingResolver) LookupMX(ctx context.Context, name string) ([]*net.MX, error) {
	r.mu.Lock()
	if r.names == nil {
		r.names = map[string]int{}
	}
	r.names[name]++
	r.mu.Unlock()
	return r.Resolver.LookupMX(ctx, name)
}

func (r *countingResolver) mxLookups() map[string]int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return maps.Clone(r.names)
}

// A batch holds at most the contract's ContactBatch, and one over it is refused whole, before any
// row: none of it is stored.
func TestUpsertBatchRefusesABatchOverTheContractsBound(t *testing.T) {
	env := testhelper.Setup(t)
	intake := testhelper.Module[*contacts.Intake](env)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	tooMany := make([]contacts.IntakeInput, 1001)
	for i := range tooMany {
		tooMany[i] = contacts.IntakeInput{Email: new(fmt.Sprintf("overfull-%d@example.com", i))}
	}

	_, err := intake.UpsertBatch(t.Context(), acme, createdvia.API, tooMany)

	require.ErrorIs(t, err, validation.ErrTooMany)
	stored, err := acme.Contact().Query().Where(contact.EmailHasPrefix("overfull-")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, stored, "none of the batch is stored")
}
