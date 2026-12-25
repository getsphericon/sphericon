package businesseventdeliveries

import (
	"cmp"
	"encoding/json"
	"slices"

	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/sqljson"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/businesseventdelivery"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/businessfacts"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/deliveryperson"
	"github.com/getsphericon/sphericon/internal/kernel/forgotten"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
)

// erasedReason is the reason of an operation an Erasure left nothing of.
const erasedReason = "erased"

// UnsettledDeliveriesOf matches the Business event deliveries of the Workspace that wait or have failed and
// name person by any of its names: only those keep the digests of whom they name, which a delivery drops
// when it settles (ADR 0337). A person without a name matches none.
func UnsettledDeliveriesOf(workspaceID int64, person deliveryperson.Person) predicate.BusinessEventDelivery {
	digests := person.Digests(workspaceID)
	return func(s *sql.Selector) {
		if len(digests) == 0 {
			s.Where(sql.False())
			return
		}
		s.Where(sql.Or(lo.Map(digests, func(digest string, _ int) *sql.Predicate {
			return sqljson.ValueContains(businesseventdelivery.FieldPersonDigests, digest)
		})...))
	}
}

// personDigests identifies the people one unsettled delivery names, each name once.
func personDigests(workspaceID int64, operations []*v1.EventSourceResult) []string {
	return lo.Uniq(lo.FlatMap(peopleOf(operations), func(person deliveryperson.Person, _ int) []string {
		return person.Digests(workspaceID)
	}))
}

func peopleOf(operations []*v1.EventSourceResult) []deliveryperson.Person {
	return lo.FlatMap(operations, func(operation *v1.EventSourceResult, _ int) []deliveryperson.Person { return namedBy(operation) })
}

// namedBy is whom an operation names: beside the names every operation may carry, an Order has its
// customer's email and an Identify has those among its traits. A service may use an address or a number
// as its own id of the person.
func namedBy(operation *v1.EventSourceResult) []deliveryperson.Person {
	named := []deliveryperson.Person{
		deliveryperson.Named(operation.GetUserId(), operation.GetEmail(), operation.GetPhone()),
		deliveryperson.Named("", operation.GetUserId(), operation.GetUserId()),
	}
	if order := operation.GetOrder(); order != nil {
		named = append(named, deliveryperson.Named("", order.GetEmail(), ""))
	}
	if identify := operation.GetIdentify(); identify != nil {
		traits, _ := businessfacts.ParseObject(identify.GetTraitsJson())
		email, _ := traits["email"].(string)
		number, _ := traits["phone"].(string)
		named = append(named, deliveryperson.Named("", email, number))
	}
	return lo.Compact(named)
}

// PeopleOf is everyone the unsettled delivery names, and nobody when its body cannot be read.
func PeopleOf(delivery *ent.BusinessEventDelivery) []deliveryperson.Person {
	kept, err := readKept(delivery.NormalizedDelivery)
	if err != nil {
		return nil
	}
	return peopleOf(kept.GetOperations())
}

// readKept reads a kept delivery without the fields this build does not know, which could name a person.
func readKept(body []byte) (*v1.BusinessEvents, error) {
	var kept v1.BusinessEvents
	err := proto.UnmarshalOptions{DiscardUnknown: true}.Unmarshal(body, &kept)
	return &kept, err
}

// Erased is whom an Erasure takes from a delivery: the person, their Contact (0 for an address no Contact
// holds), and the Contacts that stay among those the delivery names.
type Erased struct {
	ContactID int64
	Person    deliveryperson.Person
	Staying   []deliveryperson.Person
}

// Remainder is what an Erasure leaves of an unsettled delivery: its body, the digests of whom it still
// names, and where each operation stands.
type Remainder struct {
	// Settled is the state the Erasure ends the delivery in, when it leaves nothing of a Notification
	// reference about the person to process: only Operations remain. Empty while the delivery stays as it is.
	Settled    businesseventprocessing.State
	Body       []byte
	Digests    []string
	Operations []businesseventprocessing.Operation
}

