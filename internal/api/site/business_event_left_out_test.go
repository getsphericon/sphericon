package site_test

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/businesseventdelivery"
	"github.com/getsphericon/sphericon/ent/contact"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	externalresources "github.com/getsphericon/sphericon/internal/api/external/resources"
	siteresources "github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// typedDesk names people as they typed themselves: each reference it resolves is one of typed.
type typedDesk struct {
	integrationstest.ReferenceSupportDesk

	typed map[string][]typedOperation
}

// typedOperation is one operation a reference resolves to: an Identify of traits, with a phone of its
// own when phone is set, or a Track of the person of email and phone.
type typedOperation struct {
	traits       map[string]any
	email, phone string
}

func (d typedDesk) Provider() providerexec.Provider {
	provider := d.ReferenceSupportDesk.Provider()
	provider.Notifications = d
	return provider
}

func (d typedDesk) ResolveNotification(ctx context.Context, req *v1.ResolveNotificationRequest) (*v1.ResolveNotificationResponse, error) {
	reply, err := d.ReferenceSupportDesk.ResolveNotification(ctx, req)
	if err != nil {
		return nil, err
	}
	// The desk's own reply is an Identify and then a Track.
	identify, track := reply.GetOperations().GetItems()[0], reply.GetOperations().GetItems()[1]
	id := req.GetReference().GetId()
	items := make([]*v1.EventSourceResult, 0, len(d.typed[id]))
	for _, operation := range d.typed[id] {
		if operation.traits == nil {
			item := proto.CloneOf(track)
			item.Email, item.Phone = operation.email, operation.phone
			items = append(items, item)
			continue
		}
		item := proto.CloneOf(identify)
		item.UserId = id
		item.Phone = operation.phone
		traits, err := json.Marshal(operation.traits)
		if err != nil {
			return nil, err
		}
		item.GetIdentify().TraitsJson = traits
		items = append(items, item)
	}
	reply.GetOperations().Items = items
	return reply, nil
}

type typedDeliveries struct {
	env        *testhelper.TestEnv
	owner      *siteapi.Client
	connection siteapi.EntityID
	deliver    func(id string)
}

func newTypedDeliveries(t *testing.T, typed map[string][]typedOperation) typedDeliveries {
	t.Helper()
	desk := typedDesk{integrationstest.ReferenceSupportDesk{OccurredAt: time.Now().UTC().Truncate(time.Second).Add(-time.Minute)}, typed}
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(desk.Provider()))
	owner, connection, deliver := notifiedDesk(t, env)
	return typedDeliveries{env: env, owner: owner, connection: connection, deliver: deliver}
}

// newest is the Connection's latest delivery as /ui lists it.
func (d typedDeliveries) newest(t *testing.T) siteapi.BusinessEventDelivery {
	t.Helper()
	page, err := d.owner.SiteConnectionsListBusinessEventDeliveries(t.Context(),
		siteapi.SiteConnectionsListBusinessEventDeliveriesParams{WorkspaceID: acme(), ConnectionID: d.connection})
	require.NoError(t, err)
	require.NotEmpty(t, page.Items)
	return page.Items[0]
}

func (d typedDeliveries) process(t *testing.T, id string) siteapi.BusinessEventDelivery {
	t.Helper()
	d.deliver(id)
	d.env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
	return d.newest(t)
}

func (d typedDeliveries) contact(t *testing.T, email string) *ent.Contact {
	t.Helper()
	person, err := d.env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.AcmeID), contact.Email(emailaddress.Address(email))).Only(t.Context())
	require.NoError(t, err)
	return person
}

// invalidTraits is every core attribute with a value that is none of it.
func invalidTraits() map[string]any {
	return map[string]any{
		fieldname.Avatar: "http://plain.example.com/left-out.png", fieldname.Birthday: "13 May left out",
		fieldname.City: strings.Repeat("left out city ", 40), fieldname.Country: "Left Out Land",
		fieldname.FirstName: strings.Repeat("left out first ", 40), fieldname.LastName: strings.Repeat("left out last ", 40),
		fieldname.Locale: "left out locale", fieldname.TimeZone: "Left/Out",
	}
}

