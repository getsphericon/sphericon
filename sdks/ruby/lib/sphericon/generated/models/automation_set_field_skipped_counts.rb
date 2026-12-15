# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # How many times a Set field step was skipped, by reason
      class AutomationSetFieldSkippedCounts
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

        # The field is gone from the catalogue, or its type changed since the version was published
        def no_field
          @backing_store.get("noField")
        end

        def no_field=(value)
          @backing_store.set("noField", value)
        end

        # The `event` the Enrollment began with lacked the property
        def no_property
          @backing_store.get("noProperty")
        end

        def no_property=(value)
          @backing_store.set("noProperty", value)
        end

        # The field's type does not read the value copied
        def type_mismatch
          @backing_store.get("typeMismatch")
        end

        def type_mismatch=(value)
          @backing_store.set("typeMismatch", value)
        end

        # Instantiates a new AutomationSetFieldSkippedCounts and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_set_field_skipped_counts
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AutomationSetFieldSkippedCounts.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "noField" => ->(n) { @backing_store.set("noField", n.get_number_value) },
            "noProperty" => ->(n) { @backing_store.set("noProperty", n.get_number_value) },
            "typeMismatch" => ->(n) { @backing_store.set("typeMismatch", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("noField", @backing_store.get("noField"))
          writer.write_number_value("noProperty", @backing_store.get("noProperty"))
          writer.write_number_value("typeMismatch", @backing_store.get("typeMismatch"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
