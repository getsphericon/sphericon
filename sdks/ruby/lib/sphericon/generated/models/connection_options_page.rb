# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      class ConnectionOptionsPage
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

        # The nextPageToken property
        def next_page_token
          @backing_store.get("nextPageToken")
        end

        def next_page_token=(value)
          @backing_store.set("nextPageToken", value)
        end

        # The options property
        def options
          @backing_store.get("options")
        end

        def options=(value)
          @backing_store.set("options", value)
        end

        # Instantiates a new ConnectionOptionsPage and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a connection_options_page
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ConnectionOptionsPage.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "nextPageToken" => ->(n) { @backing_store.set("nextPageToken", n.get_string_value) },
            "options" => ->(n) { @backing_store.set("options", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::ConnectionOption.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("nextPageToken", @backing_store.get("nextPageToken"))
          writer.write_collection_of_object_values("options", @backing_store.get("options"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
