# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The tests a Condition's Custom field test takes on a field of one type, each with theoperators it takes there; an empty list is a test the type does not take
      class CustomFieldConditionTests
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

        # The operators of a moment test
        def moment
          @backing_store.get("moment")
        end

        def moment=(value)
          @backing_store.set("moment", value)
        end

        # The operators of a number test
        def number
          @backing_store.get("number")
        end

        def number=(value)
          @backing_store.set("number", value)
        end

        # The operators of a presence test
        def presence
          @backing_store.get("presence")
        end

        def presence=(value)
          @backing_store.set("presence", value)
        end

        # The operators of a text test
        def text
          @backing_store.get("text")
        end

        def text=(value)
          @backing_store.set("text", value)
        end

        # Whether it takes the test of the last days
        def within_last
          @backing_store.get("withinLast")
        end

        def within_last=(value)
          @backing_store.set("withinLast", value)
        end

        # Instantiates a new CustomFieldConditionTests and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a custom_field_condition_tests
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          CustomFieldConditionTests.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "moment" => ->(n) { @backing_store.set("moment", n.get_collection_of_enum_values(Sphericon::Generated::Models::MomentOperator)) },
            "number" => ->(n) { @backing_store.set("number", n.get_collection_of_enum_values(Sphericon::Generated::Models::NumberOperator)) },
            "presence" => ->(n) { @backing_store.set("presence", n.get_collection_of_enum_values(Sphericon::Generated::Models::PresenceOperator)) },
            "text" => ->(n) { @backing_store.set("text", n.get_collection_of_enum_values(Sphericon::Generated::Models::TextOperator)) },
            "withinLast" => ->(n) { @backing_store.set("withinLast", n.get_boolean_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_collection_of_enum_values("moment", @backing_store.get("moment"))
          writer.write_collection_of_enum_values("number", @backing_store.get("number"))
          writer.write_collection_of_enum_values("presence", @backing_store.get("presence"))
          writer.write_collection_of_enum_values("text", @backing_store.get("text"))
          writer.write_boolean_value("withinLast", @backing_store.get("withinLast"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