func TestABusinessEventDeliveryNamesWhatItsClaimsLeftOut(t *testing.T) {
	traits := invalidTraits()
	traits[fieldname.Email], traits[fieldname.Phone] = "left-out@example.com", "call me left out"
	d := newTypedDeliveries(t, map[string][]typedOperation{"left-out": {{traits: traits}}})

	delivery := d.process(t, "left-out")

	named := []siteapi.BusinessOperationLeftOut{
		siteapi.BusinessOperationLeftOutPhone, siteapi.BusinessOperationLeftOutAvatar, siteapi.BusinessOperationLeftOutBirthday,
		siteapi.BusinessOperationLeftOutCity, siteapi.BusinessOperationLeftOutCountry, siteapi.BusinessOperationLeftOutFirstName,
		siteapi.BusinessOperationLeftOutLastName, siteapi.BusinessOperationLeftOutLocale, siteapi.BusinessOperationLeftOutTimeZone,
	}
	assert.Equal(t, siteapi.BusinessEventDeliveryOutcomeApplied, delivery.Outcome)
	assert.Equal(t, []siteapi.BusinessOperation{
		{Kind: siteapi.BusinessOperationKindIdentify, Outcome: siteapi.BusinessOperationOutcomeAccepted, LeftOut: named},
	}, delivery.Operations)
	person := d.contact(t, "left-out@example.com")
	assert.Nil(t, person.Phone)
	assert.Nil(t, person.Birthday)
	assert.Nil(t, person.Country)

	external := d.env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite)
	got, err := external.BusinessEventDeliveriesGet(t.Context(), externalapi.BusinessEventDeliveriesGetParams{
		BusinessEventDeliveryID: externalapi.EntityID(delivery.ID),
	})
	require.NoError(t, err)
	wantExternal := lo.Map(named, func(name siteapi.BusinessOperationLeftOut, _ int) externalapi.BusinessOperationLeftOut {
		return externalapi.BusinessOperationLeftOut(name)
	})
	assert.Equal(t, []externalapi.BusinessOperation{
		{Kind: externalapi.BusinessOperationKindIdentify, Outcome: externalapi.BusinessOperationOutcomeAccepted, LeftOut: wantExternal},
	}, got.Operations)

	// The settled delivery keeps names only: no value that was left out is in its row.
	row, err := d.env.Unscoped.BusinessEventDelivery.Query().
		Where(businesseventdelivery.ID(testhelper.Key(delivery.ID))).Only(t.Context())
	require.NoError(t, err)
	assert.Nil(t, row.NormalizedDelivery)
	assert.Empty(t, row.NotificationFactsEncrypted)
	assert.Empty(t, row.PersonDigests)
	assert.Equal(t, []businesseventprocessing.Operation{{
		Kind: businesseventprocessing.Identify, Outcome: businesseventprocessing.OperationAccepted,
		LeftOut: lo.Map(named, func(name siteapi.BusinessOperationLeftOut, _ int) businesseventprocessing.LeftOut {
			return businesseventprocessing.LeftOut(name)
		}),
	}}, row.Operations)
	stored := row.String()
	for _, value := range []string{"call me", "left out", "Left Out", "Left/Out", "left-out.png", "13 May"} {
		assert.NotContains(t, stored, value)
	}
}

// An unreadable phone does not cost the person the rest (ADR 0356).
func TestAnIdentifyKeepsThePersonWhosePhoneCannotBeRead(t *testing.T) {
	d := newTypedDeliveries(t, map[string][]typedOperation{"typed": {
		{traits: map[string]any{
			fieldname.Email: "typed-phone@example.com", fieldname.FirstName: "Ada", fieldname.LastName: "Byron", fieldname.Phone: "call me",
		}},
	}})

	delivery := d.process(t, "typed")

	assert.Equal(t, []siteapi.BusinessOperation{{
		Kind: siteapi.BusinessOperationKindIdentify, Outcome: siteapi.BusinessOperationOutcomeAccepted,
		LeftOut: []siteapi.BusinessOperationLeftOut{siteapi.BusinessOperationLeftOutPhone},
	}}, delivery.Operations)
	person := d.contact(t, "typed-phone@example.com")
	assert.Equal(t, new("Ada"), person.FirstName)
	assert.Equal(t, new("Byron"), person.LastName)
	assert.Nil(t, person.Phone)
}

