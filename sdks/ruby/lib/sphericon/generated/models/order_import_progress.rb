# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Saved progress for a Connection's historical order import.
      class OrderImportProgress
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

        # The complete property
        def complete
          @backing_store.get("complete")
        end

        def complete=(value)
          @backing_store.set("complete", value)
        end

        # The failed property
        def failed
          @backing_store.get("failed")
        end

        def failed=(value)
          @backing_store.set("failed", value)
        end

        # Named string values declared by the Import stream.
        def parameters
          @backing_store.get("parameters")
        end

        def parameters=(value)
          @backing_store.set("parameters", value)
        end

        # The processed property
        def processed
          @backing_store.get("processed")
        end

        def processed=(value)
          @backing_store.set("processed", value)
        end

        # The started property
        def started
          @backing_store.get("started")
        end

        def started=(value)
          @backing_store.set("started", value)
        end

        # The saved sync mode. Empty before a run is started.
        def sync_mode
          @backing_store.get("syncMode")
        end

        def sync_mode=(value)
          @backing_store.set("syncMode", value)
        end

        # Instantiates a new OrderImportProgress and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a order_import_progress
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          OrderImportProgress.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "complete" => ->(n) { @backing_store.set("complete", n.get_boolean_value) },
            "failed" => ->(n) { @backing_store.set("failed", n.get_boolean_value) },
            "parameters" => ->(n) { @backing_store.set("parameters", n.get_object_value(->(pn) { Sphericon::Generated::Models::ImportStreamParameters.create_from_discriminator_value(pn) })) },
            "processed" => ->(n) { @backing_store.set("processed", n.get_number_value) },
            "started" => ->(n) { @backing_store.set("started", n.get_boolean_value) },
            "syncMode" => ->(n) { @backing_store.set("syncMode", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_boolean_value("complete", @backing_store.get("complete"))
          writer.write_boolean_value("failed", @backing_store.get("failed"))
          writer.write_object_value("parameters", @backing_store.get("parameters"))
          writer.write_number_value("processed", @backing_store.get("processed"))
          writer.write_boolean_value("started", @backing_store.get("started"))
          writer.write_string_value("syncMode", @backing_store.get("syncMode"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
