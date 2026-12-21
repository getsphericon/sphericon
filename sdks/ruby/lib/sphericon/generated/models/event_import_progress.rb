# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Progress committed for a single historical Event stream.
      class EventImportProgress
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

        # The recorded property
        def recorded
          @backing_store.get("recorded")
        end

        def recorded=(value)
          @backing_store.set("recorded", value)
        end

        # The skipped property
        def skipped
          @backing_store.get("skipped")
        end

        def skipped=(value)
          @backing_store.set("skipped", value)
        end

        # The started property
        def started
          @backing_store.get("started")
        end

        def started=(value)
          @backing_store.set("started", value)
        end

        # Instantiates a new EventImportProgress and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a event_import_progress
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          EventImportProgress.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "complete" => ->(n) { @backing_store.set("complete", n.get_boolean_value) },
            "failed" => ->(n) { @backing_store.set("failed", n.get_boolean_value) },
            "recorded" => ->(n) { @backing_store.set("recorded", n.get_number_value) },
            "skipped" => ->(n) { @backing_store.set("skipped", n.get_number_value) },
            "started" => ->(n) { @backing_store.set("started", n.get_boolean_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_boolean_value("complete", @backing_store.get("complete"))
          writer.write_boolean_value("failed", @backing_store.get("failed"))
          writer.write_number_value("recorded", @backing_store.get("recorded"))
          writer.write_number_value("skipped", @backing_store.get("skipped"))
          writer.write_boolean_value("started", @backing_store.get("started"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
