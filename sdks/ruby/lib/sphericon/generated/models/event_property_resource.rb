# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A top-level property seen on the recent Events of an action
      class EventPropertyResource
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

        # How many of the sampled Events have the property
        def events
          @backing_store.get("events")
        end

        def events=(value)
          @backing_store.set("events", value)
        end

        # Up to five of its most frequent values, the most frequent first: short texts, numbers and booleans that at least two of the sampled Events share. Empty when no value repeats, as with an order's number
        def examples
          @backing_store.get("examples")
        end

        def examples=(value)
          @backing_store.set("examples", value)
        end

        # The property's key
        def key
          @backing_store.get("key")
        end

        def key=(value)
          @backing_store.set("key", value)
        end

        # Every type its values had, the most frequent first. A test of another type never holds
        def types
          @backing_store.get("types")
        end

        def types=(value)
          @backing_store.set("types", value)
        end

        # Instantiates a new EventPropertyResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a event_property_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          EventPropertyResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "events" => ->(n) { @backing_store.set("events", n.get_number_value) },
            "examples" => ->(n) { @backing_store.set("examples", n.get_collection_of_primitive_values(String)) },
            "key" => ->(n) { @backing_store.set("key", n.get_string_value) },
            "types" => ->(n) { @backing_store.set("types", n.get_collection_of_enum_values(Sphericon::Generated::Models::EventPropertyType)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("events", @backing_store.get("events"))
          writer.write_collection_of_primitive_values("examples", @backing_store.get("examples"))
          writer.write_string_value("key", @backing_store.get("key"))
          writer.write_collection_of_enum_values("types", @backing_store.get("types"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
