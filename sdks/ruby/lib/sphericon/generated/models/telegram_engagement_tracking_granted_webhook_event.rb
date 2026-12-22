# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One delivery to a Webhook endpoint, of the event type `Type` with its `Data`. The body is signed by the Standard Webhooks scheme (`webhook-id`, `webhook-timestamp`, `webhook-signature`); route a delivery by its `type`.
      class TelegramEngagementTrackingGrantedWebhookEvent
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The Contact the event is about; null for an anonymous Event and for an event about no Contact
        def contact_id
          @backing_store.get("contactId")
        end

        def contact_id=(value)
          @backing_store.set("contactId", value)
        end

        # What happened, shaped by `type`
        def data
          @backing_store.get("data")
        end

        def data=(value)
          @backing_store.set("data", value)
        end

        # The delivery's id, the same on every retry of it: a receiver drops a repeat by it. It is the `webhook-id` header too.
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # When the event happened
        def occurred_at
          @backing_store.get("occurredAt")
        end

        def occurred_at=(value)
          @backing_store.set("occurredAt", value)
        end

        # The subject the Event names (an email address or the customer's subject id); null for an anonymous Event and for an event that is no Event (an Audit entry, a Needs attention change)
        def subject
          @backing_store.get("subject")
        end

        def subject=(value)
          @backing_store.set("subject", value)
        end

        # The event type: a System event's action, an operational subscription, or a customer's own action
        def type
          @backing_store.get("type")
        end

        def type=(value)
          @backing_store.set("type", value)
        end

        # The Workspace the event belongs to
        def workspace_id
          @backing_store.get("workspaceId")
        end

        def workspace_id=(value)
          @backing_store.set("workspaceId", value)
        end

        # Instantiates a new TelegramEngagementTrackingGrantedWebhookEvent and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a telegram_engagement_tracking_granted_webhook_event
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          TelegramEngagementTrackingGrantedWebhookEvent.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "contactId" => ->(n) { @backing_store.set("contactId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "data" => ->(n) { @backing_store.set("data", n.get_object_value(->(pn) { Sphericon::Generated::Models::EngagementTrackingWebhookData.create_from_discriminator_value(pn) })) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "occurredAt" => ->(n) { @backing_store.set("occurredAt", n.get_date_time_value) },
            "subject" => ->(n) { @backing_store.set("subject", n.get_object_value(->(pn) { Sphericon::Generated::Models::TelegramEngagementTrackingGrantedWebhookEventSubject.create_from_discriminator_value(pn) })) },
            "type" => ->(n) { @backing_store.set("type", n.get_enum_value(Sphericon::Generated::Models::TelegramEngagementTrackingGrantedWebhookEventType)) },
            "workspaceId" => ->(n) { @backing_store.set("workspaceId", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("contactId", @backing_store.get("contactId"))
          writer.write_object_value("data", @backing_store.get("data"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_date_time_value("occurredAt", @backing_store.get("occurredAt"))
          writer.write_object_value("subject", @backing_store.get("subject"))
          writer.write_enum_value("type", @backing_store.get("type"))
          writer.write_string_value("workspaceId", @backing_store.get("workspaceId"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
