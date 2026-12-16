# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A test that holds when at least one element of a list passes the whole filter.Separate list tests may match different elements. A missing key, a value that is nota list, or an empty list fails the test.
      class ListTestInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The tests one list element must pass. The filter can group scalar tests and negate a group.
        def filter
          @backing_store.get("filter")
        end

        def filter=(value)
          @backing_store.set("filter", value)
        end

        # The kind property
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # Instantiates a new ListTestInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a list_test_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ListTestInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "filter" => ->(n) { @backing_store.set("filter", n.get_object_value(->(pn) { Sphericon::Generated::Models::ElementFilterInput.create_from_discriminator_value(pn) })) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::ListTestInputKind)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("filter", @backing_store.get("filter"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
        end
      end
    end
  end
end
