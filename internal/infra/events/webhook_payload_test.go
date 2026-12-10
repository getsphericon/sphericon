package events_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/stretchr/testify/require"

	sphericon "github.com/getsphericon/sphericon"
	"github.com/getsphericon/sphericon/internal/infra/events"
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
	doc, err := openapi3.NewLoader().LoadFromData(sphericon.ExternalOpenAPI)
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
	require.NoError(t, json.Unmarshal(sphericon.ExternalOpenAPI, &raw))
	d := raw.Components.Schemas.WebhookEvent.Discriminator
	require.Equal(t, "type", d.PropertyName)
	return webhookContract{doc: doc, mapping: d.Mapping, fallback: d.DefaultMapping}
}

// validate checks body against the variant of its type, closed: beyond the schema's own types and
// required keys, a key the schema does not declare and a declared key that is missing both fail.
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

// closed reports a key of value that s does not declare, or one it declares that value lacks, at
// any depth; a JSON object open by its schema (additionalProperties) is not walked.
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
		for key := range s.Properties {
			if _, present := v[key]; !present {
				return fmt.Errorf("%s/%s is missing", at, key)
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
	types := events.WebhookTypes()
	for _, eventType := range append(slices.Clone(types), "purchase") {
		t.Run(eventType, func(t *testing.T) {
			d, err := events.SampleWebhook(7, "evt_1", eventType, at)
			require.NoError(t, err)
			require.Equal(t, eventType, d.Name)
			body, err := d.Body(t.Context())
			require.NoError(t, err)
			require.NoError(t, contract.validate(body), "%s", body)
		})
	}
	mapped := slices.Sorted(func(yield func(string) bool) {
		for name := range contract.mapping {
			if !yield(name) {
				return
			}
		}
	})
	require.Equal(t, types, mapped)
}

// A delivery's payload carries its type, and the Workspace and Contact by their public ids.
func TestWebhookPayloadNamesItsTypeAndIDs(t *testing.T) {
	at := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	d, err := events.SampleWebhook(7, "evt_1", "contact.created", at)
	require.NoError(t, err)
	body, err := d.Body(t.Context())
	require.NoError(t, err)
	require.JSONEq(t, `{
		"id": "evt_1", "type": "contact.created", "occurredAt": "2026-03-01T12:00:00Z",
		"workspaceId": "7", "subject": "person@example.com", "contactId": "1001",
		"data": {"contactId": "1001", "email": "person@example.com"}
	}`, string(body))
}
