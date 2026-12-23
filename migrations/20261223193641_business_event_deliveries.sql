-- +goose Up
-- A store order delivery is a Business event delivery (ADR 0357). Every name follows the table; no row changes.
-- It belongs to Major 8, which no release has yet: a release raises the Major once (ADR 0033).
ALTER TABLE "store_order_events" RENAME TO "business_event_deliveries";
ALTER TABLE "business_event_deliveries" RENAME COLUMN "customer_email_hashes" TO "person_digests";
ALTER TABLE "business_event_deliveries" RENAME CONSTRAINT "store_order_events_connections_store_order_events" TO "business_event_deliveries_connections_business_event_deliveries";
ALTER TABLE "business_event_deliveries" RENAME CONSTRAINT "store_order_events_contacts_identified_person" TO "business_event_deliveries_contacts_identified_person";
ALTER TABLE "business_event_deliveries" RENAME CONSTRAINT "store_order_events_users_conflict_acknowledger" TO "business_event_deliveries_users_conflict_acknowledger";
ALTER TABLE "business_event_deliveries" RENAME CONSTRAINT "store_order_events_workspaces_store_order_events" TO "business_event_deliveries_workspaces_business_event_deliveries";
ALTER INDEX "store_order_events_pkey" RENAME TO "business_event_deliveries_pkey";
ALTER INDEX "storeorderevent_conflict_acknowledged_by" RENAME TO "businesseventdelivery_conflict_acknowledged_by";
ALTER INDEX "storeorderevent_customer_email_hashes" RENAME TO "businesseventdelivery_person_digests";
ALTER INDEX "storeorderevent_settled_at" RENAME TO "businesseventdelivery_settled_at";
ALTER INDEX "storeorderevent_workspace_id_connection_id" RENAME TO "businesseventdelivery_workspace_id_connection_id";
ALTER INDEX "storeorderevent_workspace_id_connection_id_delivery_key" RENAME TO "businesseventdelivery_workspace_id_connection_id_delivery_key";
ALTER INDEX "storeorderevent_workspace_id_connection_id_id" RENAME TO "businesseventdelivery_workspace_id_connection_id_id";
ALTER INDEX "storeorderevent_workspace_id_identified_contact" RENAME TO "businesseventdelivery_workspace_id_identified_contact";
ALTER SEQUENCE "store_order_events_id_seq" RENAME TO "business_event_deliveries_id_seq";

-- +goose Down
ALTER SEQUENCE "business_event_deliveries_id_seq" RENAME TO "store_order_events_id_seq";
ALTER INDEX "businesseventdelivery_workspace_id_identified_contact" RENAME TO "storeorderevent_workspace_id_identified_contact";
ALTER INDEX "businesseventdelivery_workspace_id_connection_id_id" RENAME TO "storeorderevent_workspace_id_connection_id_id";
ALTER INDEX "businesseventdelivery_workspace_id_connection_id_delivery_key" RENAME TO "storeorderevent_workspace_id_connection_id_delivery_key";
ALTER INDEX "businesseventdelivery_workspace_id_connection_id" RENAME TO "storeorderevent_workspace_id_connection_id";
ALTER INDEX "businesseventdelivery_settled_at" RENAME TO "storeorderevent_settled_at";
ALTER INDEX "businesseventdelivery_person_digests" RENAME TO "storeorderevent_customer_email_hashes";
ALTER INDEX "businesseventdelivery_conflict_acknowledged_by" RENAME TO "storeorderevent_conflict_acknowledged_by";
ALTER INDEX "business_event_deliveries_pkey" RENAME TO "store_order_events_pkey";
ALTER TABLE "business_event_deliveries" RENAME CONSTRAINT "business_event_deliveries_workspaces_business_event_deliveries" TO "store_order_events_workspaces_store_order_events";
ALTER TABLE "business_event_deliveries" RENAME CONSTRAINT "business_event_deliveries_users_conflict_acknowledger" TO "store_order_events_users_conflict_acknowledger";
ALTER TABLE "business_event_deliveries" RENAME CONSTRAINT "business_event_deliveries_contacts_identified_person" TO "store_order_events_contacts_identified_person";
ALTER TABLE "business_event_deliveries" RENAME CONSTRAINT "business_event_deliveries_connections_business_event_deliveries" TO "store_order_events_connections_store_order_events";
ALTER TABLE "business_event_deliveries" RENAME COLUMN "person_digests" TO "customer_email_hashes";
ALTER TABLE "business_event_deliveries" RENAME TO "store_order_events";
