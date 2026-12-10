# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Everything the app holds about one Destination, whether or not a Contact holds it: the state the send path acts on
      class DestinationState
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

        # The Channel of the Destination
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # The Confirmation the Destination holds; null when it has none
        def confirmation
          @backing_store.get("confirmation")
        end

        def confirmation=(value)
          @backing_store.set("confirmation", value)
        end

        # The Destination as it is stored: the lower-cased email address, the Telegram user id, or the phone number in E.164
        def destination
          @backing_store.get("destination")
        end

        def destination=(value)
          @backing_store.set("destination", value)
        end

        # The Engagement tracking consent, `default` where none is recorded
        def engagement_tracking
          @backing_store.get("engagementTracking")
        end

        def engagement_tracking=(value)
          @backing_store.set("engagementTracking", value)
        end

        # The Suppression that stands; null when none does. A suppressed Destination receives nothing from any surface
        def suppression
          @backing_store.get("suppression")
        end

        def suppression=(value)
          @backing_store.set("suppression", value)
        end

        # Every opt-out that stands, by Sending source; empty when there is none
        def unsubscribes
          @backing_store.get("unsubscribes")
        end

        def unsubscribes=(value)
          @backing_store.set("unsubscribes", value)
        end

        # Instantiates a new DestinationState and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a destination_state
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          DestinationState.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::ConsentChannel)) },
            "confirmation" => ->(n) { @backing_store.set("confirmation", n.get_object_value(->(pn) { Sphericon::Generated::Models::ConfirmationResource.create_from_discriminator_value(pn) })) },
            "destination" => ->(n) { @backing_store.set("destination", n.get_string_value) },
            "engagementTracking" => ->(n) { @backing_store.set("engagementTracking", n.get_object_value(->(pn) { Sphericon::Generated::Models::EngagementTrackingConsent.create_from_discriminator_value(pn) })) },
            "suppression" => ->(n) { @backing_store.set("suppression", n.get_object_value(->(pn) { Sphericon::Generated::Models::SuppressionResource.create_from_discriminator_value(pn) })) },
            "unsubscribes" => ->(n) { @backing_store.set("unsubscribes", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::UnsubscribeResource.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_object_value("confirmation", @backing_store.get("confirmation"))
          writer.write_string_value("destination", @backing_store.get("destination"))
          writer.write_object_value("engagementTracking", @backing_store.get("engagementTracking"))
          writer.write_object_value("suppression", @backing_store.get("suppression"))
          writer.write_collection_of_object_values("unsubscribes", @backing_store.get("unsubscribes"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
