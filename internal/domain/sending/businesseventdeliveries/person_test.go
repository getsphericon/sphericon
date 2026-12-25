package businesseventdeliveries_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventdeliveries"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/deliveryperson"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
)

// buyer is the person the Erasure of these tests takes; no Contact named beside them stays.
var buyer = businesseventdeliveries.Erased{Person: deliveryperson.Person{Email: "buyer@example.com"}}

// Forgetting the customer clears the email and any field the build does not know, and keeps the
// order's id, amounts and lines.
func TestForgettingTheCustomerKeepsTheOrderWithoutThem(t *testing.T) {
	line := &v1.OrderLine{ProductId: "p-1", Name: "Stapler", Sku: "STP-1", Quantity: "2", UnitPrice: "4.50"}
	order := &v1.Order{
		ExternalId: "order-1", OccurredAt: "2026-12-01T10:00:00Z", Currency: "USD", Total: "9.00",
		Lines: []*v1.OrderLine{line}, Email: "buyer@example.com",
	}
	other := &v1.Order{ExternalId: "other", Email: "another@example.com"}
	delivery := &v1.BusinessEvents{Operations: []*v1.EventSourceResult{
		{Operation: &v1.EventSourceResult_Order{Order: order}},
		{Operation: &v1.EventSourceResult_Order{Order: other}},
	}}
	body, err := proto.Marshal(delivery)
	require.NoError(t, err)
	// A field a later contract may add, say the customer's name.
	body = protowire.AppendString(protowire.AppendTag(body, 99, protowire.BytesType), "Buyer Name")

	left, ok := businesseventdeliveries.ForgetPerson(&ent.BusinessEventDelivery{WorkspaceID: 1, NormalizedDelivery: body}, buyer)

	require.True(t, ok)
	var batch v1.BusinessEvents
	require.NoError(t, proto.Unmarshal(left.Body, &batch))
	ids := make([]string, 0, len(batch.GetOperations()))
	for _, operation := range batch.GetOperations() {
		ids = append(ids, operation.GetOrder().GetExternalId())
	}
	require.Equal(t, []string{"order-1", "other"}, ids)
	kept := batch.GetOperations()[0].GetOrder()
	require.NotNil(t, kept)
	assert.True(t, proto.Equal(other, batch.GetOperations()[1].GetOrder()))
	assert.Equal(t, []string{"e6f74a22813ef2ab139cfe19da9f9621894a8a116d93295e3821c286d77fc24f"}, left.Digests, "the digest of another@example.com in Workspace 1")
	want := &v1.Order{
		ExternalId: "order-1", OccurredAt: "2026-12-01T10:00:00Z", Currency: "USD", Total: "9.00",
		Lines: []*v1.OrderLine{{ProductId: "p-1", Name: "Stapler", Sku: "STP-1", Quantity: "2", UnitPrice: "4.50"}},
	}
	same := proto.Equal(want, kept)
	assert.True(t, same, "kept %v", kept)
	assert.Empty(t, batch.ProtoReflect().GetUnknown())
}

// An Order and an Identify of the same person in one delivery both lose them: the Order stays and the
// Identify goes.
func TestForgettingAPersonReachesTheIdentifyBesideTheirOrder(t *testing.T) {
	body, err := proto.Marshal(&v1.BusinessEvents{Operations: []*v1.EventSourceResult{
		{UserId: "buyer-7", Operation: &v1.EventSourceResult_Identify{Identify: &v1.EventSourceIdentify{TraitsJson: []byte(`{"email":"Buyer@example.com","first_name":"Bo"}`)}}},
		{UserId: "buyer-7", Phone: "+14155550107", Operation: &v1.EventSourceResult_Order{Order: &v1.Order{ExternalId: "order-1", Email: "buyer@example.com"}}},
	}})
	require.NoError(t, err)

	left, ok := businesseventdeliveries.ForgetPerson(&ent.BusinessEventDelivery{WorkspaceID: 1, NormalizedDelivery: body}, buyer)

	require.True(t, ok)
	want, err := proto.MarshalOptions{Deterministic: true}.Marshal(&v1.BusinessEvents{Operations: []*v1.EventSourceResult{
		{Operation: &v1.EventSourceResult_Ignore{Ignore: &v1.EventSourceIgnore{Reason: "erased"}}},
		{AnonymousId: "erased", Operation: &v1.EventSourceResult_Order{Order: &v1.Order{ExternalId: "order-1"}}},
	}})
	require.NoError(t, err)
	assert.Equal(t, want, left.Body)
	assert.Empty(t, left.Digests)
}

// A body that does not read cannot be kept field by field.
func TestABodyThatDoesNotReadCannotBeForgottenFieldByField(t *testing.T) {
	_, ok := businesseventdeliveries.ForgetPerson(&ent.BusinessEventDelivery{WorkspaceID: 1, NormalizedDelivery: []byte{0xff}}, buyer)

	assert.False(t, ok)
}

