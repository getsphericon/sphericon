# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The answer to recording an Engagement tracking consent: what became of the observation and the consent that stands after it, with the id the consent is read by
      class RecordedEngagementTrackingConsent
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

        # The Destination's consent after the observation
        def consent
          @backing_store.get("consent")
        end

        def consent=(value)
          @backing_store.set("consent", value)
        end

        # The id of the consent that stands, read at the `Location` of the answer
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # Whether the observation set the consent
        def outcome
          @backing_store.get("outcome")
        end

        def outcome=(value)
          @backing_store.set("outcome", value)
        end

        # Instantiates a new RecordedEngagementTrackingConsent and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a recorded_engagement_tracking_consent
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          RecordedEngagementTrackingConsent.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "consent" => ->(n) { @backing_store.set("consent", n.get_object_value(->(pn) { Sphericon::Generated::Models::EngagementTrackingConsent.create_from_discriminator_value(pn) })) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "outcome" => ->(n) { @backing_store.set("outcome", n.get_enum_value(Sphericon::Generated::Models::EngagementTrackingOutcome)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("consent", @backing_store.get("consent"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_enum_value("outcome", @backing_store.get("outcome"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
