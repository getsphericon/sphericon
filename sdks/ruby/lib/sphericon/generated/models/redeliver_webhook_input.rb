# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Request body for redelivering a kept delivery
      class RedeliverWebhookInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The delivery's `webhook-id`, as an attempt lists it as `deliveryId`. A delivery is kept for 30 days.
        def delivery_id
          @backing_store.get("deliveryId")
        end

        def delivery_id=(value)
          @backing_store.set("deliveryId", value)
        end

        # Instantiates a new RedeliverWebhookInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a redeliver_webhook_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          RedeliverWebhookInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "deliveryId" => ->(n) { @backing_store.set("deliveryId", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("deliveryId", @backing_store.get("deliveryId"))
        end
      end
    end
  end
end
