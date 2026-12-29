// Package warehouserows maps the app's entities to the rows of a Warehouse feed (ADR 0417). goverter writes
// the mapping, so a column of the contract that nothing fills fails the generation.
package warehouserows

import (
	"encoding/json"
	"math"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Converter is implemented by ConverterImpl (converter_gen.go). The version of a row is its write stamp:
// the later of two writes has the greater one.
//
// goverter:converter
// goverter:output:file ./converter_gen.go
// goverter:matchIgnoreCase
// goverter:ignoreUnexported
// goverter:extend version
// goverter:extend moment
type Converter interface {
	// Event leaves out what an Event keeps of an address and a phone for debugging: the contract has no
	// column for them.
	//
	// goverter:map WrittenXid Version
	// goverter:map . Channel | eventChannel
	// goverter:map Properties | object
	Event(source *ent.Event) (*v1.WarehouseEvent, error)
}

// version is a transaction's id, which stays far below the bound for as long as a Postgres server lives.
func version(xid uint64) int64 { return int64(min(xid, math.MaxInt64)) } //nolint:gosec // bounded in the same line

func moment(at time.Time) *timestamppb.Timestamp { return timestamppb.New(at) }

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
