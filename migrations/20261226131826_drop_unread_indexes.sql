-- +goose NO TRANSACTION
-- +goose Up
-- The indexes that replace another are built first, so no read is without one, and no build or drop
-- blocks a write. A run that stopped half way is run again from the top: a build first drops what is
-- left of itself, an invalid index included.
-- create index "analyticsremoval_written_xid_id" to table: "analytics_removals"
DROP INDEX CONCURRENTLY IF EXISTS "analyticsremoval_written_xid_id";
CREATE INDEX CONCURRENTLY "analyticsremoval_written_xid_id" ON "analytics_removals" ("written_xid", "id");
-- create index "confirmation_workspace_id_id" to table: "confirmations"
DROP INDEX CONCURRENTLY IF EXISTS "confirmation_workspace_id_id";
CREATE INDEX CONCURRENTLY "confirmation_workspace_id_id" ON "confirmations" ("workspace_id", "id");
-- create index "engagementtrackingconsent_workspace_id_id" to table: "engagement_tracking_consents"
DROP INDEX CONCURRENTLY IF EXISTS "engagementtrackingconsent_workspace_id_id";
CREATE INDEX CONCURRENTLY "engagementtrackingconsent_workspace_id_id" ON "engagement_tracking_consents" ("workspace_id", "id");
-- create index "event_written_xid_id" to table: "events"
DROP INDEX CONCURRENTLY IF EXISTS "event_written_xid_id";
CREATE INDEX CONCURRENTLY "event_written_xid_id" ON "events" ("written_xid", "id");
-- create index "ordermovement_written_xid_id" to table: "order_movements"
DROP INDEX CONCURRENTLY IF EXISTS "ordermovement_written_xid_id";
CREATE INDEX CONCURRENTLY "ordermovement_written_xid_id" ON "order_movements" ("written_xid", "id");
-- create index "order_written_xid_id" to table: "orders"
DROP INDEX CONCURRENTLY IF EXISTS "order_written_xid_id";
CREATE INDEX CONCURRENTLY "order_written_xid_id" ON "orders" ("written_xid", "id");
-- create index "outboundmessage_workspace_id_sent_at" to table: "outbound_messages"
DROP INDEX CONCURRENTLY IF EXISTS "outboundmessage_workspace_id_sent_at";
CREATE INDEX CONCURRENTLY "outboundmessage_workspace_id_sent_at" ON "outbound_messages" ("workspace_id", "sent_at");
-- create index "rulefiring_workspace_id_rule_id_id" to table: "rule_firings"
DROP INDEX CONCURRENTLY IF EXISTS "rulefiring_workspace_id_rule_id_id";
CREATE INDEX CONCURRENTLY "rulefiring_workspace_id_rule_id_id" ON "rule_firings" ("workspace_id", "rule_id", "id");
-- create index "start_tokens_used_at" to table: "start_tokens"
DROP INDEX CONCURRENTLY IF EXISTS "start_tokens_used_at";
CREATE INDEX CONCURRENTLY "start_tokens_used_at" ON "start_tokens" ("used_at") WHERE (used_at IS NOT NULL);
-- create index "suppression_workspace_id_id" to table: "suppressions"
DROP INDEX CONCURRENTLY IF EXISTS "suppression_workspace_id_id";
CREATE INDEX CONCURRENTLY "suppression_workspace_id_id" ON "suppressions" ("workspace_id", "id");
-- create index "trackingattempt_workspace_id_visitor_id" to table: "tracking_attempts"
DROP INDEX CONCURRENTLY IF EXISTS "trackingattempt_workspace_id_visitor_id";
CREATE INDEX CONCURRENTLY "trackingattempt_workspace_id_visitor_id" ON "tracking_attempts" ("workspace_id", "visitor_id") WHERE ((contact_id IS NULL) AND (visitor_id IS NOT NULL));
-- create index "unsubscribe_workspace_id_id" to table: "unsubscribes"
DROP INDEX CONCURRENTLY IF EXISTS "unsubscribe_workspace_id_id";
CREATE INDEX CONCURRENTLY "unsubscribe_workspace_id_id" ON "unsubscribes" ("workspace_id", "id");
-- create index "webhookattempt_created_at" to table: "webhook_attempt"
DROP INDEX CONCURRENTLY IF EXISTS "webhookattempt_created_at";
CREATE INDEX CONCURRENTLY "webhookattempt_created_at" ON "webhook_attempt" ("created_at");
-- The indexes no query reads, and those the ones above replace.
-- drop index "analyticsremoval_workspace_id_written_xid_id" from table: "analytics_removals"
DROP INDEX CONCURRENTLY IF EXISTS "analyticsremoval_workspace_id_written_xid_id";
-- drop index "apitoken_workspace_id_created_at_id" from table: "api_tokens"
DROP INDEX CONCURRENTLY IF EXISTS "apitoken_workspace_id_created_at_id";
-- drop index "automationauthor_workspace_id_kind_automation_id" from table: "automation_authors"
DROP INDEX CONCURRENTLY IF EXISTS "automationauthor_workspace_id_kind_automation_id";
-- drop index "automationrun_workspace_id_automation_id_created_at_id" from table: "automation_runs"
DROP INDEX CONCURRENTLY IF EXISTS "automationrun_workspace_id_automation_id_created_at_id";
-- drop index "automationrun_workspace_id_automation_id_version_id" from table: "automation_runs"
DROP INDEX CONCURRENTLY IF EXISTS "automationrun_workspace_id_automation_id_version_id";
-- drop index "automationskippedentry_workspace_id_automation_id_created_at_id" from table: "automation_skipped_entries"
DROP INDEX CONCURRENTLY IF EXISTS "automationskippedentry_workspace_id_automation_id_created_at_id";
-- drop index "automation_workspace_id_created_at_id" from table: "automations"
DROP INDEX CONCURRENTLY IF EXISTS "automation_workspace_id_created_at_id";
-- drop index "broadcastauthor_workspace_id_kind_broadcast_id" from table: "broadcast_authors"
DROP INDEX CONCURRENTLY IF EXISTS "broadcastauthor_workspace_id_kind_broadcast_id";
-- drop index "broadcast_workspace_id_created_at_id" from table: "broadcasts"
DROP INDEX CONCURRENTLY IF EXISTS "broadcast_workspace_id_created_at_id";
-- drop index "captured_messages_workspace_id_automation_id" from table: "captured_messages"
DROP INDEX CONCURRENTLY IF EXISTS "captured_messages_workspace_id_automation_id";
-- drop index "captured_messages_workspace_id_integration_id" from table: "captured_messages"
DROP INDEX CONCURRENTLY IF EXISTS "captured_messages_workspace_id_integration_id";
-- drop index "captured_messages_workspace_id_topic_id" from table: "captured_messages"
DROP INDEX CONCURRENTLY IF EXISTS "captured_messages_workspace_id_topic_id";
-- drop index "capturedmessage_workspace_id_recipient" from table: "captured_messages"
DROP INDEX CONCURRENTLY IF EXISTS "capturedmessage_workspace_id_recipient";
-- drop index "confirmation_workspace_id_created_at_id" from table: "confirmations"
DROP INDEX CONCURRENTLY IF EXISTS "confirmation_workspace_id_created_at_id";
-- drop index "consent_stamps_workspace_id_automation_id" from table: "consent_stamps"
DROP INDEX CONCURRENTLY IF EXISTS "consent_stamps_workspace_id_automation_id";
-- drop index "consent_stamps_workspace_id_topic_id" from table: "consent_stamps"
DROP INDEX CONCURRENTLY IF EXISTS "consent_stamps_workspace_id_topic_id";
-- drop index "contactimport_workspace_id_progress_state" from table: "contact_imports"
DROP INDEX CONCURRENTLY IF EXISTS "contactimport_workspace_id_progress_state";
-- drop index "contacttag_workspace_id_contact_id" from table: "contact_tags"
DROP INDEX CONCURRENTLY IF EXISTS "contacttag_workspace_id_contact_id";
-- drop index "customfield_workspace_id_created_at_id" from table: "custom_fields"
DROP INDEX CONCURRENTLY IF EXISTS "customfield_workspace_id_created_at_id";
-- drop index "emailtemplateauthor_workspace_id_kind_email_template_id" from table: "email_template_authors"
DROP INDEX CONCURRENTLY IF EXISTS "emailtemplateauthor_workspace_id_kind_email_template_id";
-- drop index "emailtemplate_workspace_id_created_at_id" from table: "email_templates"
DROP INDEX CONCURRENTLY IF EXISTS "emailtemplate_workspace_id_created_at_id";
-- drop index "engagementtrackingconsent_workspace_id_created_at_id" from table: "engagement_tracking_consents"
DROP INDEX CONCURRENTLY IF EXISTS "engagementtrackingconsent_workspace_id_created_at_id";
-- drop index "event_workspace_id_event_source_input_id" from table: "events"
DROP INDEX CONCURRENTLY IF EXISTS "event_workspace_id_event_source_input_id";
-- drop index "event_workspace_id_written_xid_id" from table: "events"
DROP INDEX CONCURRENTLY IF EXISTS "event_workspace_id_written_xid_id";
-- drop index "integration_workspace_id_created_at_id" from table: "integrations"
DROP INDEX CONCURRENTLY IF EXISTS "integration_workspace_id_created_at_id";
-- drop index "onsiteformauthor_workspace_id_kind_onsite_form_id" from table: "onsite_form_authors"
DROP INDEX CONCURRENTLY IF EXISTS "onsiteformauthor_workspace_id_kind_onsite_form_id";
-- drop index "onsiteformdailyfigures_workspace_id_onsite_form_id_version_id" from table: "onsite_form_daily_figures"
DROP INDEX CONCURRENTLY IF EXISTS "onsiteformdailyfigures_workspace_id_onsite_form_id_version_id";
-- drop index "onsiteformdailystepfigures_wor_1a80e1b9289dc9fd5133f77ee2db294d" from table: "onsite_form_daily_step_figures"
DROP INDEX CONCURRENTLY IF EXISTS "onsiteformdailystepfigures_wor_1a80e1b9289dc9fd5133f77ee2db294d";
-- drop index "ordermovement_workspace_id_written_xid_id" from table: "order_movements"
DROP INDEX CONCURRENTLY IF EXISTS "ordermovement_workspace_id_written_xid_id";
-- drop index "order_workspace_id_written_xid_id" from table: "orders"
DROP INDEX CONCURRENTLY IF EXISTS "order_workspace_id_written_xid_id";
-- drop index "outbound_messages_workspace_id_broadcast_id_recipient" from table: "outbound_messages"
DROP INDEX CONCURRENTLY IF EXISTS "outbound_messages_workspace_id_broadcast_id_recipient";
-- drop index "outbound_messages_workspace_id_sent_at_broadcast" from table: "outbound_messages"
DROP INDEX CONCURRENTLY IF EXISTS "outbound_messages_workspace_id_sent_at_broadcast";
-- drop index "outbound_messages_workspace_id_topic_id" from table: "outbound_messages"
DROP INDEX CONCURRENTLY IF EXISTS "outbound_messages_workspace_id_topic_id";
-- drop index "outboundmessage_workspace_id_sending_domain_created_at" from table: "outbound_messages"
DROP INDEX CONCURRENTLY IF EXISTS "outboundmessage_workspace_id_sending_domain_created_at";
-- drop index "ruleauthor_workspace_id_kind_rule_id" from table: "rule_authors"
DROP INDEX CONCURRENTLY IF EXISTS "ruleauthor_workspace_id_kind_rule_id";
-- drop index "rulefiring_workspace_id_rule_id_created_at_id" from table: "rule_firings"
DROP INDEX CONCURRENTLY IF EXISTS "rulefiring_workspace_id_rule_id_created_at_id";
-- drop index "rulefiring_workspace_id_rule_id_version_id" from table: "rule_firings"
DROP INDEX CONCURRENTLY IF EXISTS "rulefiring_workspace_id_rule_id_version_id";
-- drop index "rule_workspace_id_created_at_id" from table: "rules"
DROP INDEX CONCURRENTLY IF EXISTS "rule_workspace_id_created_at_id";
-- drop index "segmentauthor_workspace_id_kind_segment_id" from table: "segment_authors"
DROP INDEX CONCURRENTLY IF EXISTS "segmentauthor_workspace_id_kind_segment_id";
-- drop index "segment_workspace_id_created_at_id" from table: "segments"
DROP INDEX CONCURRENTLY IF EXISTS "segment_workspace_id_created_at_id";
-- drop index "sendingdomain_workspace_id_created_at_id" from table: "sending_domains"
DROP INDEX CONCURRENTLY IF EXISTS "sendingdomain_workspace_id_created_at_id";
-- drop index "start_tokens_workspace_id_integration_id" from table: "start_tokens"
DROP INDEX CONCURRENTLY IF EXISTS "start_tokens_workspace_id_integration_id";
-- drop index "suppression_workspace_id_created_at_id" from table: "suppressions"
DROP INDEX CONCURRENTLY IF EXISTS "suppression_workspace_id_created_at_id";
-- drop index "tag_workspace_id_created_at_id" from table: "tags"
DROP INDEX CONCURRENTLY IF EXISTS "tag_workspace_id_created_at_id";
-- drop index "topic_workspace_id_created_at_id" from table: "topics"
DROP INDEX CONCURRENTLY IF EXISTS "topic_workspace_id_created_at_id";
-- drop index "trackingattempt_workspace_id_event_source_id" from table: "tracking_attempts"
DROP INDEX CONCURRENTLY IF EXISTS "trackingattempt_workspace_id_event_source_id";
-- drop index "trackinghostchange_host" from table: "tracking_host_changes"
DROP INDEX CONCURRENTLY IF EXISTS "trackinghostchange_host";
-- drop index "unsubscribe_workspace_id_created_at_id" from table: "unsubscribes"
DROP INDEX CONCURRENTLY IF EXISTS "unsubscribe_workspace_id_created_at_id";
-- drop index "webhookendpoint_workspace_id_created_at_id" from table: "webhook_endpoints"
DROP INDEX CONCURRENTLY IF EXISTS "webhookendpoint_workspace_id_created_at_id";

