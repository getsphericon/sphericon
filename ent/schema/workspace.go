// Package schema holds the ent schemas: the tables, columns, constraints, indexes and mixins of the
// data model, from which ent, the scoped client and the migrations are generated.
package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/suspensionactor"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingdecision"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitorretention"
)

type Workspace struct {
	ent.Schema
}

func (Workspace) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "workspaces"},
		// Its settings are edited through the scope's own tenant edit (Scoped.EditWorkspaceAt), which
		// records them as workspace.update.
		Audited{Action: "workspace", NameField: NameColumn},
	}
}

func (Workspace) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, DiscardMixin{Restorable: true}, RevisionMixin{}}
}

func (Workspace) Fields() []ent.Field {
	return []ent.Field{
		// Free text, never empty while the Workspace lives (the handlers refuse an empty name);
		// the erasure job blanks it on the tombstone (ADR 0043), so the schema allows it.
		field.String(NameColumn),
		field.String("collect_key").
			NotEmpty().
			Unique().
			Sensitive().
			Annotations(UniqueOverAll{Reason: "a collect key names one Workspace for ever, and a discarded Workspace keeps it to be restored"}),
		// The verified address rule (ADR 0428): when true, marketing email goes only to a Verified
		// address. On in a new Workspace (workspaces.Module.CreateIn sets it, review rule 8); only a person
		// changes it, in the frontend. Turning it on verifies nobody.
		field.Bool("require_verified_address").
			Annotations(Attribute(reasonSetting)).
			Default(false),
		// The moment the upgrade that turned the rule on everywhere left it off here: a live On-site form
		// asked for an email and the confirmation email was not set up. The frontend asks for both while it
		// is set; NULL once a person sets the rule either way, and in a Workspace the upgrade did not meet.
		field.Time("verified_address_rule_held_back_at").
			Annotations(Attribute("the upgrade's mark for a notice, which the next edit of the rule clears")).
			Optional().
			Nillable(),
		// The Consent statement (ADR 0268): when an Owner or Admin stated that the people the Workspace
		// mails agreed to receive its marketing, and the User who did. Stated once and never
		// withdrawn, so the first moment and User are kept; NULL until then. The Workspace outlives the User
		// who stated it: the key sets the User null with theirs, and the moment stays.
		field.Time("consent_stated_at").
			Annotations(Latch()).
			Optional().
			Nillable(),
		field.Int64("consent_stated_by").
			Optional().
			Nillable(),
		// The confirmation email's settings (ADR 0013): the From, an address on a verified Sending
		// domain (checked when it is saved), which marks the email set up, its name, the subject,
		// the introductory paragraph, the Confirm button's label and the closing line. The rest of the
		// email is fixed by sphericon. Each NULL text reads as the Instance's default, the name, subject,
		// intro and closing line naming the Workspace, so a rename carries into them.
		field.String("confirmation_from_email").
			GoType(emailaddress.Address("")).
			Optional().
			Nillable().
			NotEmpty(),
		field.String("confirmation_from_name").
			Optional().
			Nillable().
			NotEmpty(),
		field.String("confirmation_subject").
			Optional().
			Nillable().
			NotEmpty(),
		field.String("confirmation_intro").
			Optional().
			Nillable().
			NotEmpty(),
		field.String("confirmation_button_label").
			Optional().
			Nillable().
			NotEmpty(),
		field.String("confirmation_closing").
			Optional().
			Nillable().
			NotEmpty(),
		// Structured Postal address (ADR 0156), absent as a whole.
		field.String("postal_country").Optional().Nillable().NotEmpty(),
		field.String("postal_line1").Optional().Nillable().NotEmpty(),
		field.String("postal_line2").Optional().Nillable().NotEmpty(),
		field.String("postal_line3").Optional().Nillable().NotEmpty(),
		field.String("postal_sublocality").Optional().Nillable().NotEmpty(),
		field.String("postal_locality").Optional().Nillable().NotEmpty(),
		field.String("postal_region").Optional().Nillable().NotEmpty(),
		field.String("postal_postal_code").Optional().Nillable().NotEmpty(),
		// Workspace suspension (ADR 0007): a reversible freeze of ALL outbound sending
		// for reputation protection. Set => every Outbound send returns a Hold. Login,
		// reads and /collect keep working. Attribution records who set it (the
		// automated abuse detector, actor "system", or a platform Staff member's id) and
		// why, so the owner sees the notice and can appeal.
		// An Edition's audit retention (ADR 0014, ADR 0022): it prunes the Audit entries older
		// than this many days. NULL keeps them forever. Core never reads it.
		field.Int("retention_days").
			Optional().
			Nillable().
			Positive(),
		// The Workspace time zone (ADR 0057): the IANA name the analytics reports count their days
		// in. NULL reads as UTC. The name is checked against the zone database by
		// internal/accounts, which the database cannot do.
		field.String("timezone").
			Optional().
			Nillable().
			NotEmpty(),
		// The Engagement tracking default (ADR 0120): whether a Destination with no Engagement
		// tracking consent recorded is tracked. `track` until an Owner or Admin changes it; the core
		// picks no default by law. The send path reads it at render and the recorder at every hit.
		// A turn to `dont_track` queues the withdrawal by the default, in the edit's transaction.
		field.Enum("engagement_tracking_default").
			GoType(trackingdecision.Decision("")).
			Annotations(Attribute("a setting its owner edits, on the Workspace's revision; the withdrawal a turn to dont_track " +
				"queues in the same transaction is idempotent and bound to the moment of the turn, so a repeated or reverted turn needs no compare-and-swap")),
		// The Reporting currency (ADR 0064): the ISO 4217 code every revenue figure is in. NULL until
		// an Owner or Admin chooses one; internal/accounts checks the code against the registry.
		// The Workspace’s choice of financial intake for overlapping store feeds.
		field.JSON("authoritative_order_feeds", []orderorigin.Rule{}).Optional(),
		field.String("reporting_currency").
			Optional().
			Nillable().
			NotEmpty(),
		// The Attribution window (ADR 0064) in whole days; its bounds are declared in the contract.
		field.Int("attribution_window_days").
			Positive(),
		// The Ad window (ADR 0427) in whole days, null until the Workspace sets one
		// (workspaces.AdWindowDays reads it); its bounds are declared in the contract.
		field.Int("ad_window_days").
			Optional().
			Nillable().
			Positive(),
		// How long a Visitor nobody identified is kept after it was last seen (ADR 0215), null until the
		// Workspace sets a period (workspaces.VisitorRetention reads it).
		field.Enum("visitor_retention").
			GoType(visitorretention.Period("")).
			Annotations(Attribute(reasonSetting)).
			Optional().
			Nillable(),
		// The Send cap (ADR 0067): the most messages the Workspace may send per rolling 24 hours,
		// across all its Integrations, as a Staff member set it. NULL: no Send cap. It applies only
		// on an Instance that has Send caps (the send path is built with them); elsewhere a stored
		// value is ignored. Its bounds are declared in the contract.
		field.Int("send_cap").
			Optional().
			Nillable().
			Positive(),
		// Domain join (ADR 0051): whether Users who prove an address on one of the Workspace's
		// verified Join domains become its members. Off until an Owner switches it on.
		field.Bool("domain_join_enabled").
			Annotations(Attribute(reasonSetting)).
			Default(false),
		// The Membership that turned Domain join on last (ADR 0317), and whether it asked to be told
		// of each person who joins by domain ("Tell me when someone joins", ticked by default). Both
		// are written with the switch, so a Workspace that never had it on holds false. The Membership is cleared when that member leaves, so nobody
		// is told after that.
		field.Int64("domain_join_opener_id").
			Optional().
			Nillable(),
		field.Bool("domain_join_notify").
			Annotations(Attribute(reasonSetting)).
			Default(false),
		// Require a site grant before tracking when the site has reported no choice (ADR 0296).
		field.Bool("require_tracker_consent").
			Annotations(Attribute(reasonSetting)).
			Default(false),
		// Link identity tokens (ADR 0160): whether the click of a tracked link adds the recipient's
		// token to a destination on one of link_identity_hosts. Off until an Owner or Admin turns it
		// on, which needs a host listed.
		field.Bool("link_identity_enabled").
			Annotations(Attribute(reasonSetting)).
			Default(false),
		// The hostnames of the Workspace's own sites, where its tracker runs: each normalized as a
		// Sending domain is (domainname), matched exactly, so a subdomain is listed on its own.
		field.Strings("link_identity_hosts").
			Default([]string{}).
			Annotations(entsql.Default("[]")),
		// The hostnames of payment and sign-in pages a person comes back from, and of other sites of the
		// Workspace, which are never a Source (ADR 0425), beside the built-in ones and link_identity_hosts:
		// each normalized as a Sending domain is (domainname), and each standing for its subdomains.
		field.Strings("excluded_referrers").
			Default([]string{}).
			Annotations(entsql.Default("[]")),
		// Two-factor requirement (ADRs 0020 and 0281): when the requirement started;
		// NULL while off. Each member's grace ends accounts.GracePeriod after the
		// later of this and their Membership's creation.
		field.Time("second_factor_required_at").
			Annotations(Attribute(reasonSetting)).
			Optional().
			Nillable(),
		// The policy locks on first arming of marketing email on a saas Instance (ADR 0281).
		field.Time("marketing_email_armed_at").
			Annotations(Latch()).
			Optional().
			Nillable(),
		// Workspace deletion (ADR 0043): discarded_at (DiscardMixin) starts the 30-day window, in
		// which the Workspace is frozen, hidden and restorable; erased_at is set when the erasure
		// job has removed its data and left the row as a tombstone. Both NULL for a live Workspace.
		field.Time("erased_at").
			Annotations(Machine()).
			Optional().
			Nillable(),
		field.Time("suspended_at").
			Annotations(Machine()).
			Optional().
			Nillable(),
		// Who set it: the structured actor of ADR 0026. The kind is system (the automated
		// abuse detector), cli (a command run on the server) or staff; only a staff member has an
		// id (the real staff identity, never shown to the customer).
		field.Enum("suspended_by_kind").
			GoType(suspensionactor.Kind("")).
			Optional().
			Nillable(),
		field.String("suspended_by_id").
			Optional().
			Nillable().
			Annotations(NoKey{
				Reason: "snapshot of the Staff member who suspended: the Staff member table is not part of the Workspace's data, and the id must survive the member's removal",
			}),
		field.String("suspension_reason").
			Optional().
			Nillable(),
		// When a Staff member last lifted a suspension (ADR 0026): the abuse detector counts
		// only Events after it, so a cleared sender is not frozen again for old data.
		field.Time("cleared_at").
			Annotations(Attribute(reasonHistory)).
			Optional().
			Nillable(),
		// Set and cleared only by a Staff member: an exempt Workspace is neither warned nor
		// frozen by the abuse detector (it can still be suspended by hand).
		field.Bool("abuse_exempt").
			Annotations(Attribute(reasonSetting)).
			Default(false),
		// The Organization the Workspace belongs to (ADR 0411). Nullable for one release (ADR 0368):
		// the release before this one does not fill it. No Workspace is created without one here, and
		// organizations.Module.PlaceWorkspaces gives one to those that have none.
		field.Int64("organization_id").
			Optional().
			Nillable(),
	}
}

