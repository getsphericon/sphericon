package events_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// webhookContract is the contract's WebhookEvent union: each type's variant, and the variant of a
// type the mapping does not name (a customer's own action).
type webhookContract struct {
	doc      *openapi3.T
	mapping  map[string]string
	fallback string
}

func loadWebhookContract(t *testing.T) webhookContract {
	t.Helper()
	doc, err := openapi3.NewLoader().LoadFromData(externalapi.SpecJSON())
	require.NoError(t, err)
	var raw struct {
		Components struct {
			Schemas struct {
				WebhookEvent struct {
					Discriminator struct {
						PropertyName   string            `json:"propertyName"`
						Mapping        map[string]string `json:"mapping"`
						DefaultMapping string            `json:"defaultMapping"`
					} `json:"discriminator"`
				} `json:"WebhookEvent"`
			} `json:"schemas"`
		} `json:"components"`
	}
	require.NoError(t, json.Unmarshal(externalapi.SpecJSON(), &raw))
	d := raw.Components.Schemas.WebhookEvent.Discriminator
	require.Equal(t, "type", d.PropertyName)
	return webhookContract{doc: doc, mapping: d.Mapping, fallback: d.DefaultMapping}
}

// validate checks body against the variant of its type, closed: beyond the schema's own types and
// required keys, any key the schema does not declare also fails.
func (c webhookContract) validate(body []byte) error {
	var value map[string]any
	if err := json.Unmarshal(body, &value); err != nil {
		return err
	}
	ref, ok := c.mapping[fmt.Sprint(value["type"])]
	if !ok {
		ref = c.fallback
	}
	schema := c.doc.Components.Schemas[strings.TrimPrefix(ref, "#/components/schemas/")]
	if schema == nil {
		return fmt.Errorf("no schema %s", ref)
	}
	if err := schema.Value.VisitJSON(value, openapi3.EnableFormatValidation()); err != nil {
		return err
	}
	return closed(schema.Value, value, "")
}

// closed reports any key the schema does not declare. A JSON object open by its
// schema (additionalProperties) is not walked. VisitJSON checks required keys.
func closed(s *openapi3.Schema, value any, at string) error {
	if len(s.AnyOf) > 0 {
		if value == nil {
			return nil
		}
		for _, arm := range s.AnyOf {
			if !arm.Value.Type.Is(openapi3.TypeNull) {
				return closed(arm.Value, value, at)
			}
		}
	}
	switch v := value.(type) {
	case map[string]any:
		if s.AdditionalProperties.Schema != nil || (s.AdditionalProperties.Has != nil && *s.AdditionalProperties.Has) {
			return nil
		}
		for key, item := range v {
			prop, declared := s.Properties[key]
			if !declared {
				return fmt.Errorf("%s/%s is not declared", at, key)
			}
			if err := closed(prop.Value, item, at+"/"+key); err != nil {
				return err
			}
		}

	case []any:
		for i, item := range v {
			if err := closed(s.Items.Value, item, fmt.Sprintf("%s/%d", at, i)); err != nil {
				return err
			}
		}
	}
	return nil
}

// Every event type a Webhook endpoint receives has a variant in the contract's WebhookEvent, and
// a delivery of it, every field set, is that variant exactly; so is a customer's own Event, which
// the mapping leaves to the default variant.
func TestEveryWebhookPayloadIsItsTypesSchema(t *testing.T) {
	contract := loadWebhookContract(t)
	at := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	types := registry.WebhookTypes()
	for _, eventType := range append(slices.Clone(types), "purchase") {
		t.Run(eventType, func(t *testing.T) {
			d, err := registry.SampleWebhook(7, "evt_1", eventType, "", at)
			require.NoError(t, err)
			require.Equal(t, eventType, d.Name)
			body, err := d.Body(t.Context())
			require.NoError(t, err)
			require.NoError(t, contract.validate(body), "%s", body)
		})
	}
	require.Equal(t, types, slices.Sorted(maps.Keys(contract.mapping)))
	selectable := slices.DeleteFunc(slices.Clone(systemevent.Actions), func(action string) bool {
		capability, known := systemevent.ForAction(action)
		require.True(t, known)
		return !capability.Allows(systemevent.UseWebhook, nil) && !slices.ContainsFunc(capability.ApplicableChannels(), func(channel channels.Channel) bool {
			return capability.Allows(systemevent.UseWebhook, []channels.Channel{channel})
		})
	})
	operational := contract.doc.Components.Schemas["WebhookOperationalAction"].Value.Enum
	for _, action := range operational {
		selectable = append(selectable, action.(string))
	}
	require.ElementsMatch(t, types, selectable, "every selectable action has a registered, conforming payload")
}