-- +goose Down
-- reverse: drop index "webhookendpoint_workspace_id_created_at_id" from table: "webhook_endpoints"
DROP INDEX CONCURRENTLY IF EXISTS "webhookendpoint_workspace_id_created_at_id";
CREATE INDEX CONCURRENTLY "webhookendpoint_workspace_id_created_at_id" ON "webhook_endpoints" ("workspace_id", "created_at", "id");
-- reverse: drop index "unsubscribe_workspace_id_created_at_id" from table: "unsubscribes"
DROP INDEX CONCURRENTLY IF EXISTS "unsubscribe_workspace_id_created_at_id";
CREATE INDEX CONCURRENTLY "unsubscribe_workspace_id_created_at_id" ON "unsubscribes" ("workspace_id", "created_at", "id");
-- reverse: drop index "trackinghostchange_host" from table: "tracking_host_changes"
DROP INDEX CONCURRENTLY IF EXISTS "trackinghostchange_host";
CREATE INDEX CONCURRENTLY "trackinghostchange_host" ON "tracking_host_changes" ("host");
-- reverse: drop index "trackingattempt_workspace_id_event_source_id" from table: "tracking_attempts"
DROP INDEX CONCURRENTLY IF EXISTS "trackingattempt_workspace_id_event_source_id";
CREATE INDEX CONCURRENTLY "trackingattempt_workspace_id_event_source_id" ON "tracking_attempts" ("workspace_id", "event_source_id");
-- reverse: drop index "topic_workspace_id_created_at_id" from table: "topics"
DROP INDEX CONCURRENTLY IF EXISTS "topic_workspace_id_created_at_id";
CREATE INDEX CONCURRENTLY "topic_workspace_id_created_at_id" ON "topics" ("workspace_id", "created_at", "id");
-- reverse: drop index "tag_workspace_id_created_at_id" from table: "tags"
DROP INDEX CONCURRENTLY IF EXISTS "tag_workspace_id_created_at_id";
CREATE INDEX CONCURRENTLY "tag_workspace_id_created_at_id" ON "tags" ("workspace_id", "created_at", "id");
-- reverse: drop index "suppression_workspace_id_created_at_id" from table: "suppressions"
DROP INDEX CONCURRENTLY IF EXISTS "suppression_workspace_id_created_at_id";
CREATE INDEX CONCURRENTLY "suppression_workspace_id_created_at_id" ON "suppressions" ("workspace_id", "created_at", "id");
-- reverse: drop index "start_tokens_workspace_id_integration_id" from table: "start_tokens"
DROP INDEX CONCURRENTLY IF EXISTS "start_tokens_workspace_id_integration_id";
CREATE INDEX CONCURRENTLY "start_tokens_workspace_id_integration_id" ON "start_tokens" ("workspace_id", "integration_id");
-- reverse: drop index "sendingdomain_workspace_id_created_at_id" from table: "sending_domains"
DROP INDEX CONCURRENTLY IF EXISTS "sendingdomain_workspace_id_created_at_id";
CREATE INDEX CONCURRENTLY "sendingdomain_workspace_id_created_at_id" ON "sending_domains" ("workspace_id", "created_at", "id");
-- reverse: drop index "segment_workspace_id_created_at_id" from table: "segments"
DROP INDEX CONCURRENTLY IF EXISTS "segment_workspace_id_created_at_id";
CREATE INDEX CONCURRENTLY "segment_workspace_id_created_at_id" ON "segments" ("workspace_id", "created_at", "id");
-- reverse: drop index "segmentauthor_workspace_id_kind_segment_id" from table: "segment_authors"
DROP INDEX CONCURRENTLY IF EXISTS "segmentauthor_workspace_id_kind_segment_id";
CREATE INDEX CONCURRENTLY "segmentauthor_workspace_id_kind_segment_id" ON "segment_authors" ("workspace_id", "kind", "segment_id");
-- reverse: drop index "rule_workspace_id_created_at_id" from table: "rules"
DROP INDEX CONCURRENTLY IF EXISTS "rule_workspace_id_created_at_id";
CREATE INDEX CONCURRENTLY "rule_workspace_id_created_at_id" ON "rules" ("workspace_id", "created_at", "id");
-- reverse: drop index "rulefiring_workspace_id_rule_id_version_id" from table: "rule_firings"
DROP INDEX CONCURRENTLY IF EXISTS "rulefiring_workspace_id_rule_id_version_id";
CREATE INDEX CONCURRENTLY "rulefiring_workspace_id_rule_id_version_id" ON "rule_firings" ("workspace_id", "rule_id", "version_id");
-- reverse: drop index "rulefiring_workspace_id_rule_id_created_at_id" from table: "rule_firings"
DROP INDEX CONCURRENTLY IF EXISTS "rulefiring_workspace_id_rule_id_created_at_id";
CREATE INDEX CONCURRENTLY "rulefiring_workspace_id_rule_id_created_at_id" ON "rule_firings" ("workspace_id", "rule_id", "created_at", "id");
-- reverse: drop index "ruleauthor_workspace_id_kind_rule_id" from table: "rule_authors"
DROP INDEX CONCURRENTLY IF EXISTS "ruleauthor_workspace_id_kind_rule_id";
CREATE INDEX CONCURRENTLY "ruleauthor_workspace_id_kind_rule_id" ON "rule_authors" ("workspace_id", "kind", "rule_id");
-- reverse: drop index "outboundmessage_workspace_id_sending_domain_created_at" from table: "outbound_messages"
DROP INDEX CONCURRENTLY IF EXISTS "outboundmessage_workspace_id_sending_domain_created_at";
CREATE INDEX CONCURRENTLY "outboundmessage_workspace_id_sending_domain_created_at" ON "outbound_messages" ("workspace_id", "sending_domain", "created_at");
-- reverse: drop index "outbound_messages_workspace_id_topic_id" from table: "outbound_messages"
DROP INDEX CONCURRENTLY IF EXISTS "outbound_messages_workspace_id_topic_id";
CREATE INDEX CONCURRENTLY "outbound_messages_workspace_id_topic_id" ON "outbound_messages" ("workspace_id", "topic_id");
-- reverse: drop index "outbound_messages_workspace_id_sent_at_broadcast" from table: "outbound_messages"
DROP INDEX CONCURRENTLY IF EXISTS "outbound_messages_workspace_id_sent_at_broadcast";
CREATE INDEX CONCURRENTLY "outbound_messages_workspace_id_sent_at_broadcast" ON "outbound_messages" ("workspace_id", "sent_at") WHERE (broadcast_recipient_id IS NOT NULL);
-- reverse: drop index "outbound_messages_workspace_id_broadcast_id_recipient" from table: "outbound_messages"
DROP INDEX CONCURRENTLY IF EXISTS "outbound_messages_workspace_id_broadcast_id_recipient";
CREATE INDEX CONCURRENTLY "outbound_messages_workspace_id_broadcast_id_recipient" ON "outbound_messages" ("workspace_id", "broadcast_id", "broadcast_recipient_id");
-- reverse: drop index "order_workspace_id_written_xid_id" from table: "orders"
DROP INDEX CONCURRENTLY IF EXISTS "order_workspace_id_written_xid_id";
CREATE INDEX CONCURRENTLY "order_workspace_id_written_xid_id" ON "orders" ("workspace_id", "written_xid", "id");
-- reverse: drop index "ordermovement_workspace_id_written_xid_id" from table: "order_movements"
DROP INDEX CONCURRENTLY IF EXISTS "ordermovement_workspace_id_written_xid_id";
CREATE INDEX CONCURRENTLY "ordermovement_workspace_id_written_xid_id" ON "order_movements" ("workspace_id", "written_xid", "id");
-- reverse: drop index "onsiteformdailystepfigures_wor_1a80e1b9289dc9fd5133f77ee2db294d" from table: "onsite_form_daily_step_figures"
DROP INDEX CONCURRENTLY IF EXISTS "onsiteformdailystepfigures_wor_1a80e1b9289dc9fd5133f77ee2db294d";
CREATE INDEX CONCURRENTLY "onsiteformdailystepfigures_wor_1a80e1b9289dc9fd5133f77ee2db294d" ON "onsite_form_daily_step_figures" ("workspace_id", "onsite_form_id", "version_id");
-- reverse: drop index "onsiteformdailyfigures_workspace_id_onsite_form_id_version_id" from table: "onsite_form_daily_figures"
DROP INDEX CONCURRENTLY IF EXISTS "onsiteformdailyfigures_workspace_id_onsite_form_id_version_id";
CREATE INDEX CONCURRENTLY "onsiteformdailyfigures_workspace_id_onsite_form_id_version_id" ON "onsite_form_daily_figures" ("workspace_id", "onsite_form_id", "version_id");
-- reverse: drop index "onsiteformauthor_workspace_id_kind_onsite_form_id" from table: "onsite_form_authors"
DROP INDEX CONCURRENTLY IF EXISTS "onsiteformauthor_workspace_id_kind_onsite_form_id";
CREATE INDEX CONCURRENTLY "onsiteformauthor_workspace_id_kind_onsite_form_id" ON "onsite_form_authors" ("workspace_id", "kind", "onsite_form_id");
-- reverse: drop index "integration_workspace_id_created_at_id" from table: "integrations"
DROP INDEX CONCURRENTLY IF EXISTS "integration_workspace_id_created_at_id";
CREATE INDEX CONCURRENTLY "integration_workspace_id_created_at_id" ON "integrations" ("workspace_id", "created_at", "id");
-- reverse: drop index "event_workspace_id_written_xid_id" from table: "events"
DROP INDEX CONCURRENTLY IF EXISTS "event_workspace_id_written_xid_id";
CREATE INDEX CONCURRENTLY "event_workspace_id_written_xid_id" ON "events" ("workspace_id", "written_xid", "id");
-- reverse: drop index "event_workspace_id_event_source_input_id" from table: "events"
DROP INDEX CONCURRENTLY IF EXISTS "event_workspace_id_event_source_input_id";
CREATE INDEX CONCURRENTLY "event_workspace_id_event_source_input_id" ON "events" ("workspace_id", "event_source_input_id") WHERE (event_source_input_id IS NOT NULL);
-- reverse: drop index "engagementtrackingconsent_workspace_id_created_at_id" from table: "engagement_tracking_consents"
DROP INDEX CONCURRENTLY IF EXISTS "engagementtrackingconsent_workspace_id_created_at_id";
CREATE INDEX CONCURRENTLY "engagementtrackingconsent_workspace_id_created_at_id" ON "engagement_tracking_consents" ("workspace_id", "created_at", "id");
-- reverse: drop index "emailtemplate_workspace_id_created_at_id" from table: "email_templates"
DROP INDEX CONCURRENTLY IF EXISTS "emailtemplate_workspace_id_created_at_id";
CREATE INDEX CONCURRENTLY "emailtemplate_workspace_id_created_at_id" ON "email_templates" ("workspace_id", "created_at", "id");
-- reverse: drop index "emailtemplateauthor_workspace_id_kind_email_template_id" from table: "email_template_authors"
DROP INDEX CONCURRENTLY IF EXISTS "emailtemplateauthor_workspace_id_kind_email_template_id";
CREATE INDEX CONCURRENTLY "emailtemplateauthor_workspace_id_kind_email_template_id" ON "email_template_authors" ("workspace_id", "kind", "email_template_id");
-- reverse: drop index "customfield_workspace_id_created_at_id" from table: "custom_fields"
DROP INDEX CONCURRENTLY IF EXISTS "customfield_workspace_id_created_at_id";
CREATE INDEX CONCURRENTLY "customfield_workspace_id_created_at_id" ON "custom_fields" ("workspace_id", "created_at", "id");
-- reverse: drop index "contacttag_workspace_id_contact_id" from table: "contact_tags"
DROP INDEX CONCURRENTLY IF EXISTS "contacttag_workspace_id_contact_id";
CREATE INDEX CONCURRENTLY "contacttag_workspace_id_contact_id" ON "contact_tags" ("workspace_id", "contact_id");
-- reverse: drop index "contactimport_workspace_id_progress_state" from table: "contact_imports"
DROP INDEX CONCURRENTLY IF EXISTS "contactimport_workspace_id_progress_state";
CREATE INDEX CONCURRENTLY "contactimport_workspace_id_progress_state" ON "contact_imports" ("workspace_id", "progress_state");
-- reverse: drop index "consent_stamps_workspace_id_topic_id" from table: "consent_stamps"
DROP INDEX CONCURRENTLY IF EXISTS "consent_stamps_workspace_id_topic_id";
CREATE INDEX CONCURRENTLY "consent_stamps_workspace_id_topic_id" ON "consent_stamps" ("workspace_id", "topic_id");
-- reverse: drop index "consent_stamps_workspace_id_automation_id" from table: "consent_stamps"
DROP INDEX CONCURRENTLY IF EXISTS "consent_stamps_workspace_id_automation_id";
CREATE INDEX CONCURRENTLY "consent_stamps_workspace_id_automation_id" ON "consent_stamps" ("workspace_id", "automation_id");
-- reverse: drop index "confirmation_workspace_id_created_at_id" from table: "confirmations"
DROP INDEX CONCURRENTLY IF EXISTS "confirmation_workspace_id_created_at_id";
CREATE INDEX CONCURRENTLY "confirmation_workspace_id_created_at_id" ON "confirmations" ("workspace_id", "created_at", "id");
-- reverse: drop index "capturedmessage_workspace_id_recipient" from table: "captured_messages"
DROP INDEX CONCURRENTLY IF EXISTS "capturedmessage_workspace_id_recipient";
CREATE INDEX CONCURRENTLY "capturedmessage_workspace_id_recipient" ON "captured_messages" ("workspace_id", "recipient");
-- reverse: drop index "captured_messages_workspace_id_topic_id" from table: "captured_messages"
DROP INDEX CONCURRENTLY IF EXISTS "captured_messages_workspace_id_topic_id";
CREATE INDEX CONCURRENTLY "captured_messages_workspace_id_topic_id" ON "captured_messages" ("workspace_id", "topic_id");
-- reverse: drop index "captured_messages_workspace_id_integration_id" from table: "captured_messages"
DROP INDEX CONCURRENTLY IF EXISTS "captured_messages_workspace_id_integration_id";
CREATE INDEX CONCURRENTLY "captured_messages_workspace_id_integration_id" ON "captured_messages" ("workspace_id", "integration_id");
-- reverse: drop index "captured_messages_workspace_id_automation_id" from table: "captured_messages"
DROP INDEX CONCURRENTLY IF EXISTS "captured_messages_workspace_id_automation_id";
CREATE INDEX CONCURRENTLY "captured_messages_workspace_id_automation_id" ON "captured_messages" ("workspace_id", "automation_id");
-- reverse: drop index "broadcast_workspace_id_created_at_id" from table: "broadcasts"
DROP INDEX CONCURRENTLY IF EXISTS "broadcast_workspace_id_created_at_id";
CREATE INDEX CONCURRENTLY "broadcast_workspace_id_created_at_id" ON "broadcasts" ("workspace_id", "created_at", "id");
-- reverse: drop index "broadcastauthor_workspace_id_kind_broadcast_id" from table: "broadcast_authors"
DROP INDEX CONCURRENTLY IF EXISTS "broadcastauthor_workspace_id_kind_broadcast_id";
CREATE INDEX CONCURRENTLY "broadcastauthor_workspace_id_kind_broadcast_id" ON "broadcast_authors" ("workspace_id", "kind", "broadcast_id");
-- reverse: drop index "automation_workspace_id_created_at_id" from table: "automations"
DROP INDEX CONCURRENTLY IF EXISTS "automation_workspace_id_created_at_id";
CREATE INDEX CONCURRENTLY "automation_workspace_id_created_at_id" ON "automations" ("workspace_id", "created_at", "id");
-- reverse: drop index "automationskippedentry_workspace_id_automation_id_created_at_id" from table: "automation_skipped_entries"
DROP INDEX CONCURRENTLY IF EXISTS "automationskippedentry_workspace_id_automation_id_created_at_id";
CREATE INDEX CONCURRENTLY "automationskippedentry_workspace_id_automation_id_created_at_id" ON "automation_skipped_entries" ("workspace_id", "automation_id", "created_at", "id");
-- reverse: drop index "automationrun_workspace_id_automation_id_version_id" from table: "automation_runs"
DROP INDEX CONCURRENTLY IF EXISTS "automationrun_workspace_id_automation_id_version_id";
CREATE INDEX CONCURRENTLY "automationrun_workspace_id_automation_id_version_id" ON "automation_runs" ("workspace_id", "automation_id", "version_id");
-- reverse: drop index "automationrun_workspace_id_automation_id_created_at_id" from table: "automation_runs"
DROP INDEX CONCURRENTLY IF EXISTS "automationrun_workspace_id_automation_id_created_at_id";
CREATE INDEX CONCURRENTLY "automationrun_workspace_id_automation_id_created_at_id" ON "automation_runs" ("workspace_id", "automation_id", "created_at", "id");
-- reverse: drop index "automationauthor_workspace_id_kind_automation_id" from table: "automation_authors"
DROP INDEX CONCURRENTLY IF EXISTS "automationauthor_workspace_id_kind_automation_id";
CREATE INDEX CONCURRENTLY "automationauthor_workspace_id_kind_automation_id" ON "automation_authors" ("workspace_id", "kind", "automation_id");
-- reverse: drop index "apitoken_workspace_id_created_at_id" from table: "api_tokens"
DROP INDEX CONCURRENTLY IF EXISTS "apitoken_workspace_id_created_at_id";
CREATE INDEX CONCURRENTLY "apitoken_workspace_id_created_at_id" ON "api_tokens" ("workspace_id", "created_at", "id");
-- reverse: drop index "analyticsremoval_workspace_id_written_xid_id" from table: "analytics_removals"
DROP INDEX CONCURRENTLY IF EXISTS "analyticsremoval_workspace_id_written_xid_id";
CREATE INDEX CONCURRENTLY "analyticsremoval_workspace_id_written_xid_id" ON "analytics_removals" ("workspace_id", "written_xid", "id");
-- reverse: create index "webhookattempt_created_at" to table: "webhook_attempt"
DROP INDEX CONCURRENTLY IF EXISTS "webhookattempt_created_at";
-- reverse: create index "unsubscribe_workspace_id_id" to table: "unsubscribes"
DROP INDEX CONCURRENTLY IF EXISTS "unsubscribe_workspace_id_id";
-- reverse: create index "trackingattempt_workspace_id_visitor_id" to table: "tracking_attempts"
DROP INDEX CONCURRENTLY IF EXISTS "trackingattempt_workspace_id_visitor_id";
-- reverse: create index "suppression_workspace_id_id" to table: "suppressions"
DROP INDEX CONCURRENTLY IF EXISTS "suppression_workspace_id_id";
-- reverse: create index "start_tokens_used_at" to table: "start_tokens"
DROP INDEX CONCURRENTLY IF EXISTS "start_tokens_used_at";
-- reverse: create index "rulefiring_workspace_id_rule_id_id" to table: "rule_firings"
DROP INDEX CONCURRENTLY IF EXISTS "rulefiring_workspace_id_rule_id_id";
-- reverse: create index "outboundmessage_workspace_id_sent_at" to table: "outbound_messages"
DROP INDEX CONCURRENTLY IF EXISTS "outboundmessage_workspace_id_sent_at";
-- reverse: create index "order_written_xid_id" to table: "orders"
DROP INDEX CONCURRENTLY IF EXISTS "order_written_xid_id";
-- reverse: create index "ordermovement_written_xid_id" to table: "order_movements"
DROP INDEX CONCURRENTLY IF EXISTS "ordermovement_written_xid_id";
-- reverse: create index "event_written_xid_id" to table: "events"
DROP INDEX CONCURRENTLY IF EXISTS "event_written_xid_id";
-- reverse: create index "engagementtrackingconsent_workspace_id_id" to table: "engagement_tracking_consents"
DROP INDEX CONCURRENTLY IF EXISTS "engagementtrackingconsent_workspace_id_id";
-- reverse: create index "confirmation_workspace_id_id" to table: "confirmations"
DROP INDEX CONCURRENTLY IF EXISTS "confirmation_workspace_id_id";
-- reverse: create index "analyticsremoval_written_xid_id" to table: "analytics_removals"
DROP INDEX CONCURRENTLY IF EXISTS "analyticsremoval_written_xid_id";
