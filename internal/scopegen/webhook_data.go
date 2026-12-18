package scopegen

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Keep webhook-only wire shapes below the API surfaces in their owning event
// packages. The surface's ogen client does not generate unreferenced schemas.
var sendingWebhookData = webhookDataTable("sendingevents", []string{
	"EmailDeliveryWebhookData", "EmailEngagementWebhookData", "MessageClickWebhookData", "MessageDeliveryWebhookData",
	"MessageOutcomeWebhookData", "WebhookAutomationStep",
}, []string{
	`"time"`,
	`"github.com/getsphericon/sphericon/internal/vocabulary/channels"`,
	`"github.com/getsphericon/sphericon/internal/vocabulary/messagesurface"`,
	`"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"`,
	`"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"`,
})

var contactWebhookData = webhookDataTable("contactevents", []string{"SuppressionWebhookData"}, []string{
	`"github.com/getsphericon/sphericon/internal/vocabulary/channels"`,
})

var orchestrationWebhookData = webhookDataTable("orchestrationevents", []string{
	"EnrollmentWebhookData", "EnrollmentCompletedWebhookData", "EnrollmentGoalWebhookData",
	"EnrollmentExitWebhookData", "EnrollmentFailedWebhookData",
}, []string{
	`"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"`,
})

func webhookDataTable(owner string, models, imports []string) Table {
	return Table{
		Spec: externalSpec, Out: "internal/infra/events/" + owner + "/webhook_data_gen.go",
		Package: owner, Imports: imports,
		Decls: func(doc Document) (string, error) {
			var input struct {
				Components struct {
					Schemas webhookSchemas `json:"schemas"`
				} `json:"components"`
			}
			if err := json.Unmarshal(doc.Raw, &input); err != nil {
				return "", err
			}
			schemas := input.Components.Schemas
			var out strings.Builder
			for _, name := range models {
				if err := schemas.render(&out, name); err != nil {
					return "", err
				}
			}
			return out.String(), nil
		},
	}
}

type webhookSchemas map[string]webhookSchema

type webhookSchema struct {
	Type       string                   `json:"type"`
	Format     string                   `json:"format"`
	Ref        string                   `json:"$ref"`
	AnyOf      []webhookSchema          `json:"anyOf"`
	Required   []string                 `json:"required"`
	Properties map[string]webhookSchema `json:"properties"`
}

func (schemas webhookSchemas) render(out *strings.Builder, name string) error {
	schema := schemas[name]
	if schema.Type != "object" || len(schema.Properties) == 0 {
		return fmt.Errorf("%s: expected a webhook data object", name)
	}
	fmt.Fprintf(out, "type %s struct {\n", webhookTypeName(name))
	for _, key := range slices.Sorted(maps.Keys(schema.Properties)) {
		kind, err := schemas.wireType(schema.Properties[key])
		if err != nil {
			return fmt.Errorf("%s.%s: %w", name, key, err)
		}
		tag := key
		if !slices.Contains(schema.Required, key) {
			if !strings.HasPrefix(kind, "*") {
				kind = "*" + kind
			}
			tag += ",omitempty"
		}
		fmt.Fprintf(out, "%s %s `json:%q`\n", goName(key), kind, tag)
	}
	out.WriteString("}\n\n")
	return nil
}

func webhookTypeName(name string) string {
	return strings.ToLower(name[:1]) + name[1:]
}

func (schemas webhookSchemas) wireType(field webhookSchema) (string, error) {
	if field.Ref != "" {
		name := strings.TrimPrefix(field.Ref, "#/components/schemas/")
		switch name {
		case "ChannelStateChannel", "MessageDeliveryChannel", "SuppressionChannel":
			return "channels.Channel", nil
		case "SendingSourceKind":
			return "sendingsource.Kind", nil
		case "StepId":
			return "automationstep.ID", nil
		case "BounceKind":
			return "systemevent.BounceKind", nil
		case "MessageSurface":
			return "messagesurface.Surface", nil
		}
		ref, ok := schemas[name]
		if !ok {
			return "", fmt.Errorf("missing referenced schema %s", name)
		}
		if ref.Type == "object" {
			return webhookTypeName(name), nil
		}
		return schemas.wireType(ref)
	}
	if len(field.AnyOf) == 2 {
		arms := slices.DeleteFunc(slices.Clone(field.AnyOf), func(arm webhookSchema) bool { return arm.Type == "null" })
		if len(arms) == 1 {
			kind, err := schemas.wireType(arms[0])
			return "*" + kind, err
		}
	}
	switch field.Type {
	case "boolean":
		return "bool", nil
	case "integer":
		switch field.Format {
		case "int32", "int64":
			return field.Format, nil
		}
	case "string":
		if field.Format == "date-time" {
			return "time.Time", nil
		}
		return "string", nil
	}
	return "", fmt.Errorf("unsupported webhook field schema %q/%q", field.Type, field.Format)
}
