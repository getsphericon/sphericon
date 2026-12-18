# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Request body for sending a sample event to a webhook endpoint
      class TestWebhookInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The Event to sample. Select one Channel when narrowing a System sample.
        def event_type
          @backing_store.get("eventType")
        end

        def event_type=(value)
          @backing_store.set("eventType", value)
        end

        # Instantiates a new TestWebhookInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a test_webhook_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          TestWebhookInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "eventType" => ->(n) { @backing_store.set("eventType", n.get_object_value(->(pn) { Sphericon::Generated::Models::WebhookEventSelectionInput.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("eventType", @backing_store.get("eventType"))
        end
      end
    end
  end
end
