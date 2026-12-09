# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One request header of an HTTP step, as a request writes it
      class AutomationHttpHeaderInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Header name. Content-Type, Content-Length, Host and the webhook-* headers are set by sphericon.
        def name
          @backing_store.get("name")
        end

        def name=(value)
          @backing_store.set("name", value)
        end

        # Header value. Omitted or blank, the header keeps the stored value of the header with this name.
        def value
          @backing_store.get("value")
        end

        def value=(value)
          @backing_store.set("value", value)
        end

        # Instantiates a new AutomationHttpHeaderInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_http_header_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AutomationHttpHeaderInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) },
            "value" => ->(n) { @backing_store.set("value", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("name", @backing_store.get("name"))
          writer.write_string_value("value", @backing_store.get("value"))
        end
      end
    end
  end
end
