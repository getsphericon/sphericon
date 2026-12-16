# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A link to one email address's Preference page, for a button in your own product
      class PreferenceLinkResource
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

        # When the link stops opening the page, 24 hours after it is made
        def expires_at
          @backing_store.get("expiresAt")
        end

        def expires_at=(value)
          @backing_store.set("expiresAt", value)
        end

        # The link to put behind your button. The token is shown only here: treat the link as a secret until it lapses.
        def url
          @backing_store.get("url")
        end

        def url=(value)
          @backing_store.set("url", value)
        end

        # Instantiates a new PreferenceLinkResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a preference_link_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          PreferenceLinkResource.new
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
