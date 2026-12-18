package events_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestDecodeKnowsEveryEventName(t *testing.T) {
	for _, name := range []string{
		systemevent.ContactCreated,
		systemevent.ContactErased,
		systemevent.MessageSent,
		systemevent.MessageDelivered,
		systemevent.EmailDelayed,
		systemevent.EmailDropped,
		systemevent.EmailOpened,
		systemevent.MessageClicked,
		systemevent.EmailUnsubscribed,
		systemevent.EmailBounced,
		systemevent.EmailComplained,
		systemevent.EmailConfirmed,
		systemevent.SmsConfirmed,
		systemevent.MessageUndelivered,
		events.NameCollected,
		events.NameAuditEntry,
		sendingevents.NameTrackingDomainChanged,
		identityevents.NameUserVerificationRequested,
		identityevents.NameUserPasswordResetRequested,
		identityevents.NameUserEmailChangeRequested,
		identityevents.NameUserDeletionRequested,
		identityevents.NameUserAddressClaimed,
		identityevents.NameUserSignedUp,
		identityevents.NameUserEmailChanged, identityevents.NameUserPasswordChanged, identityevents.NameUserIdentityLinked,
		identityevents.NameUserDeleted,
		identityevents.NameUserPasskeyAdded,
		identityevents.NameUserPasskeyRemoved,
		identityevents.NameUserSecondFactorReset,
		identityevents.NameInvitationCreated,
		identityevents.NameWorkspaceSecondFactorRequired,
		identityevents.NameWorkspaceMarketingEmailArmed,
		identityevents.NameMembershipSecondFactorReminderDue,
		identityevents.NameWorkspaceSuspended,
		identityevents.NameJoinDomainLost,
		sendingevents.NameSendingDomainVerificationLost,
		sendingevents.NameTrackingDomainReplaced,
		sendingevents.NameTrackingDomainRemoved,
		orchestrationevents.NameWebhookEndpointDisabled,
		orchestrationevents.NameNotifyQueued,
	} {
		ev, err := registry.Decode(events.Envelope{Name: name, Data: []byte(`{"action":"` + name + `"}`)})
		require.NoError(t, err, name)
		assert.Equal(t, name, ev.EventName(), "an event reports the name it is registered under")
	}
}

func TestEventsReportTheirEnvelopeMetadata(t *testing.T) {
	for _, ev := range []events.Projected{
		&contactevents.ContactCreated{WorkspaceID: 7},
		&sendingevents.EmailEngagement{Action: systemevent.EmailOpened, WorkspaceID: 7},
		&sendingevents.MessageDelivery{Action: systemevent.EmailBounced, WorkspaceID: 7},
		&contactevents.EmailConfirmed{WorkspaceID: 7},
		&contactevents.SmsConfirmed{WorkspaceID: 7},
		&sendingevents.MessageDelivery{Action: systemevent.MessageUndelivered, WorkspaceID: 7},
		&events.CollectedEvent{WorkspaceID: 7, Action: "page_view"},
	} {
		assert.EqualValues(t, 7, ev.Workspace(), "%T", ev)
		assert.Positive(t, ev.EventVersion(), "%T", ev)
		assert.NotEmpty(t, ev.EventName(), "%T", ev)
		assert.NotEmpty(t, ev.Project().Action, "%T", ev)
	}
}

// A version 1 webhook_endpoint.disabled still queued, as it was stored, decodes to the reason the
// events package declares and to no run of failures, which its notice is worded without.
func TestAVersion1DisabledEndpointDecodesWithoutARunOfFailures(t *testing.T) {
	for stored, reason := range map[string]orchestrationevents.WebhookDisabledReason{
		"gone":               orchestrationevents.WebhookDisabledGone,
		"persistent_failure": orchestrationevents.WebhookDisabledPersistentFailure,
	} {
		ev, err := registry.Decode(events.Envelope{Name: orchestrationevents.NameWebhookEndpointDisabled, Version: 1,
			Data: []byte(`{"workspaceId":7,"endpointId":3,"origin":"https://hooks.example.com","reason":"` + stored + `"}`)})
		require.NoError(t, err, stored)
		e, ok := ev.(*orchestrationevents.WebhookEndpointDisabled)
		require.True(t, ok, stored)
		assert.Equal(t, reason, e.Reason, stored)
		assert.False(t, e.Measured(), stored)
	}
}

func TestAQueuedEmailConfirmationUsesTheCurrentActionWhenDelivered(t *testing.T) {
	delivery, err := registry.WebhookDeliveryOf(events.Envelope{
		Name: "marketing.confirmed", Version: 1, WorkspaceID: 7,
		Data: []byte(`{"workspaceId":7,"email":"person@example.com","provenance":"double_opt_in"}`),
	})
	require.NoError(t, err)
	assert.Equal(t, "email.confirmed", delivery.Name)
	assert.Equal(t, channels.Email, delivery.Channel)
}

func TestQueuedClicksKeepTheirChannelAndPublicAction(t *testing.T) {
	for _, ch := range channels.All() {
		channel := string(ch)
		delivery, err := registry.WebhookDeliveryOf(events.Envelope{
			Name: channel + ".clicked", Version: 1, WorkspaceID: 7,
			Data: []byte(`{"workspaceId":7,"contactId":5,"outboundMessageId":3,"destination":"subject","email":"person@example.com","url":"https://example.com/offer","machine":true}`),
		})
		require.NoError(t, err, channel)
		assert.Equal(t, "message.clicked", delivery.Name, channel)
		assert.Equal(t, channels.Channel(channel), delivery.Channel)
	}
}
