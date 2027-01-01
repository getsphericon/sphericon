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

// typedDesk names people as they typed themselves: the reference it resolves is the typed operations.
type typedDesk struct {
	integrationstest.ReferenceSupportDesk

	typed []typedOperation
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
	items := make([]*v1.EventSourceResult, 0, len(d.typed))
	for _, operation := range d.typed {
		if operation.traits == nil {
			item := proto.CloneOf(track)
			item.Email, item.Phone = operation.email, operation.phone
			items = append(items, item)
			continue
		}
		item := proto.CloneOf(identify)
		item.UserId = req.GetReference().GetId()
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

// newTypedDelivery is Tidewater, whose desk has the delivery of one reference queued: it resolves to typed.
func newTypedDelivery(t *testing.T, typed ...typedOperation) *tideEnv {
	t.Helper()
	occurredAt := time.Now().UTC().Truncate(time.Second).Add(-time.Minute)
	desk := typedDesk{OccurredAt: occurredAt, typed: typed}
	env := newTideEnv(t, testhelper.WithEmbeddedProvider(desk.Provider()))
	env.EnqueueJob(t, jobs.ProcessBusinessEventDeliveryArgs{WorkspaceID: fixtures.TidewaterID, EventID: fixtures.BusinessEventDeliveryTidewaterReferenceID})
	return env
}

// typedDelivery is the stored delivery of the reference.
func (e *tideEnv) typedDelivery(t *testing.T) *ent.BusinessEventDelivery {
	t.Helper()
	row, err := e.Unscoped.BusinessEventDelivery.Get(t.Context(), fixtures.BusinessEventDeliveryTidewaterReferenceID)
	require.NoError(t, err)
	return row
}

func (e *tideEnv) contactOf(t *testing.T, email string) *ent.Contact {
	t.Helper()
	person, err := e.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.TidewaterID), contact.Email(emailaddress.Address(email))).Only(t.Context())
	require.NoError(t, err)
	return person
}

// acceptedOperation is an operation that was accepted without what leftOut names.
func acceptedOperation(kind businesseventprocessing.OperationKind, leftOut ...businesseventprocessing.LeftOut) businesseventprocessing.Operation {
	return businesseventprocessing.Operation{Kind: kind, Outcome: businesseventprocessing.OperationAccepted, LeftOut: leftOut}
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

// A settled delivery keeps the names of what its claims left out, and no value that was left out is in its row.
func TestABusinessEventDeliveryNamesWhatItsClaimsLeftOut(t *testing.T) {
	traits := invalidTraits()
	traits[fieldname.Email], traits[fieldname.Phone] = "left-out@example.com", "call me left out"
	env := newTypedDelivery(t, typedOperation{traits: traits})

	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})

	delivery := env.typedDelivery(t)
	assert.Equal(t, businesseventprocessing.Applied, delivery.ProcessingState)
	assert.Equal(t, []businesseventprocessing.Operation{acceptedOperation(businesseventprocessing.Identify,
		"phone", "avatar", "birthday", "city", "country", "firstName", "lastName", "locale", "timeZone")}, delivery.Operations)
	assert.Nil(t, delivery.NormalizedDelivery)
	assert.Empty(t, delivery.NotificationFactsEncrypted)
	assert.Empty(t, delivery.PersonDigests)
	stored := delivery.String()
	for _, value := range []string{"call me", "left out", "Left Out", "Left/Out", "left-out.png", "13 May"} {
		assert.NotContains(t, stored, value)
	}
	person := env.contactOf(t, "left-out@example.com")
	assert.Nil(t, person.Phone)
	assert.Nil(t, person.Birthday)
	assert.Nil(t, person.Country)
}

func TestSiteBusinessEventDeliveriesNameWhatWasLeftOut(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
	params := siteapi.SiteConnectionsListBusinessEventDeliveriesParams{WorkspaceID: eid(fixtures.TidewaterID), ConnectionID: eid(fixtures.ConnectionTidewaterFinishedDeskID)}

	page, err := owner.SiteConnectionsListBusinessEventDeliveries(t.Context(), params)

	require.NoError(t, err)
	outcomes := lo.Map(page.Items, func(item siteapi.BusinessEventDelivery, _ int) siteapi.BusinessEventDeliveryOutcome {
		return item.Outcome
	})
	require.Equal(t, []siteapi.BusinessEventDeliveryOutcome{siteapi.BusinessEventDeliveryOutcomeApplied}, outcomes)
	assert.Equal(t, []siteapi.BusinessOperation{{
		Kind: siteapi.BusinessOperationKindIdentify, Outcome: siteapi.BusinessOperationOutcomeAccepted,
		LeftOut: []siteapi.BusinessOperationLeftOut{siteapi.BusinessOperationLeftOutPhone, siteapi.BusinessOperationLeftOutTimeZone},
	}}, page.Items[0].Operations)
}

func TestExternalBusinessEventDeliveryNamesWhatWasLeftOut(t *testing.T) {
	env := testhelper.Setup(t)
	client := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.TidewaterID, apitokens.ScopeContactsImport, apitokens.ScopeEventsWrite, apitokens.ScopeIntegrationsWrite))
	params := externalapi.BusinessEventDeliveriesGetParams{BusinessEventDeliveryID: externalapi.EntityID(testhelper.ID(fixtures.BusinessEventDeliveryTidewaterLeftOutID))}

	delivery, err := client.BusinessEventDeliveriesGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []externalapi.BusinessOperation{{
		Kind: externalapi.BusinessOperationKindIdentify, Outcome: externalapi.BusinessOperationOutcomeAccepted,
		LeftOut: []externalapi.BusinessOperationLeftOut{externalapi.BusinessOperationLeftOutPhone, externalapi.BusinessOperationLeftOutTimeZone},
	}}, delivery.Operations)
}

