# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes MomentTestInput, WithinLastTestInput
      class OrderLastWhenInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type MomentTestInput
        def moment_test_input
          @backing_store.get("MomentTestInput")
        end

        def moment_test_input=(value)
          @backing_store.set("MomentTestInput", value)
        end

        # Composed type representation for type WithinLastTestInput
        def within_last_test_input
          @backing_store.get("WithinLastTestInput")
        end

        def within_last_test_input=(value)
          @backing_store.set("WithinLastTestInput", value)
        end

        # Instantiates a new OrderLastWhenInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a order_last_when_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = OrderLastWhenInput.new
          mapping_value = parse_node.get_child_node("kind")&.get_string_value
          if mapping_value&.downcase == "moment".downcase
            result.moment_test_input = Sphericon::Generated::Models::MomentTestInput.new
          elsif mapping_value&.downcase == "withinLast".downcase
            result.within_last_test_input = Sphericon::Generated::Models::WithinLastTestInput.new
          else
            result.moment_test_input = Sphericon::Generated::Models::MomentTestInput.new
            result.within_last_test_input = Sphericon::Generated::Models::WithinLastTestInput.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("MomentTestInput"), @backing_store.get("WithinLastTestInput")) if @backing_store.get("MomentTestInput") || @backing_store.get("WithinLastTestInput")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("MomentTestInput"), @backing_store.get("WithinLastTestInput")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
