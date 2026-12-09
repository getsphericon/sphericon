# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The occurrence of a yearly date Trigger an Enrollment was made for: its anniversary year
      class YearlyEnrollmentOccurrence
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

        # The recurrence property
        def recurrence
          @backing_store.get("recurrence")
        end

        def recurrence=(value)
          @backing_store.set("recurrence", value)
        end

        # The anniversary year: the year of the date the Trigger's offset counts from
        def year
          @backing_store.get("year")
        end

        def year=(value)
          @backing_store.set("year", value)
        end

        # Instantiates a new YearlyEnrollmentOccurrence and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a yearly_enrollment_occurrence
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          YearlyEnrollmentOccurrence.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "recurrence" => ->(n) { @backing_store.set("recurrence", n.get_enum_value(Sphericon::Generated::Models::YearlyEnrollmentOccurrenceRecurrence)) },
            "year" => ->(n) { @backing_store.set("year", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("recurrence", @backing_store.get("recurrence"))
          writer.write_number_value("year", @backing_store.get("year"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
