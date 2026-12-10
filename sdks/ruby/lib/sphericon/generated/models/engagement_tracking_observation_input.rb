# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One Engagement tracking observation of a contact's Destination
      class EngagementTrackingObservationInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # When the person gave or refused the consent; now when omitted. A grant may not be in the future; a refusal dated in the future is taken as now
        def occurred_at
          @backing_store.get("occurredAt")
        end

        def occurred_at=(value)
          @backing_store.set("occurredAt", value)
        end

        # Whether the person agreed to have their opens and clicks tracked, or refused
        def state
          @backing_store.get("state")
        end

        def state=(value)
          @backing_store.set("state", value)
        end

        # Instantiates a new EngagementTrackingObservationInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a engagement_tracking_observation_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          EngagementTrackingObservationInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "occurredAt" => ->(n) { @backing_store.set("occurredAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "state" => ->(n) { @backing_store.set("state", n.get_enum_value(Sphericon::Generated::Models::EngagementTrackingState)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("occurredAt", @backing_store.get("occurredAt"))
          writer.write_enum_value("state", @backing_store.get("state"))
        end
      end
    end
  end
end