func (Workspace) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("organization", Organization.Type).
			Ref("workspaces").
			Field("organization_id").
			Unique(),
		edge.To("contacts", Contact.Type),
		edge.To("custom_fields", CustomField.Type),
		edge.To("tags", Tag.Type),
		edge.To("contact_tags", ContactTag.Type),
		edge.To("contact_dates", ContactDate.Type),
		edge.To("contact_sources", ContactSource.Type),
		edge.To("segments", Segment.Type),
		edge.To("segment_authors", SegmentAuthor.Type),
		edge.To("segment_versions", SegmentVersion.Type),
		edge.To("segment_erasures", SegmentErasure.Type),
		edge.To("segment_erasure_candidates", SegmentErasureCandidate.Type),
		edge.To("topics", Topic.Type),
		edge.To("workspace_results", WorkspaceResult.Type),
		edge.To("result_recounts", ResultRecount.Type),
		edge.To("result_credits", ResultCredit.Type),
		edge.To("events", Event.Type),
		edge.To("tracking_attempts", TrackingAttempt.Type),
		edge.To("event_journal_entries", EventJournalEntry.Type).Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("orders", Order.Type),
		edge.To("order_movements", OrderMovement.Type),
		edge.To("order_facts", OrderFact.Type),
		edge.To("order_fact_identities", OrderFactIdentity.Type),
		edge.To("order_reports", OrderReport.Type),
		edge.To("deal_turns", DealTurn.Type),
		edge.To("connection_subscribers", ConnectionSubscriber.Type),
		edge.To("held_order_events", HeldOrderEvent.Type),
		edge.To("visitors", Visitor.Type),
		edge.To("bindings", Binding.Type),
		edge.To("start_tokens", StartToken.Type),
		edge.To("download_links", DownloadLink.Type),
		edge.To("api_tokens", APIToken.Type),
		edge.To("idempotency_keys", IdempotencyKey.Type),
		edge.To("oauth_codes", OAuthCode.Type),
		edge.To("integrations", Integration.Type),
		edge.To("connections", Connection.Type),
		edge.To("business_event_deliveries", BusinessEventDelivery.Type),
		edge.To("provider_oauth_attempts", ProviderOAuthAttempt.Type),
		edge.To("test_send_receipts", TestSendReceipt.Type),
		edge.To("sending_domains", SendingDomain.Type),
		edge.To("join_domains", JoinDomain.Type),
		edge.To("domain_join_opener", Membership.Type).
			Field("domain_join_opener_id").
			Unique().
			Annotations(entsql.OnDelete(entsql.SetNull)),
		edge.To("tracking_domains", TrackingDomain.Type),
		edge.To("event_sources", EventSource.Type),
		edge.To("event_source_inputs", EventSourceInput.Type),
		edge.To("event_source_keys", EventSourceKey.Type),
		edge.To("integration_key_rotations", IntegrationKeyRotation.Type),
		edge.To("event_source_identifies", EventSourceIdentify.Type),
		edge.To("known_hosts", KnownHost.Type),
		edge.To("connection_limiters", ConnectionLimiter.Type),
		edge.To("integration_limiters", IntegrationLimiter.Type),
		edge.To("send_cap_limiters", SendCapLimiter.Type),
		edge.To("holds", Hold.Type),
		edge.To("frequency_caps", FrequencyCap.Type),
		edge.To("control_group_periods", ControlGroupPeriod.Type),
		edge.To("template_holds", TemplateHold.Type),
		edge.To("frequency_counts", FrequencyCount.Type),
		edge.To("contact_imports", ContactImport.Type),
		edge.To("contact_import_chunks", ContactImportChunk.Type),
		edge.To("contact_import_report_rows", ContactImportReportRow.Type),
		edge.To("images", Image.Type),
		edge.To("sending_windows", SendingWindow.Type),
		edge.To("broadcasts", Broadcast.Type),
		edge.To("broadcast_authors", BroadcastAuthor.Type),
		edge.To("broadcast_variants", BroadcastVariant.Type),
		edge.To("automation_authors", AutomationAuthor.Type),
		edge.To("rule_authors", RuleAuthor.Type),
		edge.To("onsite_form_authors", OnsiteFormAuthor.Type),
		edge.To("broadcast_recipients", BroadcastRecipient.Type),
		edge.To("automation_skipped_entries", AutomationSkippedEntry.Type),
		edge.To("notifies", Notify.Type),
		edge.To("automation_occurrence_cursors", AutomationOccurrenceCursor.Type),

		edge.To("email_templates", EmailTemplate.Type),
		edge.To("email_template_authors", EmailTemplateAuthor.Type),
		edge.To("email_template_transactional_uses", EmailTemplateTransactionalUse.Type),
		edge.To("brand_kits", BrandKit.Type),
		edge.To("identity_secrets", IdentitySecret.Type),
		edge.To("join_links", JoinLink.Type),
		edge.To("automations", Automation.Type),
		edge.To("automation_versions", AutomationVersion.Type),
		edge.To("automation_runs", AutomationRun.Type),
		edge.To("automation_step_records", AutomationStepRecord.Type),
		edge.To("rules", Rule.Type),
		edge.To("rule_versions", RuleVersion.Type),
		edge.To(broadcastSeriesEdge, BroadcastSeries.Type),
		edge.To("broadcast_series_versions", BroadcastSeriesVersion.Type),
		edge.To("broadcast_series_authors", BroadcastSeriesAuthor.Type),
		edge.To("broadcast_series_cursors", BroadcastSeriesCursor.Type),
		edge.To("broadcast_series_occurrences", BroadcastSeriesOccurrence.Type),
		edge.To("broadcast_series_seen_items", BroadcastSeriesSeenItem.Type),
		edge.To("onsite_forms", OnsiteForm.Type),
		edge.To("onsite_form_versions", OnsiteFormVersion.Type),
		edge.To("onsite_form_daily_figures", OnsiteFormDailyFigures.Type),
		edge.To("onsite_form_daily_step_figures", OnsiteFormDailyStepFigures.Type),
		edge.To("rule_version_triggers", RuleVersionTrigger.Type),
		edge.To("rule_firings", RuleFiring.Type),
		edge.To("attention_items", AttentionItem.Type).Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("attention_baselines", AttentionBaseline.Type).Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("webhook_endpoints", WebhookEndpoint.Type),
		edge.To("suppressions", Suppression.Type),
		edge.To("unsubscribes", Unsubscribe.Type),
		edge.To("confirmations", Confirmation.Type),
		edge.To("consent_stamps", ConsentStamp.Type),
		edge.To("whatsapp_user_keys", WhatsAppUserKey.Type),
		edge.To("engagement_tracking_consents", EngagementTrackingConsent.Type),
		edge.To("outbound_messages", OutboundMessage.Type),
		edge.To("tracked_links", TrackedLink.Type),
		edge.To("captured_messages", CapturedMessage.Type),
		edge.To("memberships", Membership.Type),
		edge.To("invitation_workspaces", InvitationWorkspace.Type),
		edge.To("audit_entries", AuditEntry.Type),
		edge.To("usages", Usage.Type),
		edge.To("integration_provider_states", IntegrationProviderState.Type),
		edge.To("connection_provider_states", ConnectionProviderState.Type),
		edge.To("connection_system_states", ConnectionSystemState.Type),
		edge.To("connection_import_streams", ConnectionImportStream.Type),
		edge.To("connection_sync_runs", ConnectionSyncRun.Type),
		edge.To("connection_topic_subscriptions", ConnectionTopicSubscription.Type),
		edge.To("ad_audiences", AdAudience.Type),
		edge.To("ad_spend", AdSpend.Type),
		edge.To("ad_spend_entries", AdSpendEntry.Type),
		edge.To("ad_spend_loads", AdSpendLoad.Type),
		edge.To("ad_spend_readings", AdSpendReading.Type),
		edge.To("warehouse_feeds", WarehouseFeed.Type),
		edge.To("warehouse_feed_tables", WarehouseFeedTable.Type),
		edge.To("sending_domain_envelopes", SendingDomainEnvelope.Type),
		edge.To("webhook_attempts", WebhookAttempt.Type),
		edge.To("webhook_deliveries", WebhookDelivery.Type),
		edge.To("webhook_endpoint_healths", WebhookEndpointHealth.Type),
		edge.To("webhook_endpoint_excluded_tokens", WebhookEndpointExcludedToken.Type),
		edge.To("standing", WorkspaceStanding.Type).Unique(),
		// The statement is a fact that outlives the User who made it.
		edge.To("consent_stater", User.Type).
			Field("consent_stated_by").
			Unique().
			Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

func (Workspace) Indexes() []ent.Index {
	return []ent.Index{
		// Backs the key to the User who stated the Consent statement.
		index.Fields("consent_stated_by"),
		// Backs the key to the Membership that turned Domain join on (ADR 0317).
		index.Fields("domain_join_opener_id"),
		// Lists the Workspaces of an Organization, and finds those that have none.
		index.Fields("organization_id"),
	}
}
