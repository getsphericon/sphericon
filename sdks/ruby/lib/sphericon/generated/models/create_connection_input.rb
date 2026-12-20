# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Authorize a Provider account and save its first sender in one write. Later senders of the account are added with `POST /integrations`.
      class CreateConnectionInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Write-only account settings. Field names come from the installed Provider manifest.
        def authorization
          @backing_store.get("authorization")
        end

        def authorization=(value)
          @backing_store.set("authorization", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (400).
        def name
          @backing_store.get("name")
        end

        def name=(value)
          @backing_store.set("name", value)
        end

        # The providerId property
        def provider_id
          @backing_store.get("providerId")
        end

        def provider_id=(value)
          @backing_store.set("providerId", value)
        end

        # The first sender of a new account: a sender whose Connection is the account the request creates.
        def sender
          @backing_store.get("sender")
        end

        def sender=(value)
          @backing_store.set("sender", value)
        end

        # Instantiates a new CreateConnectionInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a create_connection_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          CreateConnectionInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "authorization" => ->(n) { @backing_store.set("authorization", n.get_object_value(->(pn) { Sphericon::Generated::Models::ConnectionSettings.create_from_discriminator_value(pn) })) },
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) },
            "providerId" => ->(n) { @backing_store.set("providerId", n.get_string_value) },
            "sender" => ->(n) { @backing_store.set("sender", n.get_object_value(->(pn) { Sphericon::Generated::Models::ConnectionFirstSenderInput.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("authorization", @backing_store.get("authorization"))
          writer.write_string_value("name", @backing_store.get("name"))
          writer.write_string_value("providerId", @backing_store.get("providerId"))
          writer.write_object_value("sender", @backing_store.get("sender"))
        end
      end
    end
  end
end
