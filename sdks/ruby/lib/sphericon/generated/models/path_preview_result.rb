# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      class PathPreviewResult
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

        # The keyValue property
        def key_value
          @backing_store.get("keyValue")
        end

        def key_value=(value)
          @backing_store.set("keyValue", value)
        end

        # The nextOccurrence property
        def next_occurrence
          @backing_store.get("nextOccurrence")
        end

        def next_occurrence=(value)
          @backing_store.set("nextOccurrence", value)
        end

        # The steps property
        def steps
          @backing_store.get("steps")
        end

        def steps=(value)
          @backing_store.set("steps", value)
        end

        # Instantiates a new PathPreviewResult and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a path_preview_result
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          PathPreviewResult.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "keyValue" => ->(n) { @backing_store.set("keyValue", n.get_string_value) },
            "nextOccurrence" => ->(n) { @backing_store.set("nextOccurrence", n.get_date_time_value) },
            "steps" => ->(n) { @backing_store.set("steps", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::PathPreviewStep.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("keyValue", @backing_store.get("keyValue"))
          writer.write_date_time_value("nextOccurrence", @backing_store.get("nextOccurrence"))
          writer.write_collection_of_object_values("steps", @backing_store.get("steps"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
