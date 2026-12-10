# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      class CreateApiTokenInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The expiresAt property
        def expires_at
          @backing_store.get("expiresAt")
        end

        def expires_at=(value)
          @backing_store.set("expiresAt", value)
        end

        # What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (422).
        def name
          @backing_store.get("name")
        end

        def name=(value)
          @backing_store.set("name", value)
        end

        # The scopes property
        def scopes
          @backing_store.get("scopes")
        end

        def scopes=(value)
          @backing_store.set("scopes", value)
        end

        # Instantiates a new CreateApiTokenInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a create_api_token_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          CreateApiTokenInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "expiresAt" => ->(n) { @backing_store.set("expiresAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) },
            "scopes" => ->(n) { @backing_store.set("scopes", n.get_collection_of_enum_values(Sphericon::Generated::Models::ApiTokenScope)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("expiresAt", @backing_store.get("expiresAt"))
          writer.write_string_value("name", @backing_store.get("name"))
          writer.write_collection_of_enum_values("scopes", @backing_store.get("scopes"))
        end
      end
    end
  end
end
