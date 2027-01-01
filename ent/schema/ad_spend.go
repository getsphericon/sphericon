package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/shopspring/decimal"

	"github.com/getsphericon/sphericon/internal/vocabulary/adspendorigin"
)

// AdSpend is what one campaign spent on one day, as one origin gave it (ADR 0427). A row sent again
// replaces the one before in place, so it keeps its id. The campaign is named by its id at the ad
// platform, and by its exact name where the origin knows no id.
type AdSpend struct {
	ent.Schema
}

func (AdSpend) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "ad_spend"},
		entsql.WithUpsert(true),
		FeedRead{},
	}
}

func (AdSpend) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WrittenXIDMixin{}, WorkspaceMixin{Ref: "ad_spend"}}
}

func (AdSpend) Fields() []ent.Field {
	return []ent.Field{
		field.Enum("origin").
			GoType(adspendorigin.Origin("")).
			Immutable(),
		// The ad account, empty when the origin names none.
		field.String("account_id").Default("").Immutable(),
		// The campaign's id at the ad platform, empty when the origin gives only the name.
		field.String("campaign_id").Default(""),
		// The campaign's name, empty when the origin gives only the id.
		field.String("campaign_name").Default(""),
		// The day of the ad account, in the account's own time zone.
		adSpendDay("day"),
		// ISO 4217 code, in capitals.
		field.String("currency").NotEmpty(),
		// Exact, in the main unit of the currency (ADR 0405).
		field.Other("spend", decimal.Decimal{}).SchemaType(exactDecimal),
		// Null when the origin does not say: unknown is not zero.
		field.Int64("impressions").Optional().Nillable().NonNegative(),
		field.Int64("clicks").Optional().Nillable().NonNegative(),
		// The entry a manual row is a day of, null on a row of any other origin.
		field.Int64("ad_spend_entry_id").Optional().Nillable().Immutable(),
		// The Connection that last read the row, null on a row of any other origin. It outlives the Connection's
		// deletion, which keeps the Connection's row.
		field.Int64("connection_id").Optional().Nillable(),
		// Of a Connection's row: a read of a period brings each of its rows, so one of the period with another mark
		// is no longer reported.
		field.Time("read_at").Optional().Nillable().
			Annotations(Attribute("when the read that last brought the row began")),
		// The load of the file that gave the row last, null on a row of any other origin and on one of a file loaded
		// before the loads were kept.
		field.Int64("ad_spend_load_id").Optional().Nillable(),
		// Of a file's row: its load wrote over a row that was there, whose values are then gone.
		field.Bool("replaced_earlier").Default(false).
			Annotations(Attribute("what the load that last gave the row found, written with the row")),
	}
}

func (AdSpend) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("entry", AdSpendEntry.Type).
			Ref("rows").
			Field("ad_spend_entry_id").
			Immutable().
			Unique(),
		edge.From("connection", Connection.Type).
			Ref("ad_spend").
			Field("connection_id").
			Unique(),
		edge.From("load", AdSpendLoad.Type).
			Ref("rows").
			Field("ad_spend_load_id").
			Unique(),
	}
}

func (AdSpend) Indexes() []ent.Index {
	return []ent.Index{
		// The two names of a row: by the campaign's id, and by its name where there is no id.
		index.Fields("workspace_id", "origin", "account_id", "campaign_id", "day").
			Unique().
			Annotations(entsql.IndexWhere("campaign_id <> ''")).
			StorageKey("ad_spend_campaign_id_day"),
		index.Fields("workspace_id", "origin", "account_id", "campaign_name", "day").
			Unique().
			Annotations(entsql.IndexWhere("campaign_id = ''")).
			StorageKey("ad_spend_campaign_name_day"),
		// The list, and the spend of a period.
		index.Fields("workspace_id", "day", "id"),
		// The names of all the campaigns with the latest day of each, read by a loose scan (adspend.Report).
		index.Fields("workspace_id", "campaign_id", "campaign_name", "day").StorageKey("ad_spend_campaign_names"),
		// The entry foreign key's index: an entry's rows, and the cascade.
		index.Fields("workspace_id", "ad_spend_entry_id"),
		// The Connection foreign key's index.
		index.Fields("workspace_id", "connection_id"),
		// The load foreign key's index: how many rows of each load are still its own and how many of them replaced
		// earlier ones, counted from the index alone.
		index.Fields("workspace_id", "ad_spend_load_id", "replaced_earlier").
			Annotations(entsql.IndexWhere("ad_spend_load_id IS NOT NULL")).
			StorageKey("ad_spend_of_load"),
	}
}

// AdSpendEntry is what a Member entered by hand: what a campaign spent over a period (ADR 0427). The
// amount is kept as entered, and its even parts are the AdSpend rows of its days.
type AdSpendEntry struct {
	ent.Schema
}

func (AdSpendEntry) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "ad_spend_entries"},
		Audited{Action: "ad_spend_entry", NameField: "campaign_name"},
	}
}

func (AdSpendEntry) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "ad_spend_entries"}}
}

func (AdSpendEntry) Fields() []ent.Field {
	return []ent.Field{
		field.String("campaign_name").NotEmpty(),
		// The campaign's id at the ad platform, empty when the Member gave none.
		field.String("campaign_id").Default(""),
		adSpendDay("first_day"),
		// The last day of the period, which counts in it.
		adSpendDay("last_day"),
		// ISO 4217 code, in capitals.
		field.String("currency").NotEmpty(),
		// The whole amount of the period, exact, in the main unit of the currency (ADR 0405).
		field.Other("spend", decimal.Decimal{}).SchemaType(exactDecimal),
	}
}

func (AdSpendEntry) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("rows", AdSpend.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

// AdSpendLoad is one load of a file of ad spend (ADR 0427), by which its rows are undone at once. A row is of the
// load that gave it last, so a load may have fewer rows left than it gave. The file itself is not kept. A load that is
// undone is deleted with its rows, and the Audit log is its trace.
type AdSpendLoad struct {
	ent.Schema
}

func (AdSpendLoad) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "ad_spend_loads"}}
}

func (AdSpendLoad) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "ad_spend_loads"}}
}

func (AdSpendLoad) Fields() []ent.Field {
	return []ent.Field{
		// The Membership of the Member who loaded the file, null once they left the Workspace or deleted their User
		// (SET NULL). Their name is not copied: past that it is only in the Audit log (ADR 0050).
		field.Int64("membership_id").Optional().Nillable(),
		// How many rows the file gave.
		field.Int("row_count").Immutable(),
	}
}

func (AdSpendLoad) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("membership", Membership.Type).
			Ref("ad_spend_loads").
			Field("membership_id").
			Unique(),
		// The rows go by a delete of their own, which the hook of the Warehouse feed sees, and never by the key.
		edge.To("rows", AdSpend.Type).
			Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}

func (AdSpendLoad) Indexes() []ent.Index {
	return []ent.Index{
		// The Membership foreign key's index.
		index.Fields("workspace_id", "membership_id"),
	}
}

// calendarDay is the type of a day, held as midnight UTC of it.
var calendarDay = map[string]string{dialect.Postgres: "date"}

func adSpendDay(name string) ent.Field { return field.Time(name).SchemaType(calendarDay) }
