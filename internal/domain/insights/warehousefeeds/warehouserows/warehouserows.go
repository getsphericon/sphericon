// Package warehouserows maps the app's entities to the rows of a Warehouse feed (ADR 0417). goverter writes
// the mapping, so a column of the contract that nothing fills fails the generation.
package warehouserows

import (
	"encoding/json"
	"math"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Converter is implemented by ConverterImpl (converter_gen.go). The version of a row is its write stamp:
// the later of two writes has the greater one. A table sent whole has no stamp, and its caller sets the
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
type Converter interface {
	// Event leaves out what an Event keeps of an address and a phone for debugging: the contract has no
	// column for them.
	//
	// goverter:map WrittenXid Version
	// goverter:map . Channel | eventChannel
	// goverter:map Properties | object
	Event(source *ent.Event) (*v1.WarehouseEvent, error)
	// Contact takes the ids of the Tags from the loaded Tags edge. It says nothing of whether the person
	// may be written to: that is kept apart from the Contact, and a change of it stamps nothing.
	//
	// goverter:map WrittenXid Version
	// goverter:map CustomFields CustomFields | object
	// goverter:map Edges.Tags TagIds | tagIDs
	Contact(source *ent.Contact) (*v1.WarehouseContact, error)
	// goverter:ignore Version
	Tag(source *ent.Tag) *v1.WarehouseTag
}

// Version is a transaction's id, which stays far below the bound for as long as a Postgres server lives.
func Version(xid uint64) int64 { return int64(min(xid, math.MaxInt64)) } //nolint:gosec // bounded in the same line

func moment(at time.Time) *timestamppb.Timestamp { return timestamppb.New(at) }

func address(a emailaddress.Address) string { return string(a) }

// date is a calendar date with no time and no zone.
func date(day time.Time) string { return day.Format(time.DateOnly) }

func tagIDs(tags []*ent.Tag) []int64 {
	return lo.Map(tags, func(t *ent.Tag, _ int) int64 { return t.ID })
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