// leaver is the person an Erasure by an address no Contact holds takes, beside two Contacts that stay.
var leaver = businesseventdeliveries.Erased{
	Person: deliveryperson.Person{Email: "left@example.com", Phone: "+14155550100"},
	Staying: []deliveryperson.Person{
		{SubjectID: "mona-1"},
		{SubjectID: "bob-1", Email: "bob@example.com", Phone: "+14155550123"},
	},
}

func identify(subject, traits string) *v1.EventSourceResult {
	return &v1.EventSourceResult{UserId: subject, Operation: &v1.EventSourceResult_Identify{Identify: &v1.EventSourceIdentify{TraitsJson: []byte(traits)}}}
}

func track(envelope *v1.EventSourceResult) *v1.EventSourceResult {
	envelope.Operation = &v1.EventSourceResult_Track{Track: &v1.EventSourceTrack{Action: "Plan Changed", PropertiesJson: []byte(`{"plan":"silver"}`)}}
	return envelope
}

func order(envelope *v1.EventSourceResult, email string) *v1.EventSourceResult {
	envelope.Operation = &v1.EventSourceResult_Order{Order: &v1.Order{ExternalId: "order-1", Email: email}}
	return envelope
}

// Whose an operation is follows the order it would be recorded by: the subject_id, the email, the phone,
// and the Identify before it when it names nobody. What the delivery ties to the person by an operation
// of theirs is theirs in every other operation too.
func TestForgettingAPersonLeavesEachOperationToWhoseItIs(t *testing.T) {
	const left = "left@example.com"
	gone := &v1.EventSourceResult{Operation: &v1.EventSourceResult_Ignore{Ignore: &v1.EventSourceIgnore{Reason: "erased"}}}
	orphan := order(&v1.EventSourceResult{AnonymousId: "erased"}, "")
	for _, tc := range []struct {
		name         string
		before, want []*v1.EventSourceResult
	}{
		{
			name:   "an Order by the id the Identify ties to the address",
			before: []*v1.EventSourceResult{identify("guest-7", `{"email":"left@example.com"}`), order(&v1.EventSourceResult{UserId: "guest-7"}, "")},
			want:   []*v1.EventSourceResult{gone, orphan},
		},
		{
			name:   "a Track by that id before the Identify",
			before: []*v1.EventSourceResult{track(&v1.EventSourceResult{UserId: "guest-7"}), identify("guest-7", `{"email":"left@example.com"}`)},
			want:   []*v1.EventSourceResult{gone, gone},
		},
		{
			name:   "an Order after another Contact's Identify is of nobody, not of that Contact",
			before: []*v1.EventSourceResult{identify("mona-1", `{"plan":"silver"}`), order(&v1.EventSourceResult{}, left)},
			want:   []*v1.EventSourceResult{identify("mona-1", `{"plan":"silver"}`), orphan},
		},
		{
			name:   "an Identify by the address with another Contact's phone",
			before: []*v1.EventSourceResult{identify("", `{"email":"left@example.com","phone":"+14155550123","first_name":"Ann"}`)},
			want:   []*v1.EventSourceResult{gone},
		},
		{
			name:   "another Contact's email with the person's phone",
			before: []*v1.EventSourceResult{track(&v1.EventSourceResult{Email: "bob@example.com", Phone: "+14155550100"})},
			want:   []*v1.EventSourceResult{track(&v1.EventSourceResult{Email: "bob@example.com"})},
		},
		{
			name:   "a number written with spaces among the traits of a Contact that stays",
			before: []*v1.EventSourceResult{identify("mona-1", `{"phone":"+1 415 555-0100","plan":"silver"}`)},
			want:   []*v1.EventSourceResult{identify("mona-1", `{"plan":"silver"}`)},
		},
		{
			name:   "the address as the service's own id",
			before: []*v1.EventSourceResult{track(&v1.EventSourceResult{UserId: "Left@example.com"})},
			want:   []*v1.EventSourceResult{gone},
		},
		{
			name:   "somebody else's operations",
			before: []*v1.EventSourceResult{identify("guest-8", `{"email":"other@example.com"}`), track(&v1.EventSourceResult{}), track(&v1.EventSourceResult{Email: "bob@example.com"})},
			want:   []*v1.EventSourceResult{identify("guest-8", `{"email":"other@example.com"}`), track(&v1.EventSourceResult{}), track(&v1.EventSourceResult{Email: "bob@example.com"})},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, err := proto.Marshal(&v1.BusinessEvents{Operations: tc.before})
			require.NoError(t, err)

			left, ok := businesseventdeliveries.ForgetPerson(&ent.BusinessEventDelivery{WorkspaceID: 1, NormalizedDelivery: body}, leaver)

			require.True(t, ok)
			var kept v1.BusinessEvents
			require.NoError(t, proto.Unmarshal(left.Body, &kept))
			want, err := protojson.Marshal(&v1.BusinessEvents{Operations: tc.want})
			require.NoError(t, err)
			got, err := protojson.Marshal(&kept)
			require.NoError(t, err)
			assert.JSONEq(t, string(want), string(got))
		})
	}
}

