# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes OnceEnrollmentOccurrence, YearlyEnrollmentOccurrence
      class EnrollmentOccurrence
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type OnceEnrollmentOccurrence
        def once_enrollment_occurrence
          @backing_store.get("OnceEnrollmentOccurrence")
        end

        def once_enrollment_occurrence=(value)
          @backing_store.set("OnceEnrollmentOccurrence", value)
        end

        # Composed type representation for type YearlyEnrollmentOccurrence
        def yearly_enrollment_occurrence
          @backing_store.get("YearlyEnrollmentOccurrence")
        end

        def yearly_enrollment_occurrence=(value)
          @backing_store.set("YearlyEnrollmentOccurrence", value)
        end

        # Instantiates a new EnrollmentOccurrence and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a enrollment_occurrence
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = EnrollmentOccurrence.new
          mapping_value = parse_node.get_child_node("recurrence")&.get_string_value
          if mapping_value&.downcase == "once".downcase
            result.once_enrollment_occurrence = Sphericon::Generated::Models::OnceEnrollmentOccurrence.new
          elsif mapping_value&.downcase == "yearly".downcase
            result.yearly_enrollment_occurrence = Sphericon::Generated::Models::YearlyEnrollmentOccurrence.new
          else
            result.once_enrollment_occurrence = Sphericon::Generated::Models::OnceEnrollmentOccurrence.new
            result.yearly_enrollment_occurrence = Sphericon::Generated::Models::YearlyEnrollmentOccurrence.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("OnceEnrollmentOccurrence"), @backing_store.get("YearlyEnrollmentOccurrence")) if @backing_store.get("OnceEnrollmentOccurrence") || @backing_store.get("YearlyEnrollmentOccurrence")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("OnceEnrollmentOccurrence"), @backing_store.get("YearlyEnrollmentOccurrence")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
