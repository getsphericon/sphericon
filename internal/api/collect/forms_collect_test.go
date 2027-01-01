package collect_test

import (
	"time"

	"github.com/brianvoe/gofakeit/v7"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
)

// fakeCollectIdentifyForm is a claimed Identify of a device nothing knows, by an address nobody holds.
func fakeCollectIdentifyForm(f *gofakeit.Faker) *collectapi.CollectIdentifyInput {
	return &collectapi.CollectIdentifyInput{
		VisitorID: "dev-" + f.UUID(),
		Email:     collectapi.NewOptNilEmailAddress(collectapi.EmailAddress("fake." + f.UUID() + "@example.com")),
	}
}

// fakeCollectEvent is an Event of the customer's own of a device nothing knows.
func fakeCollectEvent(f *gofakeit.Faker) collectapi.CollectEventInput {
	return collectapi.CollectEventInput{
		VisitorID:     "dev-" + f.UUID(),
		Action:        "page_view",
		ClientEventID: collectapi.ClientEventID(f.UUID()),
	}
}

// fakeCollectEventsForm is a batch of the events, sent now.
func fakeCollectEventsForm(events ...collectapi.CollectEventInput) *collectapi.CollectEventsInput {
	return &collectapi.CollectEventsInput{SentAt: collectapi.Timestamp(time.Now()), Events: events}
}

// fakeCollectStartLinkForm asks for the start link of a device nothing knows.
func fakeCollectStartLinkForm(f *gofakeit.Faker) *collectapi.CollectTelegramStartLinkInput {
	return &collectapi.CollectTelegramStartLinkInput{VisitorID: "dev-" + f.UUID()}
}