// ForgetPerson takes the erased person from an unsettled delivery (ADR 0337). An Order stays without its
// customer. An Identify or a Track of the person goes, one that relies on the person's Identify before
// it included, and is ignored when the delivery is processed. What names a Contact that stays loses only
// the erased names and what repeats them, as an Event does (ADR 0021).
//
// A name the delivery keeps a digest of and no operation carries is of the person its Notification
// reference was about. When that is the erased person, a reference not resolved yet is settled as
// ignored; of a resolved one every operation that names no Contact that stays is theirs, and the delivery
// is settled when none of them is left to process.
//
// ok is false for a body that cannot be read or written back, of which nothing can be kept.
func ForgetPerson(delivery *ent.BusinessEventDelivery, erased Erased) (left Remainder, ok bool) {
	kept, err := readKept(delivery.NormalizedDelivery)
	if err != nil {
		return Remainder{}, false
	}
	operations := kept.GetOperations()
	left.Operations = slices.Clone(delivery.Operations)
	referenced, _ := lo.Difference(delivery.PersonDigests, personDigests(delivery.WorkspaceID, operations))
	ofReference := lo.Some(referenced, erased.Person.Digests(delivery.WorkspaceID))
	if ofReference && len(left.Operations) == 0 {
		// The history shows the reference as one ignored operation.
		left.Settled = businesseventprocessing.Ignored
		left.Operations = []businesseventprocessing.Operation{{
			Kind: businesseventprocessing.Other, Outcome: businesseventprocessing.OperationIgnored, Reason: new(erasedReason),
		}}
		return left, true
	}
	named := whose(delivery, operations, erased.ContactID)
	fates := deliveryperson.Erased{Person: erased.Person, Staying: erased.Staying}.Fates(named)
	if ofReference {
		fates = referenceFates(fates, named, erased.Staying)
	}
	for position, fate := range fates {
		operation := operations[position]
		switch fate {
		case deliveryperson.Untouched:
		case deliveryperson.Stripped:
			strip(operation, erased.Person)
		case deliveryperson.Dropped:
			operations[position] = withoutPerson(operation)
			if operation.GetOrder() == nil && position < len(left.Operations) && left.Operations[position].Unfinished() {
				left.Operations[position].Outcome = businesseventprocessing.OperationIgnored
				left.Operations[position].Reason = new(erasedReason)
			}
		}
	}
	left.Digests = personDigests(delivery.WorkspaceID, operations)
	// The reference's names go with the person they are of, and when nobody else is left to be found by.
	if !ofReference && len(left.Digests) != 0 {
		left.Digests = lo.Union(left.Digests, referenced)
	}
	if ofReference && businesseventprocessing.Next(left.Operations) < 0 {
		left.Settled = businesseventprocessing.Outcome(left.Operations)
	}
	left.Body, err = proto.MarshalOptions{Deterministic: true}.Marshal(kept)
	return left, err == nil
}

// referenceFates are the fates of a resolved Notification reference about the erased person: what names
// no Contact that stays is theirs too, and what does loses whatever repeats the erased names.
func referenceFates(fates []deliveryperson.Fate, named []deliveryperson.Operation, staying []deliveryperson.Person) []deliveryperson.Fate {
	for position, operation := range named {
		switch {
		case fates[position] != deliveryperson.Untouched:
		case operation.After >= 0:
			// It stays with the Identify it relies on, or goes with it.
			if fates[operation.After] == deliveryperson.Dropped {
				fates[position] = deliveryperson.Dropped
			}
		case lo.SomeBy(operation.Names, func(name deliveryperson.Person) bool { return lo.SomeBy(staying, name.Shares) }):
			fates[position] = deliveryperson.Stripped
		default:
			fates[position] = deliveryperson.Dropped
		}
	}
	return fates
}

