# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes SetFieldClear, SetFieldLiteral, SetFieldStepProperty
      class SetFieldStepValue
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type SetFieldClear
        def set_field_clear
          @backing_store.get("SetFieldClear")
        end

        def set_field_clear=(value)
          @backing_store.set("SetFieldClear", value)
        end

        # Composed type representation for type SetFieldLiteral
        def set_field_literal
          @backing_store.get("SetFieldLiteral")
        end

        def set_field_literal=(value)
          @backing_store.set("SetFieldLiteral", value)
        end

        # Composed type representation for type SetFieldStepProperty
        def set_field_step_property
          @backing_store.get("SetFieldStepProperty")
        end

        def set_field_step_property=(value)
          @backing_store.set("SetFieldStepProperty", value)
        end

        # Instantiates a new SetFieldStepValue and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a set_field_step_value
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = SetFieldStepValue.new
          mapping_value = parse_node.get_child_node("kind")&.get_string_value
          if mapping_value&.downcase == "clear".downcase
            result.set_field_clear = Sphericon::Generated::Models::SetFieldClear.new
          elsif mapping_value&.downcase == "literal".downcase
            result.set_field_literal = Sphericon::Generated::Models::SetFieldLiteral.new
          elsif mapping_value&.downcase == "property".downcase
            result.set_field_step_property = Sphericon::Generated::Models::SetFieldStepProperty.new
          else
            result.set_field_clear = Sphericon::Generated::Models::SetFieldClear.new
            result.set_field_literal = Sphericon::Generated::Models::SetFieldLiteral.new
            result.set_field_step_property = Sphericon::Generated::Models::SetFieldStepProperty.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("SetFieldClear"), @backing_store.get("SetFieldLiteral"), @backing_store.get("SetFieldStepProperty")) if @backing_store.get("SetFieldClear") || @backing_store.get("SetFieldLiteral") || @backing_store.get("SetFieldStepProperty")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("SetFieldClear"), @backing_store.get("SetFieldLiteral"), @backing_store.get("SetFieldStepProperty")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
