package schema

import (
	"encoding/json"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/telegram"
	"github.com/getsphericon/sphericon/internal/vocabulary/whatsappmessage"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocks"
)

// BroadcastVariant is one content of a Broadcast (ADR 0152, GLOSSARY: Variant): a Message content of
// the Broadcast's Channel, exactly that Channel's columns set, and on email its own From name. A
// Broadcast's content is its Variants, ordered by position; it has one until it is a Split test. The
// From address, the Integration, the audience and the send time are the Broadcast's and never vary.
// Its content is Authored through the Broadcast, and an edit of it is guarded by the Broadcast's
// revision: it has none of its own.
type BroadcastVariant struct {
	ent.Schema
}

func (BroadcastVariant) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "broadcast_variants"},
		AuthoredThrough{Edge: "broadcast"},
	}
}

func (BroadcastVariant) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "broadcast_variants"}}
}

func (BroadcastVariant) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("broadcast_id").
			Immutable(),
		// The Variant's place among its Broadcast's, from 0.
		field.Int("position").
			NonNegative().
			Immutable(),
		// When the Variant was picked as the Winner of its Broadcast's Split test (ADR 0152), unset
		// on every other. A pick is final, and a Broadcast has at most one.
		field.Time("won_at").
			Annotations(Latch()).
			Optional().
			Nillable(),
		// Email's content: set on an email Broadcast's Variant, unset on any other.
		field.String("subject").
			Annotations(Authored{}).
			Optional().
			Nillable(),
		// The line an inbox shows after the subject, rendered into body as its preheader (ADR 0218).
		field.String("preview_text").
			Annotations(Authored{}).
			Optional().
			Nillable(),
		// The message's style (ADR 0218), copied from the Brand kit when the Broadcast is made.
		field.JSON("style", &emailblocks.Style{}).
			Annotations(Authored{}).
			Optional(),
		field.String("from_name").
			Annotations(Authored{}).
			Optional().
			Nillable(),
		// Email-ready HTML with Liquid merge tags: the render of doc, style and preview_text, made in
		// the save that writes them (ADR 0218); empty while doc is unset.
		field.String("body").
			Annotations(Authored{}).
			Optional().
			Nillable(),
		// The message's document of Email blocks, BlockNote's Block[] (ADR 0218); unset while nothing
		// is written.
		field.JSON("doc", json.RawMessage{}).
			Annotations(Authored{}).
			Optional(),
		// Telegram's content, the same Message content as a Telegram step (ADR 0078), set on a
		// Telegram Broadcast's Variant and unset on any other: the text in Telegram's HTML subset with
		// Liquid merge tags, an optional image (the text is then its caption), the link buttons,
		// whether a link unfolds a preview and the label of an optional unsubscribe button. An SMS
		// Variant's content is the text alone: plain, with Liquid merge tags.
		field.String("text").
			Annotations(Authored{}).
			Optional().
			Nillable(),
		field.String("image_url").
			Annotations(Authored{}).
			Optional().
			Nillable(),
		field.JSON("buttons", []telegram.Button{}).
			Annotations(Authored{}).
			Optional(),
		// Only a Telegram Broadcast reads it; any other stores it on.
		field.Bool("link_preview").
			Annotations(Authored{}).
			Annotations(Attribute(reasonSetting)),
		field.String("unsubscribe_button").
			Annotations(Authored{}).
			Optional().
			Nillable(),
		// Whether the links of an SMS text go out as short tracked links (ADR 0083). Only an SMS
		// Broadcast reads it; any other stores it on.
		field.Bool("link_tracking").
			Annotations(Authored{}).
			Annotations(Attribute(reasonSetting)),
		// WhatsApp's content (ADR 0078): the template Meta keeps and the values it takes. Set on a
		// WhatsApp Broadcast's Variant once a template is chosen, unset on any other.
		field.JSON("whatsapp_content", &whatsappmessage.Content{}).
			Annotations(Authored{}).
			Optional(),
	}
}

func (BroadcastVariant) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("recipients", BroadcastRecipient.Type).
			Ref("variant"),
		edge.From("broadcast", Broadcast.Type).
			Ref("variants").
			Field("broadcast_id").
			Required().
			Immutable().
			Unique(),
	}
}

func (BroadcastVariant) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "broadcast_id", "position").
			Unique().
			StorageKey("broadcast_variants_workspace_id_broadcast_id_position"),
	}
}
