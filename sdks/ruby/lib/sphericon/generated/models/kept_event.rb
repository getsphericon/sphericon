# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The copy an Enrollment keeps of the Event one of its Wait for event Steps arrived on (ADR 0136), which later Steps read as `awaited.<name>`.
      class KeptEvent
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # The Event's action
        def action
          @backing_store.get("action")
        end

        def action=(value)
          @backing_store.set("action", value)
        end

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The name of the Wait for event that arrived on it
        def name
          @backing_store.get("name")
        end

        def name=(value)
          @backing_store.set("name", value)
        end

        # The Event's properties, bounded at 32 KiB as the triggering Event's copy is: empty when they weighed more
        def properties
          @backing_store.get("properties")
        end

        def properties=(value)
          @backing_store.set("properties", value)
        end

        # Instantiates a new KeptEvent and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a kept_event
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          KeptEvent.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "action" => ->(n) { @backing_store.set("action", n.get_string_value) },
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) },
            "properties" => ->(n) { @backing_store.set("properties", n.get_object_value(->(pn) { Sphericon::Generated::Models::JsonObject.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("action", @backing_store.get("action"))
          writer.write_string_value("name", @backing_store.get("name"))
          writer.write_object_value("properties", @backing_store.get("properties"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
