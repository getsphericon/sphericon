package events_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// A visitor id in a Webhook payload comes with the namespace it is in (ADR 0236): the same text in two
// namespaces is two visitors, so a receiver cannot tell them apart by the id alone.
func TestACustomerEventWebhookNamesTheNamespaceOfItsVisitor(t *testing.T) {
	env := testhelper.Setup(t)
	type body struct {
		Data struct {
			VisitorID        *string `json:"visitorId"`
			VisitorNamespace *string `json:"visitorNamespace"`
		} `json:"data"`
	}
	read := func(ev *events.CollectedEvent) body {
		raw := deliveryBody(t, env, ev)
		var b body
		require.NoError(t, json.Unmarshal(raw, &b))
		return b
	}

	tracker := read(&events.CollectedEvent{WorkspaceID: fixtures.InitechID, Action: "tracked", VisitorID: "same-id"})
	platform := read(&events.CollectedEvent{WorkspaceID: fixtures.GlobexID, Action: "forwarded", VisitorID: "same-id", EventSourceID: fixtures.EventSourceGlobexSegmentID, VisitorNamespace: visitornamespace.OfPlatform("segment")})
	nobody := read(&events.CollectedEvent{WorkspaceID: fixtures.InitechID, Action: "sent", Email: "a@initech.test"})

	assert.Equal(t, "tracker", *tracker.Data.VisitorNamespace)
	assert.Equal(t, "segment", *platform.Data.VisitorNamespace)
	assert.Nil(t, nobody.Data.VisitorID)
	assert.Nil(t, nobody.Data.VisitorNamespace, "an Event with no visitor has no namespace")
}

func TestAContactErasedWebhookNamesTheNamespaceOfEachErasedVisitor(t *testing.T) {
	env := testhelper.Setup(t)

	raw := deliveryBody(t, env, &contactevents.ContactErased{
		WorkspaceID: fixtures.InitechID, SubjectID: "s-1", IdentifierKind: contactevents.IdentifiedByVisitorID, RequesterKind: contactevents.RequestedByAPIToken, RequesterID: 1,
		Visitors: []visitornamespace.Visitor{
			{VisitorID: "same-id", Namespace: visitornamespace.Tracker},
			{VisitorID: "same-id", Namespace: visitornamespace.OfPlatform("rudderstack")},
		},
	})

	var got struct {
		Data struct {
			Visitors []map[string]string `json:"visitors"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(raw, &got))
	assert.Equal(t, []map[string]string{
		{"visitorId": "same-id", "namespace": "tracker"},
		{"visitorId": "same-id", "namespace": "rudderstack"},
	}, got.Data.Visitors)
}
