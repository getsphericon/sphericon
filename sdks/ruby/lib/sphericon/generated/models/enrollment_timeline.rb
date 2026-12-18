# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # An Enrollment's recorded path and final state.
      class EnrollmentTimeline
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

        # The Event action that decided the exit or goal, when one did.
        def deciding_action
          @backing_store.get("decidingAction")
        end

        def deciding_action=(value)
          @backing_store.set("decidingAction", value)
        end

        # The endedAt property
        def ended_at
          @backing_store.get("endedAt")
        end

        def ended_at=(value)
          @backing_store.set("endedAt", value)
        end

        # Why an exited Enrollment stopped.
        def exit_reason
          @backing_store.get("exitReason")
        end

        def exit_reason=(value)
          @backing_store.set("exitReason", value)
        end

        # The failure category and any diagnostics from its HTTP Step.
        def failure
          @backing_store.get("failure")
        end

        def failure=(value)
          @backing_store.set("failure", value)
        end

        # The keyValue property
        def key_value
          @backing_store.get("keyValue")
        end

        def key_value=(value)
          @backing_store.set("keyValue", value)
        end

        # Where a Contact is in an Automation
        def progress_state
          @backing_store.get("progressState")
        end

        def progress_state=(value)
          @backing_store.set("progressState", value)
        end

        # The timeline property
        def timeline
          @backing_store.get("timeline")
        end

        def timeline=(value)
          @backing_store.set("timeline", value)
        end

        # Instantiates a new EnrollmentTimeline and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a enrollment_timeline
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          EnrollmentTimeline.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "decidingAction" => ->(n) { @backing_store.set("decidingAction", n.get_string_value) },
            "endedAt" => ->(n) { @backing_store.set("endedAt", n.get_date_time_value) },
            "exitReason" => ->(n) { @backing_store.set("exitReason", n.get_enum_value(Sphericon::Generated::Models::EnrollmentExitReason)) },
            "failure" => ->(n) { @backing_store.set("failure", n.get_object_value(->(pn) { Sphericon::Generated::Models::EnrollmentFailure.create_from_discriminator_value(pn) })) },
            "keyValue" => ->(n) { @backing_store.set("keyValue", n.get_string_value) },
            "progressState" => ->(n) { @backing_store.set("progressState", n.get_enum_value(Sphericon::Generated::Models::EnrollmentProgressState)) },
            "timeline" => ->(n) { @backing_store.set("timeline", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::EnrollmentTimelineStep.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("decidingAction", @backing_store.get("decidingAction"))
          writer.write_date_time_value("endedAt", @backing_store.get("endedAt"))
          writer.write_enum_value("exitReason", @backing_store.get("exitReason"))
          writer.write_object_value("failure", @backing_store.get("failure"))
          writer.write_string_value("keyValue", @backing_store.get("keyValue"))
          writer.write_enum_value("progressState", @backing_store.get("progressState"))
          writer.write_collection_of_object_values("timeline", @backing_store.get("timeline"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
