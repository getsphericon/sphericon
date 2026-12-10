# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      class ApiTokenInfo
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

        # The version of the API the token was created at and pins (ADR 0222): a request that sends no`Sphericon-Version` is answered at it
        def api_version
          @backing_store.get("apiVersion")
        end

        def api_version=(value)
          @backing_store.set("apiVersion", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The createdAt property
        def created_at
          @backing_store.get("createdAt")
        end

        def created_at=(value)
          @backing_store.set("createdAt", value)
        end

        # The expiresAt property
        def expires_at
          @backing_store.get("expiresAt")
        end

        def expires_at=(value)
          @backing_store.set("expiresAt", value)
        end

        # A primary key, written as a decimal string so JavaScript never rounds it. The formatmakes the Go servers parse it into an int64: a malformed id is refused as a 400 beforea handler runs. The pattern says the same in the contract, so a client (or a fuzzer) cantell a malformed id from a valid one without trying it: a key is positive and writtenwithout leading zeros, and eighteen digits is the most it reaches, so every id the schemaadmits fits an int64.
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # The lastUsedAt property
        def last_used_at
          @backing_store.get("lastUsedAt")
        end

        def last_used_at=(value)
          @backing_store.set("lastUsedAt", value)
        end

        # The name property
        def name
          @backing_store.get("name")
        end

        def name=(value)
          @backing_store.set("name", value)
        end

        # The revokedAt property
        def revoked_at
          @backing_store.get("revokedAt")
        end

        def revoked_at=(value)
          @backing_store.set("revokedAt", value)
        end

        # The scopes property
        def scopes
          @backing_store.get("scopes")
        end

        def scopes=(value)
          @backing_store.set("scopes", value)
        end

        # The updatedAt property
        def updated_at
          @backing_store.get("updatedAt")
        end

        def updated_at=(value)
          @backing_store.set("updatedAt", value)
        end

        # Instantiates a new ApiTokenInfo and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a api_token_info
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ApiTokenInfo.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "apiVersion" => ->(n) { @backing_store.set("apiVersion", n.get_enum_value(Sphericon::Generated::Models::ApiVersion)) },
            "createdAt" => ->(n) { @backing_store.set("createdAt", n.get_date_time_value) },
            "expiresAt" => ->(n) { @backing_store.set("expiresAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "lastUsedAt" => ->(n) { @backing_store.set("lastUsedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) },
            "revokedAt" => ->(n) { @backing_store.set("revokedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "scopes" => ->(n) { @backing_store.set("scopes", n.get_collection_of_enum_values(Sphericon::Generated::Models::ApiTokenScope)) },
            "updatedAt" => ->(n) { @backing_store.set("updatedAt", n.get_date_time_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("apiVersion", @backing_store.get("apiVersion"))
          writer.write_date_time_value("createdAt", @backing_store.get("createdAt"))
          writer.write_object_value("expiresAt", @backing_store.get("expiresAt"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_object_value("lastUsedAt", @backing_store.get("lastUsedAt"))
          writer.write_string_value("name", @backing_store.get("name"))
          writer.write_object_value("revokedAt", @backing_store.get("revokedAt"))
          writer.write_collection_of_enum_values("scopes", @backing_store.get("scopes"))
          writer.write_date_time_value("updatedAt", @backing_store.get("updatedAt"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
