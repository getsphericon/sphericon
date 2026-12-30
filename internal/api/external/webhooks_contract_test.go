package external_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type contractSchema struct {
	Ref         string                    `json:"$ref"`
	Description string                    `json:"description"`
	Enum        []string                  `json:"enum"`
	Type        string                    `json:"type"`
	OpenEnum    string                    `json:"x-open-enum"`
	OneOf       []contractSchema          `json:"oneOf"`
	AnyOf       []contractSchema          `json:"anyOf"`
	Properties  map[string]contractSchema `json:"properties"`
	Required    []string                  `json:"required"`
}

type webhookContract struct {
	Webhooks map[string]struct {
		Post struct {
			RequestBody struct {
				Content map[string]struct {
					Schema contractSchema `json:"schema"`
				} `json:"content"`
			} `json:"requestBody"`
		} `json:"post"`
	} `json:"webhooks"`
	Components struct {
		Schemas map[string]contractSchema `json:"schemas"`
	} `json:"components"`
}

func readWebhookContract(t *testing.T) webhookContract {
	t.Helper()
	raw, err := os.ReadFile("../../../openapi/external.openapi.json")
	require.NoError(t, err)
	var spec webhookContract
	require.NoError(t, json.Unmarshal(raw, &spec))
	return spec
}

// A generated SDK has types for what a Webhook endpoint receives (ADR 0345): the contract's
// `webhooks` object holds one entry per member of the WebhookEvent union, posting that member.
func TestExternalContractHasAWebhookPerEventType(t *testing.T) {
	spec := readWebhookContract(t)
	members := spec.Components.Schemas["WebhookEvent"].OneOf
	require.NotEmpty(t, members)

	posted := map[string]string{}
	postedRefs := make([]string, 0, len(spec.Webhooks))
	for name, hook := range spec.Webhooks {
		schema := hook.Post.RequestBody.Content["application/json"].Schema
		posted[schema.Ref] = name
		postedRefs = append(postedRefs, schema.Ref)
	}
	memberRefs := make([]string, 0, len(members))
	for _, m := range members {
		memberRefs = append(memberRefs, m.Ref)
	}
	assert.ElementsMatch(t, memberRefs, postedRefs, "one webhook per union member, posting it")

	// Each event type names its entry; a customer's own action, which has no fixed type, is `customer`.
	for ref, name := range posted {
		member := spec.Components.Schemas[strings.TrimPrefix(ref, "#/components/schemas/")]
		assert.Equal(t, eventName(member), name)
	}
}

func eventName(member contractSchema) string {
	if types := member.Properties["type"].Enum; len(types) == 1 {
		return types[0]
	}
	return "customer"
}

// The Needs attention kind is an open enum: a plain string that names the enum of the kinds known
// today, so a client accepts a kind it does not know and a new kind breaks no SDK (ADR 0345).
func TestExternalContractAttentionKindIsAnOpenEnum(t *testing.T) {
	spec := readWebhookContract(t)
	kind := spec.Components.Schemas["AttentionWebhookData"].Properties["kind"]
	assert.Equal(t, "string", kind.Type)
	assert.Empty(t, kind.Enum, "a closed enum would reject a kind a later release adds")
	assert.Equal(t, "AttentionWebhookKind", kind.OpenEnum)
	assert.NotEmpty(t, spec.Components.Schemas["AttentionWebhookKind"].Enum, "the known kinds stay listed")
}
