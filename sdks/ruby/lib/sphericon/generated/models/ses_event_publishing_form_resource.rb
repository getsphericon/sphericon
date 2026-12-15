# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # SES's event-publishing form as saved
      class SesEventPublishingFormResource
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

        # The form property
        def form
          @backing_store.get("form")
        end

        def form=(value)
          @backing_store.set("form", value)
        end

        # The secret settings that are rotating: a retiring value is still accepted beside the current one
        def secrets_retiring
          @backing_store.get("secretsRetiring")
        end

        def secrets_retiring=(value)
          @backing_store.set("secretsRetiring", value)
        end

        # The secret settings that have a stored value, which no read shows
        def secrets_set
          @backing_store.get("secretsSet")
        end

        def secrets_set=(value)
          @backing_store.set("secretsSet", value)
        end

        # The HTTP basic auth user name
        def user
          @backing_store.get("user")
        end

        def user=(value)
          @backing_store.set("user", value)
        end

        # Instantiates a new SesEventPublishingFormResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a ses_event_publishing_form_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SesEventPublishingFormResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "form" => ->(n) { @backing_store.set("form", n.get_enum_value(Sphericon::Generated::Models::SesEventPublishingFormResourceForm)) },
            "secretsRetiring" => ->(n) { @backing_store.set("secretsRetiring", n.get_collection_of_enum_values(Sphericon::Generated::Models::SesEventPublishingSecret)) },
            "secretsSet" => ->(n) { @backing_store.set("secretsSet", n.get_collection_of_enum_values(Sphericon::Generated::Models::SesEventPublishingSecret)) },
            "user" => ->(n) { @backing_store.set("user", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("form", @backing_store.get("form"))
          writer.write_collection_of_enum_values("secretsRetiring", @backing_store.get("secretsRetiring"))
          writer.write_collection_of_enum_values("secretsSet", @backing_store.get("secretsSet"))
          writer.write_string_value("user", @backing_store.get("user"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
