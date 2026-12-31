// Package warehouserows maps the app's entities to the rows of a Warehouse feed (ADR 0417). goverter writes
// the mapping, so a column of the contract that nothing fills fails the generation.
package warehouserows

import (
	"encoding/json"
	"math"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/sourcekind"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Converter is implemented by ConverterImpl (converter_gen.go). The version of a row is its write stamp:
// the later of two writes has the greater one. A table sent whole has no stamp, and its caller gives the
// version.
//
// goverter:converter
// goverter:output:file ./converter_gen.go
// goverter:matchIgnoreCase
// goverter:ignoreUnexported
// goverter:extend Version
// goverter:extend address
// goverter:extend date
// goverter:extend moment
// goverter:extend decimalText
type Converter interface {
	// Event leaves out what an Event keeps of an address and a phone for debugging: the contract has no
	// column for them.
	//
	// goverter:map WrittenXid Version
	// goverter:map . Channel | eventChannel
	// goverter:map Properties | object
	Event(source *ent.Event) (*v1.WarehouseEvent, error)
	// Order has no amount: revenue is the sum of the movements. A credit that a refusal of tracking
	// cleared leaves its columns empty.
	//
	// goverter:map WrittenXid Version
	// goverter:map OrderID ExternalId
	// goverter:map Lines | objects
	// goverter:map CreditedChannel | channelName
	// goverter:map CreditedClickAt | momentOf
	Order(source *ent.Order) (*v1.WarehouseOrder, error)
	// goverter:map WrittenXid Version
	// goverter:map Change Amount
	OrderMovement(source *ent.OrderMovement) *v1.WarehouseOrderMovement
	// Contact takes the ids of the Tags from the loaded Tags edge. It says nothing of whether the person
	// may be written to: that is kept apart from the Contact, and a change of it stamps nothing. A Source that is
	// not known leaves its columns empty, the kind too, which a direct one has.
	//
	// goverter:autoMap Contact
	// goverter:map Contact.WrittenXid Version
	// goverter:map Contact.CustomFields CustomFields | object
	// goverter:map Contact.Edges.Tags TagIds | tagIDs
	// goverter:map First.Kind FirstSourceKind | kindOf
	// goverter:map First.OccurredAt FirstSourceOccurredAt | momentOf
	// goverter:map First.CampaignID FirstSourceCampaignId | given
	// goverter:map First.CampaignName FirstSourceCampaignName | given
	// goverter:map First.UtmSource FirstSourceUtmSource | given
	// goverter:map First.UtmMedium FirstSourceUtmMedium | given
	// goverter:map First.UtmTerm FirstSourceUtmTerm | given
	// goverter:map First.UtmContent FirstSourceUtmContent | given
	// goverter:map First.Referrer FirstSourceReferrer | given
	// goverter:map First.BroadcastID FirstSourceBroadcastId
	// goverter:map First.AutomationID FirstSourceAutomationId
	// goverter:map Last.Kind LastSourceKind | kindOf
	// goverter:map Last.OccurredAt LastSourceOccurredAt | momentOf
	// goverter:map Last.CampaignID LastSourceCampaignId | given
	// goverter:map Last.CampaignName LastSourceCampaignName | given
	// goverter:map Last.UtmSource LastSourceUtmSource | given
	// goverter:map Last.UtmMedium LastSourceUtmMedium | given
	// goverter:map Last.UtmTerm LastSourceUtmTerm | given
	// goverter:map Last.UtmContent LastSourceUtmContent | given
	// goverter:map Last.Referrer LastSourceReferrer | given
	// goverter:map Last.BroadcastID LastSourceBroadcastId
	// goverter:map Last.AutomationID LastSourceAutomationId
	Contact(source *ContactWithSources) (*v1.WarehouseContact, error)
	// AdSpend leaves the account and the id of the campaign empty where the origin names none.
	//
	// goverter:map WrittenXid Version
	// goverter:map AccountID AccountId | text
	// goverter:map CampaignID CampaignId | text
	AdSpend(source *ent.AdSpend) *v1.WarehouseAdSpend
	// goverter:map Version | givenVersion
	// goverter:context version
	Tag(source *ent.Tag, version int64) *v1.WarehouseTag
	// goverter:map Version | givenVersion
	// goverter:context version
	Broadcast(source *ent.Broadcast, version int64) *v1.WarehouseBroadcast
	// goverter:map Version | givenVersion
	// goverter:context version
	Automation(source *ent.Automation, version int64) *v1.WarehouseAutomation
}

// ContactWithSources is a Contact with its first and its last Source, nil for one that is not known.
type ContactWithSources struct {
	Contact     ent.Contact
	First, Last *ent.ContactSource
}

// text is a value the app keeps empty where it was not given.
func text(value string) *string { return lo.EmptyableToPtr(value) }

// given is text of a Source that may not be known.
func given(value *string) *string { return lo.EmptyableToPtr(lo.FromPtr(value)) }

func kindOf(kind *sourcekind.Kind) *string { return given((*string)(kind)) }

// Version is a transaction's id, which stays far below the bound for as long as a Postgres server lives.
func Version(xid uint64) int64 { return int64(min(xid, math.MaxInt64)) }

// givenVersion is the version a table sent whole gives each of its rows.
//
// goverter:context version
func givenVersion(version int64) int64 { return version }

func moment(at time.Time) *timestamppb.Timestamp { return timestamppb.New(at) }

func address(a emailaddress.Address) string { return string(a) }

// date is a calendar date with no time and no zone.
func date(day time.Time) string { return day.Format(time.DateOnly) }

func tagIDs(tags []*ent.Tag) []int64 {
	return lo.Map(tags, func(t *ent.Tag, _ int) int64 { return t.ID })
}

// decimalText is an amount as exact as the column that holds it.
func decimalText(amount decimal.Decimal) string { return amount.String() }

func momentOf(at *time.Time) *timestamppb.Timestamp {
	if at == nil {
		return nil
	}
	return moment(*at)
}

func channelName(channel *channels.Channel) *string {
	if channel == nil {
		return nil
	}
	name := string(*channel)
	return &name
}

// objects is each line of an Order as JSON text.
func objects(lines []map[string]any) ([]string, error) {
	out := make([]string, len(lines))
	for i, line := range lines {
		text, err := object(line)
		if err != nil {
			return nil, err
		}
		out[i] = text
	}
	return out, nil
}

// eventChannel is the Channel the catalogue or the Event itself names, nil for none.
func eventChannel(source *ent.Event) *string {
	channel := string(systemevent.ChannelOf(source.Action, source.Properties["channel"]))
	if channel == "" {
		return nil
	}
	return &channel
}

// object is properties as JSON text, "{}" when there are none.
func object(properties map[string]any) (string, error) {
	if properties == nil {
		return "{}", nil
	}
	text, err := json.Marshal(properties)
	return string(text), err
}