// The registry samples go through the same projection methods as live occurrences.
func TestRegisteredSystemProjectionsMatchTheirHistorySchema(t *testing.T) {
	at := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	doc, err := openapi3.NewLoader().LoadFromFile("../../../openapi/site.openapi.json")
	require.NoError(t, err)
	history := doc.Components.Schemas["SystemHistoryEvent"].Value
	for _, action := range systemevent.Actions {
		policy, known := systemevent.ForAction(action)
		require.True(t, known, action)
		for _, channel := range historyChannels(policy) {
			t.Run(action+"/"+string(channel), func(t *testing.T) {
				require.True(t, policy.Allows(systemevent.UseHistory, channelSelection(channel)))
				sample := registry.SampleEvent(7, action, channel, at)
				projection, ok := events.ProjectionOf(sample)
				require.True(t, ok, "the event must project into history")
				require.Equal(t, action, projection.Action)
				require.Equal(t, channel, systemevent.ChannelOf(action, projection.Properties["channel"]))
				variant := history.Discriminator.Mapping[action].Ref
				schema := doc.Components.Schemas[strings.TrimPrefix(variant, "#/components/schemas/")]
				require.NotNil(t, schema, "the projected action must have a variant")
				wire, err := json.Marshal(map[string]any{
					"action": action, "channel": lo.EmptyableToPtr(channel),
					"properties": lo.Ternary(len(projection.Properties) == 0, nil, projection.Properties),
				})
				require.NoError(t, err)
				var properties map[string]any
				require.NoError(t, json.Unmarshal(wire, &properties))
				require.NoError(t, schema.Value.VisitJSON(properties, openapi3.EnableFormatValidation()), "%s", wire)
				require.NoError(t, closed(schema.Value, properties, ""))
			})
		}
	}
}

func historyChannels(policy systemevent.Capability) []channels.Channel {
	applicable := policy.ApplicableChannels()
	return lo.Ternary(len(applicable) == 0, []channels.Channel{""}, applicable)
}

func channelSelection(channel channels.Channel) []channels.Channel {
	if channel == "" {
		return nil
	}
	return []channels.Channel{channel}
}

func TestMessageOutcomeWebhookSamplesUseTheSelectedChannel(t *testing.T) {
	contract := loadWebhookContract(t)
	at := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	for _, scenario := range []struct {
		channel     channels.Channel
		destination string
	}{
		{channel: "email", destination: events.SampleEmail},
		{channel: "sms", destination: events.SamplePhone},
		{channel: "telegram", destination: "123456789"},
	} {
		t.Run(string(scenario.channel), func(t *testing.T) {
			for _, action := range systemevent.MessageOutcomeActions {
				d, err := registry.SampleWebhook(7, "evt_1", action, scenario.channel, at)
				require.NoError(t, err)
				require.Equal(t, scenario.channel, d.Channel)
				body, err := d.Body(t.Context())
				require.NoError(t, err)
				require.NoError(t, contract.validate(body))
				var payload struct {
					Data struct {
						Channel        string `json:"channel"`
						Destination    string `json:"destination"`
						EnrollmentID   string `json:"enrollmentId"`
						AutomationStep struct {
							Version int    `json:"version"`
							StepID  string `json:"stepId"`
						} `json:"automationStep"`
					} `json:"data"`
				}
				require.NoError(t, json.Unmarshal(body, &payload))
				require.Equal(t, string(scenario.channel), payload.Data.Channel)
				require.Equal(t, scenario.destination, payload.Data.Destination)
				require.NotEmpty(t, payload.Data.EnrollmentID)
				require.Positive(t, payload.Data.AutomationStep.Version)
				require.NotEmpty(t, payload.Data.AutomationStep.StepID)
			}
		})
	}
}

