// Package subscriberstanding decides which email addresses stand as subscribed through a Connection after
// its service said something of them, and which of the clicks it recorded are news (ADR 0428). It is a
// stateless package: the connectionsubscribers module reads what stands and writes what does after.
package subscriberstanding

import (
	"cmp"
	"maps"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// Saying is what one record of a service says of an address.
type Saying struct {
	// Record is the service's own id of the record, empty for the answer to a form.
	Record string
	// Email is empty of a record that names no address any more.
	Email emailaddress.Address
	// Subscribed says that the record calls the address subscribed.
	Subscribed bool
	// ContactID is the Contact that consent was recorded for, 0 when it was for none.
	ContactID int64
	// Refused says that the person left the list, which a record without an answer does not.
	Refused bool
	// Click is the click in an email to the address that the record says the person made, nil when it says
	// nothing of one, which takes none back.
	Click *Click
}

// Click is a person's click in an email to their address, as a service recorded it.
type Click struct {
	// At is the zero time when the service does not say it.
	At time.Time
}

// After reports whether the click is another than the last one read, whose time is read, zero when none was.
// One without a time is told from no other. The database keeps read to the microsecond.
func (c Click) After(read time.Time) bool {
	return read.IsZero() || c.At.Truncate(time.Microsecond).After(read)
}

// Clicks are the newest clicks the sayings tell of, by address, of those said of a Contact.
func Clicks(sayings []Saying) map[emailaddress.Address]Click {
	clicks := map[emailaddress.Address]Click{}
	for _, say := range sayings {
		if say.ContactID == 0 || say.Click == nil {
			continue
		}
		if newest, told := clicks[say.Email]; !told || say.Click.At.After(newest.At) {
			clicks[say.Email] = *say.Click
		}
	}
	return clicks
}

// Standing is a subscribed address: the record that speaks for it, empty for the answer to a form, and its
// Contact.
type Standing struct {
	Record    string
	ContactID int64
	// ClickRead is the time of the last click read, zero when none was.
	ClickRead time.Time
}

// After is what stands once the sayings are heard, one after the other, over what stood. A record speaks for
// one address, so what it said of another ends. One that says nothing of the list ends only what it said
// itself: a service may keep its customers and its list apart.
//
// The click read of a record at one address goes with it to the next: a store may keep its time when the
// address changes, and nobody clicked in the new one. An address the record names before its Contact holds it
// stands for that, with the Contact of the one before. Where another record's row stands at the next address,
// that row is left as it is and the click is forgotten: one row holds one Contact. The same click then counts
// there if that Contact later gives the address up to this one.
func After(stood map[emailaddress.Address]Standing, sayings []Saying) map[emailaddress.Address]Standing {
	now := maps.Clone(stood)
	if now == nil {
		now = map[emailaddress.Address]Standing{}
	}
	for _, say := range sayings {
		if say.Record != "" {
			maps.DeleteFunc(now, func(email emailaddress.Address, standing Standing) bool {
				return standing.Record == say.Record && email != say.Email
			})
		}
		standing, stands := now[say.Email]
		before := clickedElsewhere(stood, say)
		switch {
		case say.ContactID != 0:
			now[say.Email] = standing.named(say, before.ClickRead)
		case say.Subscribed && !stands && !before.ClickRead.IsZero():
			now[say.Email] = before
		case stands && !say.Subscribed && (say.Refused || standing.Record == say.Record):
			delete(now, say.Email)
		}
	}
	return now
}

// clickedElsewhere is what stood of the saying's record at another address whose click was read, the newest
// one, and the zero Standing when nothing did.
func clickedElsewhere(stood map[emailaddress.Address]Standing, say Saying) (before Standing) {
	if say.Record == "" {
		return before
	}
	for email, standing := range stood {
		if standing.Record == say.Record && email != say.Email && standing.ClickRead.After(before.ClickRead) {
			before = standing
		}
	}
	return before
}

// named is the address once the saying names it with its Contact, elsewhere being the click read of its
// record at another address.
func (s Standing) named(say Saying, elsewhere time.Time) Standing {
	// An answer to a form leaves the record that speaks for the address.
	next := Standing{Record: cmp.Or(say.Record, s.Record), ContactID: say.ContactID, ClickRead: s.ClickRead}
	if next.ContactID != s.ContactID && next.Record != s.Record {
		// The click read was another person's.
		next.ClickRead = time.Time{}
	}
	if elsewhere.After(next.ClickRead) {
		next.ClickRead = elsewhere
	}
	return next
}
