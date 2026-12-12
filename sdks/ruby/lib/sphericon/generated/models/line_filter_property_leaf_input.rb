# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A test of one key of the line a line filter is about. It names no subject, and only a `LineKey`is a key of a line.
      class LineFilterPropertyLeafInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The line's key
        def key
          @backing_store.get("key")
        end

        def key=(value)
          @backing_store.set("key", value)
        end

        # The kind property
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # What it asks of the key's value
        def test
          @backing_store.get("test")
        end

        def test=(value)
          @backing_store.set("test", value)
        end

        # Instantiates a new LineFilterPropertyLeafInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a line_filter_property_leaf_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          LineFilterPropertyLeafInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "key" => ->(n) { @backing_store.set("key", n.get_enum_value(Sphericon::Generated::Models::LineKey)) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::LineFilterPropertyLeafInputKind)) },
            "test" => ->(n) { @backing_store.set("test", n.get_object_value(->(pn) { Sphericon::Generated::Models::PropertyTestInput.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("key", @backing_store.get("key"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_object_value("test", @backing_store.get("test"))
        end
      end
    end
  end
end
