package sendpolicy

import (
	"fmt"
	"slices"
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
	"github.com/getsphericon/sphericon/libs/calendar/window"
)

// WindowRule is the Sending window rule of a Workspace's Channel (ADR 0134): which of its windows
// holds a number. A country's window outranks the Channel's for a number of that country, when the
// Channel takes one.
type WindowRule struct {
	takesCountry bool
	// own is the Channel's own window, nil without one; countries the windows of countries.
	own       *window.Window
	countries map[string]window.Window
}

// NewWindowRule is the rule of a Channel that takes a country's window or not, over its own window
// (nil for none) and the windows of countries.
func NewWindowRule(takesCountry bool, own *window.Window, countries map[string]window.Window) WindowRule {
	return WindowRule{takesCountry: takesCountry, own: own, countries: countries}
}

// window is the window that holds number, and whether one does: its country's when the Channel
// takes one and the Workspace has it, else the Channel's own.
func (r WindowRule) window(number string) (window.Window, bool) {
	if r.takesCountry {
		if w, ok := r.countries[phone.Country(number)]; ok {
			return w, true
		}
	}
	if r.own == nil {
		return window.Window{}, false
	}
	return *r.own, true
}

// Judgement is what the Sending window says of a message to a number at a moment. Its zero value is
// a message no window judged.
type Judgement struct {
	// Windowed is whether a window holds the number. Without one the message may go at any moment:
	// Open is true and the rest is zero.
	Windowed bool
	// Zones is how many zones the window was read in: the number's, with the Contact's own when it
	// is valid and another; none for a number in no zone of a Contact without a valid one.
	Zones int
	// Open is whether the window is open at the moment in every zone.
	Open bool
	// NoLocalTime is whether no moment of the week is open in every zone, or there is no zone to
	// read the window in: the message is Skipped rather than sent at night or kept waiting for ever
	// (ADR 0134).
	NoLocalTime bool
	// Opens is, when it is neither open nor without a local time, the next moment it is open in
	// every zone; zero otherwise.
	Opens time.Time
	// Closes is when the current open stretch ends in any candidate zone, or nil when unrestricted.
	Closes *time.Time
}

// Judge reads the window that holds number at the moment at, in every zone the recipient may be in:
// those of the number (phone.Zones), and contactZone, the Contact's time zone, when it is a valid
// IANA zone. A Contact's zone narrows the window of a number in zones of its own, and is the one
// zone a number in no zone (a global service number) is judged in; with neither, the message has no
// local time. A zone the Instance's zone database cannot load is an error, never a zone left out.
func (r WindowRule) Judge(number string, contactZone *string, at time.Time) (Judgement, error) {
	w, ok := r.window(number)
	if !ok {
		return Judgement{Open: true}, nil
	}
	names := phone.Zones(number)
	locs := make([]*time.Location, 0, len(names)+1)
	for _, name := range names {
		loc, err := timezone.Load(name)
		if err != nil {
			return Judgement{}, fmt.Errorf("sendpolicy: a zone of %s: %w", number, err)
		}
		locs = append(locs, loc)
	}
	if own, ok := timezone.Contact(contactZone); ok && !slices.Contains(names, own.String()) {
		locs = append(locs, own)
	}
	j := Judgement{Windowed: true, Zones: len(locs)}
	if len(locs) == 0 {
		j.NoLocalTime = true
		return j, nil
	}
	result := w.Evaluate(at, locs)
	j.NoLocalTime = !result.HasOverlap()
	j.Open = result.Open()
	j.Opens = result.Opens()
	j.Closes = result.Closes()
	return j, nil
}
