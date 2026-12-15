# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One path of a Split over the version read
      class AutomationSplitPathFigures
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

        # Counted enrollments whose contact recorded the version's goal action within the Conversion window after leaving the Split, whatever the enrollment did afterwards. Absent when the version has no goal
        def conversions
          @backing_store.get("conversions")
        end

        def conversions=(value)
          @backing_store.set("conversions", value)
        end

        # Enrollments among them that left the Split at least the Conversion window ago: the ones read
        def counted
          @backing_store.get("counted")
        end

        def counted=(value)
          @backing_store.set("counted", value)
        end

        # Enrollments of the version that took the path
        def enrollments
          @backing_store.get("enrollments")
        end

        def enrollments=(value)
          @backing_store.set("enrollments", value)
        end

        # The path's id, the same in every version that has it
        def path_id
          @backing_store.get("pathId")
        end

        def path_id=(value)
          @backing_store.set("pathId", value)
        end

        # Instantiates a new AutomationSplitPathFigures and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_split_path_figures
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AutomationSplitPathFigures.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "conversions" => ->(n) { @backing_store.set("conversions", n.get_number_value) },
            "counted" => ->(n) { @backing_store.set("counted", n.get_number_value) },
            "enrollments" => ->(n) { @backing_store.set("enrollments", n.get_number_value) },
            "pathId" => ->(n) { @backing_store.set("pathId", n.get_guid_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("conversions", @backing_store.get("conversions"))
          writer.write_number_value("counted", @backing_store.get("counted"))
          writer.write_number_value("enrollments", @backing_store.get("enrollments"))
          writer.write_guid_value("pathId", @backing_store.get("pathId"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
