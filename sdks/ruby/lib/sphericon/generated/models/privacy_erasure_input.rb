# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The person a Privacy request erases. The address travels in the body: no address is ever put in a URL (ADR 0222, ADR 0330).
      class PrivacyErasureInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # The email address or the phone number, as typed: a value with an `@` is read as an emailaddress, any other as a phone number with its country code (`+1 415 555 0100`). One that isneither is refused (400).
        def address
          @backing_store.get("address")
        end

        def address=(value)
          @backing_store.set("address", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Instantiates a new PrivacyErasureInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a privacy_erasure_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          PrivacyErasureInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "address" => ->(n) { @backing_store.set("address", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("address", @backing_store.get("address"))
        end
      end
    end
  end
end
