package jobs_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// unbound is telegram.unbound of the Acme Contact for the reason via.
func unbound(contactID int64, email string, via systemevent.TelegramUnboundVia) *contactevents.TelegramUnbound {
	return &contactevents.TelegramUnbound{
		WorkspaceID: fixtures.AcmeID, ContactID: contactID, Email: email, IntegrationID: fixtures.IntegrationAcmeTelegramID, Via: via,
		DedupID: "telegram.unbound/" + string(via),
	}
}

// unboundVia is a Segment's Condition of the Contacts that lost a Telegram chat for the reason via
// at least once.
const unboundVia = `{"kind":"group","combinator":"and","entries":[{"kind":"event",
	"selection":{"kind":"system","action":"telegram.unbound","channels":["telegram"]},"operator":"atLeast","times":1,
	"filter":{"kind":"group","combinator":"and","entries":[{"kind":"property","key":"via","test":{"kind":"text","operator":"eq","value":"%s"}}]}}]}`

// telegram.unbound is a record (ADR 0301): a Segment counts it and tells its causes apart by via,
// and an endpoint subscribed to it receives both causes, a gone chat flagged as a
// machine observation.
func TestTelegramUnboundIsCountedByViaAndDeliveredForBothCauses(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	publishEvent(t, env, unbound(fixtures.ContactAliceID, fixtures.ContactAliceEmail, systemevent.TelegramUnboundGone))
	publishEvent(t, env, unbound(fixtures.ContactBobID, fixtures.ContactBobEmail, systemevent.TelegramUnboundMoved))

	lost := func(via string) []string {
		p, err := condition.New(time.Now).Compile(ctx, s, testhelper.SegmentCondition(t, fmt.Sprintf(unboundVia, via)))
		require.NoError(t, err)
		return s.Contact().Query().Where(contact.IDIn(fixtures.ContactAliceID, fixtures.ContactBobID), p).
			Order(contact.ByEmail()).Select(contact.FieldEmail).StringsX(ctx)
	}
	gone := lost("gone")
	moved := lost("moved")
	assert.Equal(t, []string{fixtures.ContactAliceEmail}, gone)
	assert.Equal(t, []string{fixtures.ContactBobEmail}, moved)

	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})

	deliveries := lo.Filter(env.QueuedDeliveries(t), func(d testhelper.QueuedDelivery, _ int) bool {
		return d.EndpointID == fixtures.WebhookCodebasicsTelegramUnboundID && d.EventName == systemevent.TelegramUnbound
	})
	data := lo.Map(deliveries, func(d testhelper.QueuedDelivery, _ int) any { return bodyOf(t, d)["data"] })
	assert.ElementsMatch(t, []any{
		map[string]any{"contactId": testhelper.ID(fixtures.ContactAliceID), "email": fixtures.ContactAliceEmail, "integrationId": testhelper.ID(fixtures.IntegrationAcmeTelegramID), "via": "gone", "machine": true},
		map[string]any{"contactId": testhelper.ID(fixtures.ContactBobID), "email": fixtures.ContactBobEmail, "integrationId": testhelper.ID(fixtures.IntegrationAcmeTelegramID), "via": "moved", "machine": false},
	}, data)
}
