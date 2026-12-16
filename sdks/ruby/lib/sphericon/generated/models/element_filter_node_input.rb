# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes ElementFilterInput, ElementPropertyLeafInput
      class ElementFilterNodeInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type ElementFilterInput
        def element_filter_input
          @backing_store.get("ElementFilterInput")
        end

        def element_filter_input=(value)
          @backing_store.set("ElementFilterInput", value)
        end

        # Composed type representation for type ElementPropertyLeafInput
        def element_property_leaf_input
          @backing_store.get("ElementPropertyLeafInput")
        end

        def element_property_leaf_input=(value)
          @backing_store.set("ElementPropertyLeafInput", value)
        end

        # Instantiates a new ElementFilterNodeInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a element_filter_node_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = ElementFilterNodeInput.new
          mapping_value = parse_node.get_child_node("kind")&.get_string_value
          if mapping_value&.downcase == "group".downcase
            result.element_filter_input = Sphericon::Generated::Models::ElementFilterInput.new
          elsif mapping_value&.downcase == "property".downcase
            result.element_property_leaf_input = Sphericon::Generated::Models::ElementPropertyLeafInput.new
          else
            result.element_filter_input = Sphericon::Generated::Models::ElementFilterInput.new
            result.element_property_leaf_input = Sphericon::Generated::Models::ElementPropertyLeafInput.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("ElementFilterInput"), @backing_store.get("ElementPropertyLeafInput")) if @backing_store.get("ElementFilterInput") || @backing_store.get("ElementPropertyLeafInput")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("ElementFilterInput"), @backing_store.get("ElementPropertyLeafInput")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
