# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Request body for looking up a Destination: the address travels in the body, never in a URL
      class LookupDestinationInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The Channel of the Destination; `email` when omitted
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # The Destination: an email address on `email`, a Telegram user id (digits) on `telegram`, a phone number with its country code on `sms` (matched in E.164)
        def destination
          @backing_store.get("destination")
        end

        def destination=(value)
          @backing_store.set("destination", value)
        end

        # Instantiates a new LookupDestinationInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("channel", Sphericon::Generated::Models::ConsentChannel[:Email])
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a lookup_destination_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          LookupDestinationInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::ConsentChannel)) },
            "destination" => ->(n) { @backing_store.set("destination", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_string_value("destination", @backing_store.get("destination"))
        end
      end
    end
  end
end
