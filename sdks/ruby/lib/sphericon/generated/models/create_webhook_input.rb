# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Request body for creating a webhook endpoint
      class CreateWebhookInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Whether the endpoint receives deliveries (default true)
        def enabled
          @backing_store.get("enabled")
        end

        def enabled=(value)
          @backing_store.set("enabled", value)
        end

        # Event selections. An empty filter receives all ordinary live Workspace Events. Operational Events always require explicit selection.
        def event_types
          @backing_store.get("eventTypes")
        end

        def event_types=(value)
          @backing_store.set("eventTypes", value)
        end

        # Destination URL (absolute http or https)
        def url
          @backing_store.get("url")
        end

        def url=(value)
          @backing_store.set("url", value)
        end

        # Instantiates a new CreateWebhookInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a create_webhook_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          CreateWebhookInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "enabled" => ->(n) { @backing_store.set("enabled", n.get_boolean_value) },
            "eventTypes" => ->(n) { @backing_store.set("eventTypes", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::WebhookEventSelectionInput.create_from_discriminator_value(pn) })) },
            "url" => ->(n) { @backing_store.set("url", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_boolean_value("enabled", @backing_store.get("enabled"))
          writer.write_collection_of_object_values("eventTypes", @backing_store.get("eventTypes"))
          writer.write_string_value("url", @backing_store.get("url"))
        end
      end
    end
  end
end
