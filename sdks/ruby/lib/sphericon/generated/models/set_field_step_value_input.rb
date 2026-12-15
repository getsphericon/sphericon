# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes SetFieldClearInput, SetFieldLiteralInput, SetFieldStepPropertyInput
      class SetFieldStepValueInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type SetFieldClearInput
        def set_field_clear_input
          @backing_store.get("SetFieldClearInput")
        end

        def set_field_clear_input=(value)
          @backing_store.set("SetFieldClearInput", value)
        end

        # Composed type representation for type SetFieldLiteralInput
        def set_field_literal_input
          @backing_store.get("SetFieldLiteralInput")
        end

        def set_field_literal_input=(value)
          @backing_store.set("SetFieldLiteralInput", value)
        end

        # Composed type representation for type SetFieldStepPropertyInput
        def set_field_step_property_input
          @backing_store.get("SetFieldStepPropertyInput")
        end

        def set_field_step_property_input=(value)
          @backing_store.set("SetFieldStepPropertyInput", value)
        end

        # Instantiates a new SetFieldStepValueInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a set_field_step_value_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = SetFieldStepValueInput.new
          mapping_value = parse_node.get_child_node("kind")&.get_string_value
          if mapping_value&.downcase == "clear".downcase
            result.set_field_clear_input = Sphericon::Generated::Models::SetFieldClearInput.new
          elsif mapping_value&.downcase == "literal".downcase
            result.set_field_literal_input = Sphericon::Generated::Models::SetFieldLiteralInput.new
          elsif mapping_value&.downcase == "property".downcase
            result.set_field_step_property_input = Sphericon::Generated::Models::SetFieldStepPropertyInput.new
          else
            result.set_field_clear_input = Sphericon::Generated::Models::SetFieldClearInput.new
            result.set_field_literal_input = Sphericon::Generated::Models::SetFieldLiteralInput.new
            result.set_field_step_property_input = Sphericon::Generated::Models::SetFieldStepPropertyInput.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("SetFieldClearInput"), @backing_store.get("SetFieldLiteralInput"), @backing_store.get("SetFieldStepPropertyInput")) if @backing_store.get("SetFieldClearInput") || @backing_store.get("SetFieldLiteralInput") || @backing_store.get("SetFieldStepPropertyInput")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("SetFieldClearInput"), @backing_store.get("SetFieldLiteralInput"), @backing_store.get("SetFieldStepPropertyInput")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
