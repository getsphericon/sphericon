# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Request body for recording consent collected outside sphericon
      class CreateConfirmationInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The brand the person agreed to hear from
        def brand
          @backing_store.get("brand")
        end

        def brand=(value)
          @backing_store.set("brand", value)
        end

        # The Channel the consent is for: `email` or `sms`. A Telegram chat is its own opt-in and takes none
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # What consented: an email address on `email`, a phone number with its country code on `sms` (stored in E.164)
        def destination
          @backing_store.get("destination")
        end

        def destination=(value)
          @backing_store.set("destination", value)
        end

        # When the person gave the consent; now when omitted. A time in the future is taken as now. Consent given before the destination last withdrew it changes nothing
        def occurred_at
          @backing_store.get("occurredAt")
        end

        def occurred_at=(value)
          @backing_store.set("occurredAt", value)
        end

        # Where the consent was collected: a form, a page, a checkout, a verification service
        def source
          @backing_store.get("source")
        end

        def source=(value)
          @backing_store.set("source", value)
        end

        # The consent wording the person was shown and agreed to
        def wording
          @backing_store.get("wording")
        end

        def wording=(value)
          @backing_store.set("wording", value)
        end

        # Instantiates a new CreateConfirmationInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a create_confirmation_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          CreateConfirmationInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "brand" => ->(n) { @backing_store.set("brand", n.get_string_value) },
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::ConsentChannel)) },
            "destination" => ->(n) { @backing_store.set("destination", n.get_string_value) },
            "occurredAt" => ->(n) { @backing_store.set("occurredAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "source" => ->(n) { @backing_store.set("source", n.get_string_value) },
            "wording" => ->(n) { @backing_store.set("wording", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("brand", @backing_store.get("brand"))
          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_string_value("destination", @backing_store.get("destination"))
          writer.write_object_value("occurredAt", @backing_store.get("occurredAt"))
          writer.write_string_value("source", @backing_store.get("source"))
          writer.write_string_value("wording", @backing_store.get("wording"))
        end
      end
    end
  end
end
