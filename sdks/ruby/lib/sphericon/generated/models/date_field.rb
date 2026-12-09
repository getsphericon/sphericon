# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes BirthdayDateField, CustomFieldDateField
      class DateField
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type BirthdayDateField
        def birthday_date_field
          @backing_store.get("BirthdayDateField")
        end

        def birthday_date_field=(value)
          @backing_store.set("BirthdayDateField", value)
        end

        # Composed type representation for type CustomFieldDateField
        def custom_field_date_field
          @backing_store.get("CustomFieldDateField")
        end

        def custom_field_date_field=(value)
          @backing_store.set("CustomFieldDateField", value)
        end

        # Instantiates a new DateField and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a date_field
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = DateField.new
          mapping_value = parse_node.get_child_node("kind")&.get_string_value
          if mapping_value&.downcase == "birthday".downcase
            result.birthday_date_field = Sphericon::Generated::Models::BirthdayDateField.new
          elsif mapping_value&.downcase == "customField".downcase
            result.custom_field_date_field = Sphericon::Generated::Models::CustomFieldDateField.new
          else
            result.birthday_date_field = Sphericon::Generated::Models::BirthdayDateField.new
            result.custom_field_date_field = Sphericon::Generated::Models::CustomFieldDateField.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("BirthdayDateField"), @backing_store.get("CustomFieldDateField")) if @backing_store.get("BirthdayDateField") || @backing_store.get("CustomFieldDateField")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("BirthdayDateField"), @backing_store.get("CustomFieldDateField")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
