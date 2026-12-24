# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One step of an automation's results: a Report day, or in a period longer than 92 days a week fromMonday, of which the first and the last may be cut by the period
      class AutomationResultsPoint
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

        # Enrollments that walked every step and ended in it
        def completed
          @backing_store.get("completed")
        end

        def completed=(value)
          @backing_store.set("completed", value)
        end

        # Enrollments that began: their triggering Event occurred in it
        def entered
          @backing_store.get("entered")
        end

        def entered=(value)
          @backing_store.set("entered", value)
        end

        # Enrollments that left early in it, for example after a matching exit event. Askipped send (no address, an opt-out from the Channel, a suppression) moves on instead.
        def exited
          @backing_store.get("exited")
        end

        def exited=(value)
          @backing_store.set("exited", value)
        end

        # Enrollments that ended in it on a step that failed
        def failed
          @backing_store.get("failed")
        end

        def failed=(value)
          @backing_store.set("failed", value)
        end

        # The first Report day, `YYYY-MM-DD`
        def from
          @backing_store.get("from")
        end

        def from=(value)
          @backing_store.set("from", value)
        end

        # Enrollments that ended in it because their goal event was recorded
        def goal_reached
          @backing_store.get("goalReached")
        end

        def goal_reached=(value)
          @backing_store.set("goalReached", value)
        end

        # The last Report day, included
        def to
          @backing_store.get("to")
        end

        def to=(value)
          @backing_store.set("to", value)
        end

        # Instantiates a new AutomationResultsPoint and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_results_point
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AutomationResultsPoint.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "completed" => ->(n) { @backing_store.set("completed", n.get_number_value) },
            "entered" => ->(n) { @backing_store.set("entered", n.get_number_value) },
            "exited" => ->(n) { @backing_store.set("exited", n.get_number_value) },
            "failed" => ->(n) { @backing_store.set("failed", n.get_number_value) },
            "from" => ->(n) { @backing_store.set("from", n.get_string_value) },
            "goalReached" => ->(n) { @backing_store.set("goalReached", n.get_number_value) },
            "to" => ->(n) { @backing_store.set("to", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("completed", @backing_store.get("completed"))
          writer.write_number_value("entered", @backing_store.get("entered"))
          writer.write_number_value("exited", @backing_store.get("exited"))
          writer.write_number_value("failed", @backing_store.get("failed"))
          writer.write_string_value("from", @backing_store.get("from"))
          writer.write_number_value("goalReached", @backing_store.get("goalReached"))
          writer.write_string_value("to", @backing_store.get("to"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
