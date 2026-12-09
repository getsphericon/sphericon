# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Telegram start link: the person who opens it and presses Start binds their chat to the contact it was issued for. The link works once.
      class TelegramStartLinkResource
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

        # When the link lapses, 30 days after it is issued
        def expires_at
          @backing_store.get("expiresAt")
        end

        def expires_at=(value)
          @backing_store.set("expiresAt", value)
        end

        # `https://t.me/<bot>?start=<token>`. The token is shown only here: treat the link as a secret until it is used.
        def url
          @backing_store.get("url")
        end

        def url=(value)
          @backing_store.set("url", value)
        end

        # Instantiates a new TelegramStartLinkResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a telegram_start_link_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          TelegramStartLinkResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "expiresAt" => ->(n) { @backing_store.set("expiresAt", n.get_date_time_value) },
            "url" => ->(n) { @backing_store.set("url", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_date_time_value("expiresAt", @backing_store.get("expiresAt"))
          writer.write_string_value("url", @backing_store.get("url"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
