# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Selection and saved progress of a Connection's customer Import stream.
      class CustomerImportSettings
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

        # The mode property
        def mode
          @backing_store.get("mode")
        end

        def mode=(value)
          @backing_store.set("mode", value)
        end

        # Named string values declared by the Import stream.
        def parameters
          @backing_store.get("parameters")
        end

        def parameters=(value)
          @backing_store.set("parameters", value)
        end

        # Counts and status of the saved run.
        def progress
          @backing_store.get("progress")
        end

        def progress=(value)
          @backing_store.set("progress", value)
        end

        # The syncMode property
        def sync_mode
          @backing_store.get("syncMode")
        end

        def sync_mode=(value)
          @backing_store.set("syncMode", value)
        end

        # Instantiates a new CustomerImportSettings and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a customer_import_settings
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          CustomerImportSettings.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "fields" => ->(n) { @backing_store.set("fields", n.get_collection_of_primitive_values(String)) },
            "mode" => ->(n) { @backing_store.set("mode", n.get_enum_value(Sphericon::Generated::Models::CustomerImportMode)) },
            "parameters" => ->(n) { @backing_store.set("parameters", n.get_object_value(->(pn) { Sphericon::Generated::Models::ImportStreamParameters.create_from_discriminator_value(pn) })) },
            "progress" => ->(n) { @backing_store.set("progress", n.get_object_value(->(pn) { Sphericon::Generated::Models::CustomerImportPage.create_from_discriminator_value(pn) })) },
            "syncMode" => ->(n) { @backing_store.set("syncMode", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_collection_of_primitive_values("fields", @backing_store.get("fields"))
          writer.write_enum_value("mode", @backing_store.get("mode"))
          writer.write_object_value("parameters", @backing_store.get("parameters"))
          writer.write_object_value("progress", @backing_store.get("progress"))
          writer.write_string_value("syncMode", @backing_store.get("syncMode"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
