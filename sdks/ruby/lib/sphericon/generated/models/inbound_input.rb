# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The Inbound adapter to read provider callbacks with, and its settings. Changing the adapter requires its settings in full: no secret carries over. A blank secret stays as saved; a new value rotates it
      class InboundInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # The adapter's name, as the Provider's manifest in the provider catalog lists it
        def adapter
          @backing_store.get("adapter")
        end

        def adapter=(value)
          @backing_store.set("adapter", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The value of each field of an Inbound adapter, by the property names of the adapter's schema in the provider catalog; a secret is a field the schema marks `writeOnly`
        def values
          @backing_store.get("values")
        end

        def values=(value)
          @backing_store.set("values", value)
        end

        # Instantiates a new InboundInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a inbound_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          InboundInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "adapter" => ->(n) { @backing_store.set("adapter", n.get_string_value) },
            "values" => ->(n) { @backing_store.set("values", n.get_object_value(->(pn) { Sphericon::Generated::Models::InboundValues.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("adapter", @backing_store.get("adapter"))
          writer.write_object_value("values", @backing_store.get("values"))
        end
      end
    end
  end
end