// whose reads of each operation what says whom it is about, as the recording reads it: an operation that
// names nobody relies on the Identify before it (businessfacts.UsesIdentify), and the last Identify
// recorded is of the Contact the delivery keeps.
func whose(delivery *ent.BusinessEventDelivery, operations []*v1.EventSourceResult, contactID int64) []deliveryperson.Operation {
	recorded := -1
	if next := businesseventprocessing.Next(delivery.Operations); next >= 0 && contactID != 0 && delivery.IdentifiedContact == contactID {
		recorded = businesseventprocessing.IdentifyBefore(delivery.Operations[:next])
	}
	identify := -1
	return lo.Map(operations, func(operation *v1.EventSourceResult, position int) deliveryperson.Operation {
		out := deliveryperson.Operation{Names: namedBy(operation), After: -1, Recorded: position == recorded}
		if operation.GetIdentify() != nil {
			identify = position
			return out
		}
		if identify >= 0 && businessfacts.UsesIdentify(operation.GetUserId(), operations[identify].GetUserId(), operation.GetAnonymousId(),
			lo.EmptyableToPtr(cmp.Or(operation.GetOrder().GetEmail(), operation.GetEmail())), lo.EmptyableToPtr(operation.GetPhone())) {
			out.After = identify
		}
		return out
	})
}

// nobody is the anonymous id of an operation the Erasure left without a name: an operation with one of its
// own is not taken for the person of the Identify before it, who may be another Contact.
const nobody = erasedReason

// withoutPerson is all an Erasure leaves of an operation of the person: an Order without its customer, or
// nothing to do.
func withoutPerson(operation *v1.EventSourceResult) *v1.EventSourceResult {
	order := operation.GetOrder()
	if order == nil {
		return &v1.EventSourceResult{Operation: &v1.EventSourceResult_Ignore{Ignore: &v1.EventSourceIgnore{Reason: erasedReason}}}
	}
	order.Email = ""
	return &v1.EventSourceResult{AnonymousId: nobody, Operation: &v1.EventSourceResult_Order{Order: order}}
}

// strip clears the erased address and number from an operation that stays, with whatever repeats them.
func strip(operation *v1.EventSourceResult, person deliveryperson.Person) {
	values := forgotten.Of(person.Email, person.Phone)
	isEmail := func(text string) bool { return person.Shares(deliveryperson.Named("", text, "")) }
	isPhone := func(text string) bool { return person.Shares(deliveryperson.Named("", "", text)) }
	if isEmail(operation.GetEmail()) {
		operation.Email = ""
	}
	if isPhone(operation.GetPhone()) {
		operation.Phone = ""
	}
	if id := operation.GetUserId(); values.In(id) || isEmail(id) || isPhone(id) {
		operation.UserId = ""
	}
	if values.In(operation.GetMessageId()) {
		operation.MessageId = ""
	}
	if order := operation.GetOrder(); order != nil && isEmail(order.GetEmail()) {
		order.Email = ""
	}
	if identify := operation.GetIdentify(); identify != nil {
		identify.TraitsJson = without(identify.GetTraitsJson(), func(traits map[string]any) map[string]any {
			// These two name the person in whatever way they are written, which values cannot tell.
			if email, _ := traits["email"].(string); isEmail(email) {
				delete(traits, "email")
			}
			if number, _ := traits["phone"].(string); isPhone(number) {
				delete(traits, "phone")
			}
			return values.Without(traits)
		})
	}
	if track := operation.GetTrack(); track != nil {
		track.PropertiesJson = without(track.GetPropertiesJson(), values.Without)
	}
	if operation.GetIdentify() == nil && len(namedBy(operation)) == 0 {
		operation.AnonymousId = nobody
	}
}

// without is the JSON object raw as forget leaves it, and nothing of one that cannot be read or written:
// what cannot be checked for the person is not kept.
func without(raw []byte, forget func(map[string]any) map[string]any) []byte {
	object, ok := businessfacts.ParseObject(raw)
	if !ok || object == nil {
		return nil
	}
	kept, err := json.Marshal(forget(object))
	if err != nil {
		return nil
	}
	return kept
}
