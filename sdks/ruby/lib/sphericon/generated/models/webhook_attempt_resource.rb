# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One request the app made to a Webhook endpoint, kept for 30 days (ADR 0345).
      class WebhookAttemptResource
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

        # When the request was made
        def created_at
          @backing_store.get("createdAt")
        end

        def created_at=(value)
          @backing_store.set("createdAt", value)
        end

        # The delivery's `webhook-id`, shared by every attempt at the same delivery
        def delivery_id
          @backing_store.get("deliveryId")
        end

        def delivery_id=(value)
          @backing_store.set("deliveryId", value)
        end

        # The type of the event the request carried
        def event_type
          @backing_store.get("eventType")
        end

        def event_type=(value)
          @backing_store.set("eventType", value)
        end

        # Unique identifier
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # Why the request failed; absent when it was delivered
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # How the attempt was made
        def origin
          @backing_store.get("origin")
        end

        def origin=(value)
          @backing_store.set("origin", value)
        end

        # `delivered` when the receiver answered 2xx, `failed` otherwise
        def outcome
          @backing_store.get("outcome")
        end

        def outcome=(value)
          @backing_store.set("outcome", value)
        end

        # The HTTP status the receiver answered, when it answered
        def status
          @backing_store.get("status")
        end

        def status=(value)
          @backing_store.set("status", value)
        end

        # The Webhook endpoint the request was made to
        def webhook_id
          @backing_store.get("webhookId")
        end

        def webhook_id=(value)
          @backing_store.set("webhookId", value)
        end

        # Instantiates a new WebhookAttemptResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a webhook_attempt_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          WebhookAttemptResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "createdAt" => ->(n) { @backing_store.set("createdAt", n.get_date_time_value) },
            "deliveryId" => ->(n) { @backing_store.set("deliveryId", n.get_string_value) },
            "eventType" => ->(n) { @backing_store.set("eventType", n.get_string_value) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::WebhookErrorKind)) },
            "origin" => ->(n) { @backing_store.set("origin", n.get_enum_value(Sphericon::Generated::Models::WebhookAttemptOrigin)) },
            "outcome" => ->(n) { @backing_store.set("outcome", n.get_enum_value(Sphericon::Generated::Models::WebhookAttemptOutcome)) },
            "status" => ->(n) { @backing_store.set("status", n.get_number_value) },
            "webhookId" => ->(n) { @backing_store.set("webhookId", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_date_time_value("createdAt", @backing_store.get("createdAt"))
          writer.write_string_value("deliveryId", @backing_store.get("deliveryId"))
          writer.write_string_value("eventType", @backing_store.get("eventType"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_enum_value("origin", @backing_store.get("origin"))
          writer.write_enum_value("outcome", @backing_store.get("outcome"))
          writer.write_number_value("status", @backing_store.get("status"))
          writer.write_string_value("webhookId", @backing_store.get("webhookId"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