// resolvedReference is a delivery of a Notification reference about about, resolved to operations that stand
// at outcomes, as the intake keeps it: the digests of whom the reference was about beside those the
// operations name.
func resolvedReference(t *testing.T, about deliveryperson.Person, named []string, operations []*v1.EventSourceResult, outcomes ...businesseventprocessing.OperationOutcome) *ent.BusinessEventDelivery {
	t.Helper()
	body, err := proto.Marshal(&v1.BusinessEvents{Operations: operations})
	require.NoError(t, err)
	stands := make([]businesseventprocessing.Operation, len(outcomes))
	for position, outcome := range outcomes {
		stands[position] = businesseventprocessing.Operation{Kind: businesseventprocessing.Track, Outcome: outcome}
	}
	digests := about.Digests(1)
	for _, name := range named {
		digests = append(digests, deliveryperson.Named(name, "", "").Digests(1)...)
	}
	return &ent.BusinessEventDelivery{WorkspaceID: 1, NormalizedDelivery: body, Operations: stands, PersonDigests: digests}
}

// The paid Order of a reference about the person stays without its customer, and neither their address nor
// their number finds it, whether the Erasure knows both or the address alone.
func TestForgettingWhomAReferenceWasAboutKeepsItsOrder(t *testing.T) {
	about := deliveryperson.Person{Email: "buyer@example.com", Phone: "+14155550107"}
	for name, erased := range map[string]deliveryperson.Person{"a Contact": about, "an address": {Email: "buyer@example.com"}} {
		t.Run(name, func(t *testing.T) {
			delivery := resolvedReference(t, about, nil, []*v1.EventSourceResult{order(&v1.EventSourceResult{}, "buyer@example.com")}, businesseventprocessing.OperationPending)

			left, ok := businesseventdeliveries.ForgetPerson(delivery, businesseventdeliveries.Erased{Person: erased})

			require.True(t, ok)
			var kept v1.BusinessEvents
			require.NoError(t, proto.Unmarshal(left.Body, &kept))
			want := &v1.BusinessEvents{Operations: []*v1.EventSourceResult{order(&v1.EventSourceResult{AnonymousId: "erased"}, "")}}
			same := proto.Equal(want, &kept)
			assert.True(t, same, "kept %v", &kept)
			assert.Empty(t, left.Settled)
			assert.Empty(t, left.Digests)
			assert.Equal(t, delivery.Operations, left.Operations)
		})
	}
}

// What a reference about the person resolved to for a Contact that stays is still that Contact's.
func TestForgettingWhomAReferenceWasAboutKeepsAnotherContactsTrack(t *testing.T) {
	staying := deliveryperson.Person{Email: "bob@example.com"}
	operation := track(&v1.EventSourceResult{Email: "bob@example.com"})
	delivery := resolvedReference(t, deliveryperson.Person{Email: "buyer@example.com"}, nil, []*v1.EventSourceResult{operation}, businesseventprocessing.OperationPending)
	delivery.PersonDigests = append(delivery.PersonDigests, staying.Digests(1)...)

	left, ok := businesseventdeliveries.ForgetPerson(delivery, businesseventdeliveries.Erased{Person: buyer.Person, Staying: []deliveryperson.Person{staying}})

	require.True(t, ok)
	var kept v1.BusinessEvents
	require.NoError(t, proto.Unmarshal(left.Body, &kept))
	want := &v1.BusinessEvents{Operations: []*v1.EventSourceResult{track(&v1.EventSourceResult{Email: "bob@example.com"})}}
	same := proto.Equal(want, &kept)
	assert.True(t, same, "kept %v", &kept)
	assert.Empty(t, left.Settled)
	assert.Equal(t, staying.Digests(1), left.Digests)
	assert.Equal(t, delivery.Operations, left.Operations)
}

// A delivery the Erasure leaves nothing to process ends with the outcome of what was done before.
func TestForgettingWhomAReferenceWasAboutSettlesWithWhatWasDone(t *testing.T) {
	for done, state := range map[businesseventprocessing.OperationOutcome]businesseventprocessing.State{
		businesseventprocessing.OperationAccepted: businesseventprocessing.Applied,
		businesseventprocessing.OperationConflict: businesseventprocessing.Conflict,
	} {
		t.Run(string(done), func(t *testing.T) {
			operations := []*v1.EventSourceResult{track(&v1.EventSourceResult{UserId: "desk-user-7"}), track(&v1.EventSourceResult{UserId: "desk-user-7"})}
			delivery := resolvedReference(t, buyer.Person, []string{"desk-user-7"}, operations, done, businesseventprocessing.OperationFailed)

			left, ok := businesseventdeliveries.ForgetPerson(delivery, buyer)

			require.True(t, ok)
			assert.Equal(t, state, left.Settled)
			assert.Equal(t, []businesseventprocessing.Operation{
				{Kind: businesseventprocessing.Track, Outcome: done},
				{Kind: businesseventprocessing.Track, Outcome: businesseventprocessing.OperationIgnored, Reason: new("erased")},
			}, left.Operations)
		})
	}
}
