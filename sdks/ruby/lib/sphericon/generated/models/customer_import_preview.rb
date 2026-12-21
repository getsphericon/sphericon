# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      class CustomerImportPreview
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

        # The fields property
        def fields
          @backing_store.get("fields")
        end

        def fields=(value)
          @backing_store.set("fields", value)
        end

        # The nextPageToken property
        def next_page_token
          @backing_store.get("nextPageToken")
        end

        def next_page_token=(value)
          @backing_store.set("nextPageToken", value)
        end

        # Selection and saved progress of a Connection's customer Import stream.
        def settings
          @backing_store.get("settings")
        end

        def settings=(value)
          @backing_store.set("settings", value)
        end

        # Instantiates a new CustomerImportPreview and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a customer_import_preview
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          CustomerImportPreview.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "fields" => ->(n) { @backing_store.set("fields", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::CustomerImportField.create_from_discriminator_value(pn) })) },
            "nextPageToken" => ->(n) { @backing_store.set("nextPageToken", n.get_string_value) },
            "settings" => ->(n) { @backing_store.set("settings", n.get_object_value(->(pn) { Sphericon::Generated::Models::CustomerImportSettings.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_collection_of_object_values("fields", @backing_store.get("fields"))
          writer.write_string_value("nextPageToken", @backing_store.get("nextPageToken"))
          writer.write_object_value("settings", @backing_store.get("settings"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
