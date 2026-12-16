# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A test of a Branch property from `of`, using a literal property key. List tests apply to the triggering or awaited Event.HTTP response properties take text, number, or presence tests.
      class BranchPropertyLeaf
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

        # The property's key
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

        # Whose property it is
        def of
          @backing_store.get("of")
        end

        def of=(value)
          @backing_store.set("of", value)
        end

        # What it asks of the property's value
        def test
          @backing_store.get("test")
        end

        def test=(value)
          @backing_store.set("test", value)
        end

        # Instantiates a new BranchPropertyLeaf and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a branch_property_leaf
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          BranchPropertyLeaf.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "key" => ->(n) { @backing_store.set("key", n.get_string_value) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::BranchPropertyLeafKind)) },
            "of" => ->(n) { @backing_store.set("of", n.get_object_value(->(pn) { Sphericon::Generated::Models::BranchPropertySource.create_from_discriminator_value(pn) })) },
            "test" => ->(n) { @backing_store.set("test", n.get_object_value(->(pn) { Sphericon::Generated::Models::EventPropertyTest.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("key", @backing_store.get("key"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_object_value("of", @backing_store.get("of"))
          writer.write_object_value("test", @backing_store.get("test"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
