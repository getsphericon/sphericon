# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Contact's consent on one Channel it has, or had, a Destination on
      class ChannelConsent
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

        # The Channel
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # The Destination's Confirmation; null when it holds none
        def confirmation
          @backing_store.get("confirmation")
        end

        def confirmation=(value)
          @backing_store.set("confirmation", value)
        end

        # The Destination: the lower-cased email address on `email`, the number in E.164 on `sms`, on `telegram` the Telegram user id of the chat that fares best; null when the Contact has none on the Channel now and only its history is read
        def destination
          @backing_store.get("destination")
        end

        def destination=(value)
          @backing_store.set("destination", value)
        end

        # The Engagement tracking consent of each of the Contact's Destinations on the Channel: on `telegram` the Telegram user of each of its chats
        def engagement_tracking
          @backing_store.get("engagementTracking")
        end

        def engagement_tracking=(value)
          @backing_store.set("engagementTracking", value)
        end

        # The Consent history of each Destination whose consent rows or consent Events name it, the current one first, then past ones by their latest fact
        def history
          @backing_store.get("history")
        end

        def history=(value)
          @backing_store.set("history", value)
        end

        # Every opt-out that stands on the Destination, one per Sending source, whatever the state: an opt-out of one Automation is listed though the state reads `may_receive`
        def opt_outs
          @backing_store.get("optOuts")
        end

        def opt_outs=(value)
          @backing_store.set("optOuts", value)
        end

        # The opt-out that puts the Destination in `opted_out`: of `everything`, else of `broadcasts`; null in every other state
        def opted_out_by
          @backing_store.get("optedOutBy")
        end

        def opted_out_by=(value)
          @backing_store.set("optedOutBy", value)
        end

        # The Destination's standing as a Broadcast meets it; `none` on an entry of history only
        def state
          @backing_store.get("state")
        end

        def state=(value)
          @backing_store.set("state", value)
        end

        # The Suppression standing on the Destination; null when none stands
        def suppression
          @backing_store.get("suppression")
        end

        def suppression=(value)
          @backing_store.set("suppression", value)
        end

        # Instantiates a new ChannelConsent and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a channel_consent
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ChannelConsent.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::ChannelStateChannel)) },
            "confirmation" => ->(n) { @backing_store.set("confirmation", n.get_object_value(->(pn) { Sphericon::Generated::Models::DestinationConfirmation.create_from_discriminator_value(pn) })) },
            "destination" => ->(n) { @backing_store.set("destination", n.get_object_value(->(pn) { Sphericon::Generated::Models::ChannelConsentDestination.create_from_discriminator_value(pn) })) },
            "engagementTracking" => ->(n) { @backing_store.set("engagementTracking", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::EngagementTrackingConsent.create_from_discriminator_value(pn) })) },
            "history" => ->(n) { @backing_store.set("history", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::DestinationConsentHistory.create_from_discriminator_value(pn) })) },
            "optOuts" => ->(n) { @backing_store.set("optOuts", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::StandingOptOut.create_from_discriminator_value(pn) })) },
            "optedOutBy" => ->(n) { @backing_store.set("optedOutBy", n.get_object_value(->(pn) { Sphericon::Generated::Models::StandingOptOut.create_from_discriminator_value(pn) })) },
            "state" => ->(n) { @backing_store.set("state", n.get_enum_value(Sphericon::Generated::Models::ChannelState)) },
            "suppression" => ->(n) { @backing_store.set("suppression", n.get_object_value(->(pn) { Sphericon::Generated::Models::DestinationSuppression.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_object_value("confirmation", @backing_store.get("confirmation"))
          writer.write_object_value("destination", @backing_store.get("destination"))
          writer.write_collection_of_object_values("engagementTracking", @backing_store.get("engagementTracking"))
          writer.write_collection_of_object_values("history", @backing_store.get("history"))
          writer.write_collection_of_object_values("optOuts", @backing_store.get("optOuts"))
          writer.write_object_value("optedOutBy", @backing_store.get("optedOutBy"))
          writer.write_enum_value("state", @backing_store.get("state"))
          writer.write_object_value("suppression", @backing_store.get("suppression"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