// A number is not guessed into a phone: without a "+" and a country code it names nobody for certain.
func TestAnIdentifyNamesAPhoneThatIsNotText(t *testing.T) {
	d := newTypedDeliveries(t, map[string][]typedOperation{"numbered": {
		{traits: map[string]any{fieldname.Email: "numbered-phone@example.com", fieldname.Phone: 14155550100}},
	}})

	delivery := d.process(t, "numbered")

	assert.Equal(t, []siteapi.BusinessOperation{{
		Kind: siteapi.BusinessOperationKindIdentify, Outcome: siteapi.BusinessOperationOutcomeAccepted,
		LeftOut: []siteapi.BusinessOperationLeftOut{siteapi.BusinessOperationLeftOutPhone},
	}}, delivery.Operations)
	person := d.contact(t, "numbered-phone@example.com")
	assert.Nil(t, person.Phone)
}

func TestANullPhoneTraitNamesNothing(t *testing.T) {
	d := newTypedDeliveries(t, map[string][]typedOperation{"null": {
		{traits: map[string]any{fieldname.Email: "null-phone@example.com", fieldname.Phone: nil}},
	}})

	delivery := d.process(t, "null")

	assert.Equal(t, []siteapi.BusinessOperation{
		{Kind: siteapi.BusinessOperationKindIdentify, Outcome: siteapi.BusinessOperationOutcomeAccepted},
	}, delivery.Operations)
	person := d.contact(t, "null-phone@example.com")
	assert.Nil(t, person.Phone)
}

func TestAnEventsOwnPhoneIsUsedOverAPhoneTraitThatIsNotText(t *testing.T) {
	d := newTypedDeliveries(t, map[string][]typedOperation{"own": {
		{traits: map[string]any{fieldname.Email: "own-phone@example.com", fieldname.Phone: 14155550100}, phone: "+14155550166"},
	}})

	delivery := d.process(t, "own")

	assert.Equal(t, []siteapi.BusinessOperation{
		{Kind: siteapi.BusinessOperationKindIdentify, Outcome: siteapi.BusinessOperationOutcomeAccepted},
	}, delivery.Operations)
	person := d.contact(t, "own-phone@example.com")
	assert.Equal(t, new("+14155550166"), person.Phone)
}

// A dropped trait's name is cast to a LeftOut, which each contract's converter maps and panics on a
// value it does not know: so every core attribute has to be one.
func TestEveryCoreAttributeCanBeNamedAsLeftOut(t *testing.T) {
	siteConverter, externalConverter := &siteresources.ConverterImpl{}, &externalresources.ConverterImpl{}
	for _, attribute := range reflect.VisibleFields(reflect.TypeFor[contacts.Core]()) {
		name := strings.ToLower(attribute.Name[:1]) + attribute.Name[1:]

		// false is a value of no core attribute, so the trait of this name is dropped.
		_, _, dropped := contacts.FromTraits(map[string]any{name: false})

		assert.Equal(t, []contacts.DroppedTrait{{Name: name, Value: false}}, dropped)
		onSite := siteConverter.BusinessOperationLeftOutToResource(businesseventprocessing.LeftOut(name))
		onExternal := externalConverter.BusinessOperationLeftOutToResource(businesseventprocessing.LeftOut(name))
		assert.Equal(t, siteapi.BusinessOperationLeftOut(name), onSite)
		assert.Equal(t, externalapi.BusinessOperationLeftOut(name), onExternal)
	}
}

