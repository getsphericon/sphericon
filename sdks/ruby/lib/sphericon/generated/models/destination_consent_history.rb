# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The Consent history of one Destination of the Contact's on a Channel, current or past
      class DestinationConsentHistory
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

        # Whether the Contact holds the Destination now: false for an address an Update replaced or a key a Merge dropped
        def current
          @backing_store.get("current")
        end

        def current=(value)
          @backing_store.set("current", value)
        end

        # The Destination: an email address, a number in E.164, a Telegram user id; null on `telegram` for facts of a Telegram user the Contact has no chat with and no row names
        def destination
          @backing_store.get("destination")
        end

        def destination=(value)
          @backing_store.set("destination", value)
        end

        # The Destination's facts in the order they occurred
        def entries
          @backing_store.get("entries")
        end

        def entries=(value)
          @backing_store.set("entries", value)
        end

        # Instantiates a new DestinationConsentHistory and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a destination_consent_history
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          DestinationConsentHistory.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "current" => ->(n) { @backing_store.set("current", n.get_boolean_value) },
            "destination" => ->(n) { @backing_store.set("destination", n.get_object_value(->(pn) { Sphericon::Generated::Models::DestinationConsentHistoryDestination.create_from_discriminator_value(pn) })) },
            "entries" => ->(n) { @backing_store.set("entries", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::ConsentHistoryEntry.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_boolean_value("current", @backing_store.get("current"))
          writer.write_object_value("destination", @backing_store.get("destination"))
          writer.write_collection_of_object_values("entries", @backing_store.get("entries"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
