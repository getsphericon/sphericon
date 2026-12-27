// Package timezone loads a time zone by its IANA name: the one rule of what a stored zone may name
// (a Workspace's, a User's, a Contact's, a Sending window's), and the cache every reader of a zone
// shares. A name is a zone the database knows; the empty name and "Local" are none.
package timezone

import (
	"errors"
	"fmt"
	"sync"
	"time"

	// The zone database is linked into the binary, so a zone loads on a host that has none
	// installed or an older one: the host's database is still read first.
	_ "time/tzdata"
)

// ErrUnknown is a name the zone database does not know.
var ErrUnknown = errors.New("unknown time zone")

// Name is the zone name a Workspace's timezone column stands for: UTC while unset.
func Name(name *string) string {
	if name == nil {
		return "UTC"
	}
	return *name
}

// Location is the zone named by a Workspace's timezone column; an unset one (nil) is UTC.
func Location(name *string) (*time.Location, error) {
	if name == nil {
		return time.UTC, nil
	}
	return Load(*name)
}

// loaded holds every zone Load has read, by name: time.LoadLocation reads and parses the zone
// file on each call, and a send loads one per recipient. Only known names are kept, so the map is
// bounded by the zone database.
var loaded sync.Map

// Load is the zone an IANA name stands for. The empty name and "Local" (the machine's zone,
// which no stored value may depend on) are refused like any unknown name.
func Load(name string) (*time.Location, error) {
	if name == "" || name == "Local" {
		return nil, fmt.Errorf("%w: %q", ErrUnknown, name)
	}
	if v, ok := loaded.Load(name); ok {
		if loc, ok := v.(*time.Location); ok {
			return loc, nil
		}
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("%w: %q", ErrUnknown, name)
	}
	loaded.Store(name, loc)
	return loc, nil
}

// Contact is the zone a Contact's time zone names, when the zone database loads it: one it does
// not (never set, or a name it no longer knows) counts for nothing, and the reader falls back to
// its own zone.
func Contact(name *string) (*time.Location, bool) {
	if name == nil {
		return nil, false
	}
	loc, err := Load(*name)
	return loc, err == nil
}

// Zone is the zone a Contact's local times are read in: the Contact's own when the zone database
// loads it, by the Report day's rule, and the Workspace time zone otherwise, UTC while unset.
// Zone(nil, workspace) is the Workspace time zone, in which customfieldtype.DateIn reads a value. A Workspace
// zone the database does not load is an error: it was checked when it was written.
func Zone(contact, workspace *string) (*time.Location, error) {
	fallback, err := Location(workspace)
	if err != nil {
		return nil, fmt.Errorf("workspace time zone: %w", err)
	}
	own, ok := Contact(contact)
	if !ok {
		return fallback, nil
	}
	return own, nil
}
