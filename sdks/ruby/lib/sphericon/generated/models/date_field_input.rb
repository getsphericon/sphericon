# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes BirthdayDateFieldInput, CustomFieldDateFieldInput
      class DateFieldInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type BirthdayDateFieldInput
        def birthday_date_field_input
          @backing_store.get("BirthdayDateFieldInput")
        end

        def birthday_date_field_input=(value)
          @backing_store.set("BirthdayDateFieldInput", value)
        end

        # Composed type representation for type CustomFieldDateFieldInput
        def custom_field_date_field_input
          @backing_store.get("CustomFieldDateFieldInput")
        end

        def custom_field_date_field_input=(value)
          @backing_store.set("CustomFieldDateFieldInput", value)
        end

        # Instantiates a new DateFieldInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a date_field_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = DateFieldInput.new
          mapping_value = parse_node.get_child_node("kind")&.get_string_value
          if mapping_value&.downcase == "birthday".downcase
            result.birthday_date_field_input = Sphericon::Generated::Models::BirthdayDateFieldInput.new
          elsif mapping_value&.downcase == "customField".downcase
            result.custom_field_date_field_input = Sphericon::Generated::Models::CustomFieldDateFieldInput.new
          else
            result.birthday_date_field_input = Sphericon::Generated::Models::BirthdayDateFieldInput.new
            result.custom_field_date_field_input = Sphericon::Generated::Models::CustomFieldDateFieldInput.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("BirthdayDateFieldInput"), @backing_store.get("CustomFieldDateFieldInput")) if @backing_store.get("BirthdayDateFieldInput") || @backing_store.get("CustomFieldDateFieldInput")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("BirthdayDateFieldInput"), @backing_store.get("CustomFieldDateFieldInput")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