func TestTelegramOptOutWebhookNamesTheScopeIndependentlyOfTheOrigin(t *testing.T) {
	contract := loadWebhookContract(t)
	at := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	for _, scenario := range []struct {
		source sendingsource.Source
		scope  string
	}{
		{source: sendingsource.Everything(), scope: `{"kind":"everything","automationId":null,"topicId":null}`},
		{source: sendingsource.Broadcasts(), scope: `{"kind":"broadcasts","automationId":null,"topicId":null}`},
		{source: sendingsource.Automation(42), scope: `{"kind":"automation","automationId":"42","topicId":null}`},
		{source: sendingsource.Topic(51), scope: `{"kind":"topic","automationId":null,"topicId":"51"}`},
	} {
		t.Run(scenario.source.String(), func(t *testing.T) {
			ev := &contactevents.TelegramUnsubscribed{
				WorkspaceID: 7, ContactID: events.SampleContactID, Email: events.SampleEmail,
				Destination: "123456789", AutomationID: 23, Scope: scenario.source.String(),
				Via: events.UnsubscribedByLink,
			}
			data, err := json.Marshal(ev)
			require.NoError(t, err)
			delivery, err := registry.WebhookDeliveryOf(events.Envelope{
				ID: "evt_1", Name: ev.EventName(), Version: ev.EventVersion(), WorkspaceID: ev.WorkspaceID,
				OccurredAt: at, RecordedAt: at, Data: data,
			})
			require.NoError(t, err)
			body, err := delivery.Body(t.Context())
			require.NoError(t, err)
			require.NoError(t, contract.validate(body), "%s", body)
			var payload struct {
				Data struct {
					Scope        json.RawMessage `json:"scope"`
					AutomationID string          `json:"automationId"`
				} `json:"data"`
			}
			require.NoError(t, json.Unmarshal(body, &payload))
			require.JSONEq(t, scenario.scope, string(payload.Data.Scope))
			require.Equal(t, "23", payload.Data.AutomationID)
		})
	}
}

// A delivery's payload carries its type, and the Workspace and Contact by their public ids.
func TestWebhookPayloadNamesItsTypeAndIDs(t *testing.T) {
	at := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	d, err := registry.SampleWebhook(7, "evt_1", "contact.created", "", at)
	require.NoError(t, err)
	body, err := d.Body(t.Context())
	require.NoError(t, err)
	require.JSONEq(t, `{
		"id": "evt_1", "type": "contact.created", "occurredAt": "2026-03-01T12:00:00Z",
		"workspaceId": "7", "subject": "person@example.com", "contactId": "1001",
		"changeSource": {"kind": "api_token", "apiTokenId": "6001"},
		"data": {"contactId": "1001", "email": "person@example.com", "createdVia": "api"}
	}`, string(body))
}

func TestContactFieldWebhookPreservesTheNewValueAndOmitsItOnClear(t *testing.T) {
	contract := loadWebhookContract(t)
	at := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	for _, scenario := range []struct {
		name, key, coreField string
		newValue             any
		want                 string
	}{
		{"false is still a set", "renewal_enabled", "", false, `{"contactId":"1001","email":null,"fieldKind":"custom","customFieldKey":"renewal_enabled","operation":"set","newValue":false}`},
		{"clear a core field", "", "city", nil, `{"contactId":"1001","email":null,"fieldKind":"core","coreField":"city","operation":"cleared"}`},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			ev := &contactevents.ContactFieldChanged{
				WorkspaceID: 7, ContactID: events.SampleContactID,
				Key: scenario.key, CoreField: scenario.coreField, Value: scenario.newValue,
			}
			data, err := json.Marshal(ev)
			require.NoError(t, err)
			delivery, err := registry.WebhookDeliveryOf(events.Envelope{
				ID: "evt_1", Name: ev.EventName(), Version: ev.EventVersion(), WorkspaceID: ev.WorkspaceID,
				OccurredAt: at, RecordedAt: at, Data: data,
			})
			require.NoError(t, err)
			body, err := delivery.Body(t.Context())
			require.NoError(t, err)
			require.NoError(t, contract.validate(body), "%s", body)
			var payload struct {
				Data json.RawMessage `json:"data"`
			}
			require.NoError(t, json.Unmarshal(body, &payload))
			require.JSONEq(t, scenario.want, string(payload.Data))
		})
	}
}
