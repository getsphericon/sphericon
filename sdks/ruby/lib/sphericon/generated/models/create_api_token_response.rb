# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      class CreateApiTokenResponse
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

        # The token property
        def token
          @backing_store.get("token")
        end

        def token=(value)
          @backing_store.set("token", value)
        end

        # The tokenInfo property
        def token_info
          @backing_store.get("tokenInfo")
        end

        def token_info=(value)
          @backing_store.set("tokenInfo", value)
        end

        # Instantiates a new CreateApiTokenResponse and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a create_api_token_response
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          CreateApiTokenResponse.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "token" => ->(n) { @backing_store.set("token", n.get_string_value) },
            "tokenInfo" => ->(n) { @backing_store.set("tokenInfo", n.get_object_value(->(pn) { Sphericon::Generated::Models::ApiTokenInfo.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("token", @backing_store.get("token"))
          writer.write_object_value("tokenInfo", @backing_store.get("tokenInfo"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
