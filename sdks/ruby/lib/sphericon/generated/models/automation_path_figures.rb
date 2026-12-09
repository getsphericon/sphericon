# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The enrollments that took one path of a fork, over every version that had it
      class AutomationPathFigures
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

        # Enrollments that took the path
        def enrollments
          @backing_store.get("enrollments")
        end

        def enrollments=(value)
          @backing_store.set("enrollments", value)
        end

        # Enrollments among them that ended because their goal event was recorded
        def goal_reached
          @backing_store.get("goalReached")
        end

        def goal_reached=(value)
          @backing_store.set("goalReached", value)
        end

        # The path's id, the same in every version
        def path_id
          @backing_store.get("pathId")
        end

        def path_id=(value)
          @backing_store.set("pathId", value)
        end

        # The fork's Step id, the same in every version
        def step_id
          @backing_store.get("stepId")
        end

        def step_id=(value)
          @backing_store.set("stepId", value)
        end

        # Instantiates a new AutomationPathFigures and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_path_figures
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AutomationPathFigures.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "enrollments" => ->(n) { @backing_store.set("enrollments", n.get_number_value) },
            "goalReached" => ->(n) { @backing_store.set("goalReached", n.get_number_value) },
            "pathId" => ->(n) { @backing_store.set("pathId", n.get_guid_value) },
            "stepId" => ->(n) { @backing_store.set("stepId", n.get_guid_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("enrollments", @backing_store.get("enrollments"))
          writer.write_number_value("goalReached", @backing_store.get("goalReached"))
          writer.write_guid_value("pathId", @backing_store.get("pathId"))
          writer.write_guid_value("stepId", @backing_store.get("stepId"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
