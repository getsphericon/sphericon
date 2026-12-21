# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One effective ceiling: the lowest of the set and the reported value, the set one on a tie
      class ProviderLimitValue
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

        # The ceiling in messages; null means this window is not limited
        def limit
          @backing_store.get("limit")
        end

        def limit=(value)
          @backing_store.set("limit", value)
        end

        # Where the ceiling comes from; null when there is none
        def source
          @backing_store.get("source")
        end

        def source=(value)
          @backing_store.set("source", value)
        end

        # Instantiates a new ProviderLimitValue and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a provider_limit_value
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ProviderLimitValue.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "limit" => ->(n) { @backing_store.set("limit", n.get_object_value(->(pn) { Sphericon::Generated::Models::ProviderLimitValueLimit.create_from_discriminator_value(pn) })) },
            "source" => ->(n) { @backing_store.set("source", n.get_enum_value(Sphericon::Generated::Models::ProviderLimitSource)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("limit", @backing_store.get("limit"))
          writer.write_enum_value("source", @backing_store.get("source"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
