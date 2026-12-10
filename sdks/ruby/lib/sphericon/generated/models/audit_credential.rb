# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The credential an audited change was made with, which tells an agent from a person
      class AuditCredential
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

        # The host of an Agent connection client's id, known only when that id is the URL of a Client ID Metadata Document; null for a dynamically registered client and any other credential
        def client_host
          @backing_store.get("clientHost")
        end

        def client_host=(value)
          @backing_store.set("clientHost", value)
        end

        # An Agent connection's client name, as the client declared it when the entry was written; null for any other credential
        def client_name
          @backing_store.get("clientName")
        end

        def client_name=(value)
          @backing_store.set("clientName", value)
        end

        # What the actor acted with; a Personal token and an Agent connection act as their User
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # The token's id; null for a session
        def token_id
          @backing_store.get("tokenId")
        end

        def token_id=(value)
          @backing_store.set("tokenId", value)
        end

        # Name snapshot of the token taken when the entry was written; null for a session
        def token_name
          @backing_store.get("tokenName")
        end

        def token_name=(value)
          @backing_store.set("tokenName", value)
        end

        # Instantiates a new AuditCredential and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a audit_credential
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AuditCredential.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "clientHost" => ->(n) { @backing_store.set("clientHost", n.get_object_value(->(pn) { Sphericon::Generated::Models::AuditCredentialClientHost.create_from_discriminator_value(pn) })) },
            "clientName" => ->(n) { @backing_store.set("clientName", n.get_object_value(->(pn) { Sphericon::Generated::Models::AuditCredentialClientName.create_from_discriminator_value(pn) })) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::AuditCredentialKind)) },
            "tokenId" => ->(n) { @backing_store.set("tokenId", n.get_object_value(->(pn) { Sphericon::Generated::Models::AuditCredentialTokenId.create_from_discriminator_value(pn) })) },
            "tokenName" => ->(n) { @backing_store.set("tokenName", n.get_object_value(->(pn) { Sphericon::Generated::Models::AuditCredentialTokenName.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("clientHost", @backing_store.get("clientHost"))
          writer.write_object_value("clientName", @backing_store.get("clientName"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_object_value("tokenId", @backing_store.get("tokenId"))
          writer.write_object_value("tokenName", @backing_store.get("tokenName"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
