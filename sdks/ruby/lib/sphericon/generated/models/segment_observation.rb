# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Observation of the current Segment Trigger. Present while that Trigger is active.
      class SegmentObservation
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

        # The most recent reset after an observation gap longer than 24 hours.
        def gap_at
          @backing_store.get("gapAt")
        end

        def gap_at=(value)
          @backing_store.set("gapAt", value)
        end

        # Last completed observation. Unset while the initial baseline is being established.
        def observed_at
          @backing_store.get("observedAt")
        end

        def observed_at=(value)
          @backing_store.set("observedAt", value)
        end

        # When this active observation started.
        def started_at
          @backing_store.get("startedAt")
        end

        def started_at=(value)
          @backing_store.set("startedAt", value)
        end

        # Instantiates a new SegmentObservation and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a segment_observation
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SegmentObservation.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "gapAt" => ->(n) { @backing_store.set("gapAt", n.get_date_time_value) },
            "observedAt" => ->(n) { @backing_store.set("observedAt", n.get_date_time_value) },
            "startedAt" => ->(n) { @backing_store.set("startedAt", n.get_date_time_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_date_time_value("gapAt", @backing_store.get("gapAt"))
          writer.write_date_time_value("observedAt", @backing_store.get("observedAt"))
          writer.write_date_time_value("startedAt", @backing_store.get("startedAt"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
