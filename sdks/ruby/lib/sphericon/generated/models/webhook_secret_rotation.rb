# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A started secret rotation. The new secret is shown here once.
      class WebhookSecretRotation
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

        # Until when the previous secret keeps signing beside the new one
        def previous_secret_expires_at
          @backing_store.get("previousSecretExpiresAt")
        end

        def previous_secret_expires_at=(value)
          @backing_store.set("previousSecretExpiresAt", value)
        end

        # The new signing secret. It is shown once: no read returns it afterwards.
        def secret
          @backing_store.get("secret")
        end

        def secret=(value)
          @backing_store.set("secret", value)
        end

        # When the rotation started
        def started_at
          @backing_store.get("startedAt")
        end

        def started_at=(value)
          @backing_store.set("startedAt", value)
        end

        # Instantiates a new WebhookSecretRotation and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a webhook_secret_rotation
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          WebhookSecretRotation.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "previousSecretExpiresAt" => ->(n) { @backing_store.set("previousSecretExpiresAt", n.get_date_time_value) },
            "secret" => ->(n) { @backing_store.set("secret", n.get_string_value) },
            "startedAt" => ->(n) { @backing_store.set("startedAt", n.get_date_time_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_date_time_value("previousSecretExpiresAt", @backing_store.get("previousSecretExpiresAt"))
          writer.write_string_value("secret", @backing_store.get("secret"))
          writer.write_date_time_value("startedAt", @backing_store.get("startedAt"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
