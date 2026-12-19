# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Why a Provider's setup is `unsupportedProvider`: the problem found in its setup schema.
      class ProviderUnsupported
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

        # Why the app cannot take a Provider's setup schema; the console words each itself.
        def problem
          @backing_store.get("problem")
        end

        def problem=(value)
          @backing_store.set("problem", value)
        end

        # The property the problem concerns, absent when it concerns the schema as a whole.
        def property
          @backing_store.get("property")
        end

        def property=(value)
          @backing_store.set("property", value)
        end

        # Instantiates a new ProviderUnsupported and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a provider_unsupported
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ProviderUnsupported.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "problem" => ->(n) { @backing_store.set("problem", n.get_enum_value(Sphericon::Generated::Models::ProviderSchemaProblem)) },
            "property" => ->(n) { @backing_store.set("property", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("problem", @backing_store.get("problem"))
          writer.write_string_value("property", @backing_store.get("property"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
