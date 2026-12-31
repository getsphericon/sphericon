package subscriberstanding_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/subscriberstanding"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

const (
	ada, next emailaddress.Address = "ada@example.com", "next@example.com"

	store, other = "42", "7"

	person, neighbor int64 = 1, 2
)

var clicked = time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)

type standings = map[emailaddress.Address]subscriberstanding.Standing

func TestAfter(t *testing.T) {
	later := clicked.Add(time.Hour)
	read := subscriberstanding.Standing{Record: store, ContactID: person, ClickRead: clicked}
	unread := subscriberstanding.Standing{Record: store, ContactID: person}
	neighbors := subscriberstanding.Standing{Record: other, ContactID: neighbor}
	subscribed := func(record string, email emailaddress.Address, contactID int64) subscriberstanding.Saying {
		return subscriberstanding.Saying{Record: record, Email: email, Subscribed: true, ContactID: contactID}
	}
	cases := map[string]struct {
		stood standings
		said  []subscriberstanding.Saying
		want  standings
	}{
		"a first subscriber":            {nil, []subscriberstanding.Saying{subscribed(store, ada, person)}, standings{ada: unread}},
		"one no Contact holds":          {nil, []subscriberstanding.Saying{subscribed(store, ada, 0)}, standings{}},
		"the same record again":         {standings{ada: read}, []subscriberstanding.Saying{subscribed(store, ada, person)}, standings{ada: read}},
		"an answer to a form":           {standings{ada: read}, []subscriberstanding.Saying{subscribed("", ada, person)}, standings{ada: read}},
		"a record that says nothing":    {standings{ada: read}, []subscriberstanding.Saying{{Record: store, Email: ada}}, standings{}},
		"another that says nothing":     {standings{ada: read}, []subscriberstanding.Saying{{Record: other, Email: ada}}, standings{ada: read}},
		"another that says they left":   {standings{ada: read}, []subscriberstanding.Saying{{Record: other, Email: ada, Refused: true}}, standings{}},
		"a record without an address":   {standings{ada: read}, []subscriberstanding.Saying{{Record: store}}, standings{}},
		"the address moves":             {standings{ada: read}, []subscriberstanding.Saying{subscribed(store, next, person)}, standings{next: read}},
		"it moves before the Contact":   {standings{ada: read}, []subscriberstanding.Saying{subscribed(store, next, 0)}, standings{next: read}},
		"it moves with no click read":   {standings{ada: unread}, []subscriberstanding.Saying{subscribed(store, next, 0)}, standings{}},
		"the Contact follows":           {standings{next: read}, []subscriberstanding.Saying{subscribed(store, next, person)}, standings{next: read}},
		"it moves back in one report":   {standings{ada: read}, []subscriberstanding.Saying{subscribed(store, next, person), subscribed(store, ada, person)}, standings{ada: unread}},
		"another Contact takes it":      {standings{ada: read}, []subscriberstanding.Saying{subscribed(other, ada, neighbor)}, standings{ada: neighbors}},
		"it is taken and moves at once": {standings{ada: read}, []subscriberstanding.Saying{subscribed(other, ada, neighbor), subscribed(store, next, person)}, standings{ada: neighbors, next: read}},
		"another record of the Contact": {standings{ada: read}, []subscriberstanding.Saying{subscribed(other, ada, person)}, standings{ada: {Record: other, ContactID: person, ClickRead: clicked}}},
		"it moves to a later click read": {
			standings{ada: read, next: {Record: other, ContactID: person, ClickRead: later}},
			[]subscriberstanding.Saying{subscribed(store, next, person)},
			standings{next: {Record: store, ContactID: person, ClickRead: later}},
		},
		"it moves to a neighbor's address": {standings{ada: read, next: neighbors}, []subscriberstanding.Saying{subscribed(store, next, 0)}, standings{next: neighbors}},
	}
	for name, tt := range cases {
		t.Run(name, func(t *testing.T) {
			got := subscriberstanding.After(tt.stood, tt.said)
			assert.Equal(t, tt.want, got)
		})
	}
}

// However often a record changes its address, whether the Contact has followed or not, the click read of it is
// news at none of them.
func TestAClickReadIsNoNewsWhereverItsRecordMoves(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		at := rapid.SampledFrom([]time.Time{clicked, {}}).Draw(t, "at")
		click := subscriberstanding.Click{At: at}
		now := standings{ada: {Record: store, ContactID: person, ClickRead: clicked}}
		emails := rapid.SliceOfN(rapid.SampledFrom([]emailaddress.Address{ada, next, "third@example.com"}), 1, 8).Draw(t, "emails")
		for _, email := range emails {
			now = subscriberstanding.After(now, []subscriberstanding.Saying{{
				Record: store, Email: email, Subscribed: true, Click: &click,
				ContactID: rapid.SampledFrom([]int64{0, person}).Draw(t, "contact"),
			}})
			assert.Equal(t, standings{email: {Record: store, ContactID: person, ClickRead: clicked}}, now)
			assert.False(t, click.After(now[email].ClickRead))
			assert.True(t, subscriberstanding.Click{At: clicked.Add(time.Second)}.After(now[email].ClickRead))
		}
	})
}

func TestClickAfter(t *testing.T) {
	for name, tt := range map[string]struct {
		at, read time.Time
		want     bool
	}{
		"none was read":               {at: clicked, want: true},
		"none was read, without time": {want: true},
		"the same":                    {at: clicked, read: clicked},
		"the same, finer than stored": {at: clicked.Add(time.Nanosecond), read: clicked},
		"an older one":                {at: clicked.Add(-time.Hour), read: clicked},
		"a later one":                 {at: clicked.Add(time.Microsecond), read: clicked, want: true},
		"without a time":              {read: clicked},
	} {
		t.Run(name, func(t *testing.T) {
			got := subscriberstanding.Click{At: tt.at}.After(tt.read)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestClicks(t *testing.T) {
	older, newer := &subscriberstanding.Click{At: clicked}, &subscriberstanding.Click{At: clicked.Add(time.Hour)}
	said := func(email emailaddress.Address, contactID int64, click *subscriberstanding.Click) subscriberstanding.Saying {
		return subscriberstanding.Saying{Email: email, Subscribed: true, ContactID: contactID, Click: click}
	}

	newestLast := subscriberstanding.Clicks([]subscriberstanding.Saying{said(ada, person, older), said(ada, person, newer)})
	newestFirst := subscriberstanding.Clicks([]subscriberstanding.Saying{said(ada, person, newer), said(ada, person, older)})
	none := subscriberstanding.Clicks([]subscriberstanding.Saying{said(ada, 0, newer), said(next, person, nil)})
	timeless := subscriberstanding.Clicks([]subscriberstanding.Saying{said(ada, person, &subscriberstanding.Click{})})

	want := map[emailaddress.Address]subscriberstanding.Click{ada: *newer}
	assert.Equal(t, want, newestLast)
	assert.Equal(t, want, newestFirst)
	assert.Empty(t, none)
	assert.Equal(t, map[emailaddress.Address]subscriberstanding.Click{ada: {}}, timeless)
}