func TestATrackNamesThePhoneItsContactWasCreatedWithout(t *testing.T) {
	d := newTypedDeliveries(t, map[string][]typedOperation{"tracked": {{email: "tracked-phone@example.com", phone: "call me"}}})

	delivery := d.process(t, "tracked")

	assert.Equal(t, []siteapi.BusinessOperation{{
		Kind: siteapi.BusinessOperationKindTrack, Outcome: siteapi.BusinessOperationOutcomeAccepted,
		LeftOut: []siteapi.BusinessOperationLeftOut{siteapi.BusinessOperationLeftOutPhone},
	}}, delivery.Operations)
	person := d.contact(t, "tracked-phone@example.com")
	assert.Nil(t, person.Phone)
}

func TestABusinessEventThatLeftNothingOutNamesNothing(t *testing.T) {
	d := newTypedDeliveries(t, map[string][]typedOperation{"clean": {
		{traits: map[string]any{
			fieldname.Email: "clean@example.com", fieldname.Phone: "+14155550134", fieldname.Country: "DE", fieldname.City: nil, fieldname.FirstName: "",
		}},
	}})

	delivery := d.process(t, "clean")

	assert.Equal(t, []siteapi.BusinessOperation{
		{Kind: siteapi.BusinessOperationKindIdentify, Outcome: siteapi.BusinessOperationOutcomeAccepted},
	}, delivery.Operations)
}

// The names are stored with the operation's progress: a later operation that fails and is retried
// keeps them, once. The Contact has a first name already, and the trait is named all the same.
func TestTheNamesLeftOutSurviveARetryOfTheDelivery(t *testing.T) {
	d := newTypedDeliveries(t, map[string][]typedOperation{"retried": {
		{traits: map[string]any{
			fieldname.Email: "alice@example.com", fieldname.FirstName: strings.Repeat("x", 300), fieldname.Birthday: "13 May",
		}},
		{email: "alice@example.com"},
	}})
	named := []siteapi.BusinessOperationLeftOut{siteapi.BusinessOperationLeftOutBirthday, siteapi.BusinessOperationLeftOutFirstName}

	d.deliver("retried")
	exhaustDeliveryProcessing(t, d.env)

	failed := d.newest(t)
	require.Equal(t, []siteapi.BusinessOperation{
		{Kind: siteapi.BusinessOperationKindIdentify, Outcome: siteapi.BusinessOperationOutcomeAccepted, LeftOut: named},
		{Kind: siteapi.BusinessOperationKindTrack, Outcome: siteapi.BusinessOperationOutcomeFailed},
	}, failed.Operations)

	// test writes: retry the failed delivery through the Member's control.
	require.NoError(t, d.owner.SiteConnectionsRetryBusinessEventDelivery(t.Context(),
		siteapi.SiteConnectionsRetryBusinessEventDeliveryParams{WorkspaceID: acme(), BusinessEventDeliveryID: failed.ID}))
	d.env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})

	retried := d.newest(t)
	assert.Equal(t, []siteapi.BusinessOperation{
		{Kind: siteapi.BusinessOperationKindIdentify, Outcome: siteapi.BusinessOperationOutcomeAccepted, LeftOut: named},
		{Kind: siteapi.BusinessOperationKindTrack, Outcome: siteapi.BusinessOperationOutcomeAccepted},
	}, retried.Operations)
}

// ADR 0428: what a service says of a person is a claim, so the Contact it creates has no Verified
// address, and the word is neither a Custom field nor a trait left out.
func TestAnIdentifyOfAServiceVerifiesNoAddress(t *testing.T) {
	d := newTypedDeliveries(t, map[string][]typedOperation{"verified": {
		{traits: map[string]any{fieldname.Email: "service-verified@example.com", fieldname.EmailVerified: true}},
	}})

	delivery := d.process(t, "verified")

	assert.Equal(t, []siteapi.BusinessOperation{
		{Kind: siteapi.BusinessOperationKindIdentify, Outcome: siteapi.BusinessOperationOutcomeAccepted},
	}, delivery.Operations)
	person := d.contact(t, "service-verified@example.com")
	assert.Nil(t, person.EmailVerifiedAt)
	assert.NotContains(t, person.CustomFields, fieldname.EmailVerified)
}