// An unreadable phone does not cost the person the rest (ADR 0356).
func TestAnIdentifyKeepsThePersonWhosePhoneCannotBeRead(t *testing.T) {
	env := newTypedDelivery(t, typedOperation{traits: map[string]any{
		fieldname.Email: "typed-phone@example.com", fieldname.FirstName: "Ada", fieldname.LastName: "Byron", fieldname.Phone: "call me",
	}})

	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})

	delivery := env.typedDelivery(t)
	assert.Equal(t, []businesseventprocessing.Operation{acceptedOperation(businesseventprocessing.Identify, "phone")}, delivery.Operations)
	person := env.contactOf(t, "typed-phone@example.com")
	assert.Equal(t, new("Ada"), person.FirstName)
	assert.Equal(t, new("Byron"), person.LastName)
	assert.Nil(t, person.Phone)
}

// A number is not guessed into a phone: without a "+" and a country code it names nobody for certain. An
// event's own phone is used over such a trait, and a null one names nothing.
func TestAnIdentifyTakesOnlyAPhoneThatIsText(t *testing.T) {
	const email = "typed-phone@example.com"
	for name, tt := range map[string]struct {
		operation typedOperation
		leftOut   []businesseventprocessing.LeftOut
		phone     *string
	}{
		"a number":                        {typedOperation{traits: map[string]any{fieldname.Email: email, fieldname.Phone: 14155550100}}, []businesseventprocessing.LeftOut{"phone"}, nil},
		"null":                            {typedOperation{traits: map[string]any{fieldname.Email: email, fieldname.Phone: nil}}, nil, nil},
		"a number beside the event's own": {typedOperation{traits: map[string]any{fieldname.Email: email, fieldname.Phone: 14155550100}, phone: "+14155550166"}, nil, new("+14155550166")},
	} {
		t.Run(name, func(t *testing.T) {
			env := newTypedDelivery(t, tt.operation)

			env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})

			delivery := env.typedDelivery(t)
			assert.Equal(t, []businesseventprocessing.Operation{acceptedOperation(businesseventprocessing.Identify, tt.leftOut...)}, delivery.Operations)
			person := env.contactOf(t, email)
			assert.Equal(t, tt.phone, person.Phone)
		})
	}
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
	env := newTypedDelivery(t, typedOperation{email: "tracked-phone@example.com", phone: "call me"})

	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})

	delivery := env.typedDelivery(t)
	assert.Equal(t, []businesseventprocessing.Operation{acceptedOperation(businesseventprocessing.Track, "phone")}, delivery.Operations)
	person := env.contactOf(t, "tracked-phone@example.com")
	assert.Nil(t, person.Phone)
}

func TestABusinessEventThatLeftNothingOutNamesNothing(t *testing.T) {
	env := newTypedDelivery(t, typedOperation{traits: map[string]any{
		fieldname.Email: "clean@example.com", fieldname.Phone: "+14155550134", fieldname.Country: "DE", fieldname.City: nil, fieldname.FirstName: "",
	}})

	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})

	delivery := env.typedDelivery(t)
	assert.Equal(t, []businesseventprocessing.Operation{acceptedOperation(businesseventprocessing.Identify)}, delivery.Operations)
	person := env.contactOf(t, "clean@example.com")
	assert.Equal(t, new("+14155550134"), person.Phone)
	assert.Equal(t, new("DE"), person.Country)
}

// The names are stored with the operation's progress: a later operation that fails and is retried
// keeps them, once. The Contact has a first name already, and the trait is named all the same.
func TestTheNamesLeftOutSurviveARetryOfTheDelivery(t *testing.T) {
	env := newTypedDelivery(t, typedOperation{traits: map[string]any{
		fieldname.Email: fixtures.ContactTidewaterReaderEmail, fieldname.FirstName: strings.Repeat("x", 300), fieldname.Birthday: "13 May",
	}}, typedOperation{email: fixtures.ContactTidewaterReaderEmail})
	owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
	params := siteapi.SiteConnectionsRetryBusinessEventDeliveryParams{WorkspaceID: eid(fixtures.TidewaterID), BusinessEventDeliveryID: eid(fixtures.BusinessEventDeliveryTidewaterReferenceID)}
	// The failed attempts come before the retry: what they stored is what the retry has to keep.
	exhaustDeliveryProcessing(t, env.TestEnv)
	failed := env.typedDelivery(t)

	err := owner.SiteConnectionsRetryBusinessEventDelivery(t.Context(), params)
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})

	require.NoError(t, err)
	identified := acceptedOperation(businesseventprocessing.Identify, "birthday", "firstName")
	assert.Equal(t, []businesseventprocessing.Operation{identified, {Kind: businesseventprocessing.Track, Outcome: businesseventprocessing.OperationFailed}}, failed.Operations)
	retried := env.typedDelivery(t)
	assert.Equal(t, []businesseventprocessing.Operation{identified, acceptedOperation(businesseventprocessing.Track)}, retried.Operations)
}

// ADR 0428: what a service says of a person is a claim, so the Contact it creates has no Verified
// address, and the word is neither a Custom field nor a trait left out.
func TestAnIdentifyOfAServiceVerifiesNoAddress(t *testing.T) {
	env := newTypedDelivery(t, typedOperation{traits: map[string]any{fieldname.Email: "service-verified@example.com", fieldname.EmailVerified: true}})

	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})

	delivery := env.typedDelivery(t)
	assert.Equal(t, []businesseventprocessing.Operation{acceptedOperation(businesseventprocessing.Identify)}, delivery.Operations)
	person := env.contactOf(t, "service-verified@example.com")
	assert.Nil(t, person.EmailVerifiedAt)
	assert.Empty(t, person.CustomFields)
}
