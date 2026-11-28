package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// AuditEntry is one row of a Workspace's append-only Audit log (GLOSSARY, ADR 0022).
// It is an Enterprise feature (ee/LICENSE): only the ee/audit subscriber writes it, and
// only the ee/audit reader reads it. ent keeps one schema package per graph, so the
// table is declared here next to the others and migrated by the same flow; the
// license gate lives in ee/, not in the schema. No code path updates or deletes a row
// but ee/usecase/auditlogretention: its prune (ADR 0014) is the only remover, and it clears an
// entry's ip and user_agent once they are older than the client window.
type AuditEntry struct {
	ent.Schema
}

func (AuditEntry) Annotations() []schema.Annotation {
	a := TableWithEnumChecks("audit_entries", AuditEntry{}.Fields())
	a.Checks["audit_entries_credential_check"] = credentialCheck
	return []schema.Annotation{a}
}

// credentialColumns are the columns each credential kind of an entry keeps: a token its id and
// name, a Connection also its client's name and, when it has one, its host. A session keeps none.
var credentialColumns = []variant{
	{value: "session"},
	{value: "personal_token", required: []string{"credential_token_id", "credential_token_name"}},
	{value: "connection", required: []string{"credential_token_id", "credential_token_name", "credential_client_name"}, optional: []string{"credential_client_host"}},
	{value: "api_token", required: []string{"credential_token_id", "credential_token_name"}},
}

// credentialCheck holds an entry with no credential to none of the credential columns, and one with
// a credential to the columns of its kind.
var credentialCheck = "(credential_kind IS NULL AND credential_token_id IS NULL AND credential_token_name IS NULL" +
	" AND credential_client_name IS NULL AND credential_client_host IS NULL) OR (credential_kind IS NOT NULL AND (" +
	variantCheck("credential_kind", credentialColumns) + "))"

func (AuditEntry) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "audit_entries"}}
}

func (AuditEntry) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			StorageKey("id").
			Immutable(),
		// The bus envelope id: the dedupe key that makes at-least-once redelivery
		// write the entry once.
		field.String("entry_key").
			NotEmpty().
			Immutable(),
		field.Time("occurred_at").
			Annotations(Attribute(reasonHistory)).
			Immutable(),
		// Who acted; the generated scoped client names these kinds (ent.ActorUser and the rest).
		// The `ingest` actor of a scope built from a secret is never recorded, so it is no value.
		field.Enum("actor_kind").
			Values("user", "api_token", "staff", "service", "system").
			Immutable(),
		field.String("actor_id").
			Optional().
			Nillable().
			Immutable().
			Annotations(ScopedRef{
				Unchecked: true,
				Reason:    "snapshot of the actor's id: the entry outlives the User, token or Staff member that acted, and the id is a string whose table depends on actor_kind",
			}),
		// Snapshot of the actor's display name (a User's name), so the entry stays
		// readable after the actor is gone.
		field.String("actor_name").
			Optional().
			Nillable().
			Immutable(),
		// The credential the actor acted with (ADR 0132), so the log tells an agent from a person
		// without parsing a name: the User's own session, a Personal token or a Connection of theirs
		// (actor_kind user), or the Workspace's API token. Absent for the system, Staff, a Service
		// credential and a job acting for a User; credentialColumns says which columns each kind owns.
		field.Enum("credential_kind").
			Values("session", "personal_token", "connection", "api_token").
			Optional().
			Nillable().
			Immutable(),
		// The token's public id: the Personal token, the Connection or the Workspace's API token.
		field.String("credential_token_id").
			Optional().
			Nillable().
			Immutable().
			Annotations(ScopedRef{
				Unchecked: true,
				Reason:    "snapshot of the token's id: the entry outlives the token that acted, and the id is the token's public id",
			}),
		// Snapshot of the token's name.
		field.String("credential_token_name").
			Optional().
			Nillable().
			Immutable(),
		// A Connection's client, as it declared itself when the entry was written (untrusted text):
		// its name, and the host of its client id when that id is the URL of a Client ID Metadata
		// Document; a dynamically registered client has no host.
		field.String("credential_client_name").
			Optional().
			Nillable().
			Immutable(),
		field.String("credential_client_host").
			Optional().
			Nillable().
			Immutable(),
		// <entity>.<verb>, e.g. membership.update.
		field.String("action").
			NotEmpty().
			Immutable(),
		field.String("target_type").
			NotEmpty().
			Immutable(),
		field.String("target_id").
			Optional().
			Nillable().
			Immutable().
			Annotations(ScopedRef{
				Unchecked: true,
				Reason:    "snapshot of the target's id: the entry outlives the row it reports, and the id is a string whose table depends on target_type",
			}),
		// Snapshot of the target's name; absent for a Contact (personal data).
		field.String("target_name").
			Optional().
			Nillable().
			Immutable(),
		// Before/after of the changed fields; sensitive fields appear as changed only.
		field.JSON("diff", map[string]any{}).
			Optional().
			Immutable(),
		field.String("request_id").
			Optional().
			Nillable().
			Immutable(),
		// The client's address and user agent are kept for the client window
		// (auditlogretention.ClientWindow) and then cleared, the one change an entry takes
		// (ADR 0050): they identify a person, and the entry answers who changed what without them.
		field.String("ip").
			Optional().
			Nillable(),
		field.String("user_agent").
			Optional().
			Nillable(),
	}
}

func (AuditEntry) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "entry_key").Unique().StorageKey("audit_entries_workspace_id_entry_key"),
		index.Fields("workspace_id", "id"),
		// Backs the Audit Export stream (ADR 0045): the keyset page over (updated_at, id).
		index.Fields("workspace_id", "updated_at", "id"),
		// Backs the clearing of the client details past the client window: only the entries that
		// still hold them.
		index.Fields("workspace_id", "occurred_at").
			StorageKey("audit_entries_workspace_id_occurred_at_client").
			Annotations(entsql.IndexWhere("ip IS NOT NULL OR user_agent IS NOT NULL")),
	}
}
