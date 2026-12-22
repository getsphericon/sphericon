# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A started Key rotation, with the Integration as it stands under the new key
      class IntegrationKeyRotation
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

        # The id of the rotation, as `keyRotationId`
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # The Integration under its new key: its `hookUrl` is the one to paste into the provider
        def integration
          @backing_store.get("integration")
        end

        def integration=(value)
          @backing_store.set("integration", value)
        end

        # Until when the previous hook URL keeps accepting callbacks
        def previous_key_expires_at
          @backing_store.get("previousKeyExpiresAt")
        end

        def previous_key_expires_at=(value)
          @backing_store.set("previousKeyExpiresAt", value)
        end

        # When the rotation started
        def started_at
          @backing_store.get("startedAt")
        end

        def started_at=(value)
          @backing_store.set("startedAt", value)
        end

        # Instantiates a new IntegrationKeyRotation and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a integration_key_rotation
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          IntegrationKeyRotation.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "integration" => ->(n) { @backing_store.set("integration", n.get_object_value(->(pn) { Sphericon::Generated::Models::IntegrationResource.create_from_discriminator_value(pn) })) },
            "previousKeyExpiresAt" => ->(n) { @backing_store.set("previousKeyExpiresAt", n.get_date_time_value) },
            "startedAt" => ->(n) { @backing_store.set("startedAt", n.get_date_time_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_object_value("integration", @backing_store.get("integration"))
          writer.write_date_time_value("previousKeyExpiresAt", @backing_store.get("previousKeyExpiresAt"))
          writer.write_date_time_value("startedAt", @backing_store.get("startedAt"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
