// Package sendingwindow is the Sending window of the sending context (ADR 0134): for a number, the
// Contact's time zone and a moment, whether the Workspace's window is open in every zone that may be
// the recipient's, and if not the next moment it is open in all of them, or that none comes within
// a week. The zones are those the number's prefix may be in (phone.Zones: every zone of its country
// when the prefix maps none), and the Contact's own when it is a valid one, which narrows the window
// and, for a number in no zone, is the one zone it is judged in. The Workspace's windows are its own table: it owns their rows, their
// checks and their replacement (settings.go), which the sending rules edit
// (internal/domain/sending/sendingrules) coordinates with the Workspace's revision.
package sendingwindow

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/getsphericon/sphericon/ent"
	entwindow "github.com/getsphericon/sphericon/ent/sendingwindow"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
	"github.com/getsphericon/sphericon/libs/calendar/window"
)

// Module is the Sending window module. It is stateless.
type Module struct{}

// New builds the module.
func New() *Module { return &Module{} }

// Rule is the Sending window rule of a Workspace's Channel: which of its windows holds a number. A
// country's row outranks the Channel's for a number of that country (channels.Channel.TakesCountry).
type Rule struct {
	channel channels.Channel
	// own is the Channel's own window, nil without one; countries the windows of countries.
	own       *window.Window
	countries map[string]window.Window
}

// Rule reads the Sending window rule of the scoped Workspace's Channel ch from its window rows. A
// Channel no window holds (channels.Channel.HasSendingWindow) has a rule with none.
func (m *Module) Rule(ctx context.Context, s *ent.Scoped, ch channels.Channel) (Rule, error) {
	rule := Rule{channel: ch, countries: map[string]window.Window{}}
	if !ch.HasSendingWindow() {
		return rule, nil
	}
	rows, err := s.SendingWindow().Query().Where(entwindow.ChannelEQ(ch)).All(ctx)
	if err != nil {
		return Rule{}, fmt.Errorf("sendingwindow: read the windows: %w", err)
	}
	settings := make([]Setting, 0, len(rows)+1)
	for _, r := range rows {
		settings = append(settings, Setting{Channel: r.Channel, Country: r.Country, Hours: Hours(r)})
	}
	// The Channel's Default holds while the Workspace has no row of its own on it.
	for _, r := range WithDefaults(settings) {
		if r.Channel != ch {
			continue
		}
		w := window.NewWindow(r.Hours)
		if r.Country == nil {
			rule.own = &w
			continue
		}
		rule.countries[*r.Country] = w
	}
	return rule, nil
}

// window is the window that holds number, and whether one does: its country's row when the
// Channel takes one and the Workspace has it, else the Channel's own.
func (r Rule) window(number string) (window.Window, bool) {
	if r.channel.TakesCountry() {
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
func (r Rule) Judge(number string, contactZone *string, at time.Time) (Judgement, error) {
	w, ok := r.window(number)
	if !ok {
		return Judgement{Open: true}, nil
	}
	names := phone.Zones(number)
	locs := make([]*time.Location, 0, len(names)+1)
	for _, name := range names {
		loc, err := timezone.Load(name)
		if err != nil {
			return Judgement{}, fmt.Errorf("sendingwindow: a zone of %s: %w", number, err)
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
