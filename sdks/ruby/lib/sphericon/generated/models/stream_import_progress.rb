# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # What the run has applied up to its last committed page.
      class StreamImportProgress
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

        # Contacts created, or Events recorded.
        def created
          @backing_store.get("created")
        end

        def created=(value)
          @backing_store.set("created", value)
        end

        # Order operations processed.
        def processed
          @backing_store.get("processed")
        end

        def processed=(value)
          @backing_store.set("processed", value)
        end

        # Records left out.
        def skipped
          @backing_store.get("skipped")
        end

        def skipped=(value)
          @backing_store.set("skipped", value)
        end

        # Contacts updated.
        def updated
          @backing_store.get("updated")
        end

        def updated=(value)
          @backing_store.set("updated", value)
        end

        # Instantiates a new StreamImportProgress and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a stream_import_progress
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          StreamImportProgress.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "created" => ->(n) { @backing_store.set("created", n.get_number_value) },
            "processed" => ->(n) { @backing_store.set("processed", n.get_number_value) },
            "skipped" => ->(n) { @backing_store.set("skipped", n.get_number_value) },
            "updated" => ->(n) { @backing_store.set("updated", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("created", @backing_store.get("created"))
          writer.write_number_value("processed", @backing_store.get("processed"))
          writer.write_number_value("skipped", @backing_store.get("skipped"))
          writer.write_number_value("updated", @backing_store.get("updated"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
