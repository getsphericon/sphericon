# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # What one Record opt-out step did in the current period, over every version that had it
      class AutomationOptOutFigures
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

        # Enrollments whose Contact the Step opted out, or found opted out already; one whose opt-out covered the Automation itself is counted here, as the Step completes and the Enrollment ends as exited
        def done
          @backing_store.get("done")
        end

        def done=(value)
          @backing_store.set("done", value)
        end

        # The skips by reason
        def skipped
          @backing_store.get("skipped")
        end

        def skipped=(value)
          @backing_store.set("skipped", value)
        end

        # Enrollments the Step skipped, the sum of `skipped`
        def skipped_total
          @backing_store.get("skippedTotal")
        end

        def skipped_total=(value)
          @backing_store.set("skippedTotal", value)
        end

        # The Record opt-out step's id, the same in every version
        def step_id
          @backing_store.get("stepId")
        end

        def step_id=(value)
          @backing_store.set("stepId", value)
        end

        # Instantiates a new AutomationOptOutFigures and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_opt_out_figures
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AutomationOptOutFigures.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "done" => ->(n) { @backing_store.set("done", n.get_number_value) },
            "skipped" => ->(n) { @backing_store.set("skipped", n.get_object_value(->(pn) { Sphericon::Generated::Models::AutomationOptOutSkippedCounts.create_from_discriminator_value(pn) })) },
            "skippedTotal" => ->(n) { @backing_store.set("skippedTotal", n.get_number_value) },
            "stepId" => ->(n) { @backing_store.set("stepId", n.get_guid_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("done", @backing_store.get("done"))
          writer.write_object_value("skipped", @backing_store.get("skipped"))
          writer.write_number_value("skippedTotal", @backing_store.get("skippedTotal"))
          writer.write_guid_value("stepId", @backing_store.get("stepId"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
