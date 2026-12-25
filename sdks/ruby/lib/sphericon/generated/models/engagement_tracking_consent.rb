# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The Engagement tracking consent of one Destination on one Channel (ADR 0120)
      class EngagementTrackingConsent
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

        # Whether a grant was given through a link of a Captured message: it then holds only for sends that a Test inbox captures
        def captured_grant
          @backing_store.get("capturedGrant")
        end

        def captured_grant=(value)
          @backing_store.set("capturedGrant", value)
        end

        # The Channel
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # Normalized destination: the lower-cased email address on `email`, the number in E.164 on `sms`, the Telegram user id on `telegram`
        def destination
          @backing_store.get("destination")
        end

        def destination=(value)
          @backing_store.set("destination", value)
        end

        # Whether the Destination's opens and clicks are tracked: what the consent says, else the Workspace's default
        def effective
          @backing_store.get("effective")
        end

        def effective=(value)
          @backing_store.set("effective", value)
        end

        # Who recorded the consent; null while none is recorded
        def provenance
          @backing_store.get("provenance")
        end

        def provenance=(value)
          @backing_store.set("provenance", value)
        end

        # The consent recorded, or `default` where none is
        def state
          @backing_store.get("state")
        end

        def state=(value)
          @backing_store.set("state", value)
        end

        # When the consent last changed; null while none is recorded
        def updated_at
          @backing_store.get("updatedAt")
        end

        def updated_at=(value)
          @backing_store.set("updatedAt", value)
        end

        # Instantiates a new EngagementTrackingConsent and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a engagement_tracking_consent
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          EngagementTrackingConsent.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "capturedGrant" => ->(n) { @backing_store.set("capturedGrant", n.get_boolean_value) },
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::EngagementTrackingChannel)) },
            "destination" => ->(n) { @backing_store.set("destination", n.get_string_value) },
            "effective" => ->(n) { @backing_store.set("effective", n.get_enum_value(Sphericon::Generated::Models::EngagementTrackingDecision)) },
            "provenance" => ->(n) { @backing_store.set("provenance", n.get_enum_value(Sphericon::Generated::Models::EngagementTrackingProvenance)) },
            "state" => ->(n) { @backing_store.set("state", n.get_enum_value(Sphericon::Generated::Models::EngagementTrackingReading)) },
            "updatedAt" => ->(n) { @backing_store.set("updatedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_boolean_value("capturedGrant", @backing_store.get("capturedGrant"))
          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_string_value("destination", @backing_store.get("destination"))
          writer.write_enum_value("effective", @backing_store.get("effective"))
          writer.write_enum_value("provenance", @backing_store.get("provenance"))
          writer.write_enum_value("state", @backing_store.get("state"))
          writer.write_object_value("updatedAt", @backing_store.get("updatedAt"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
