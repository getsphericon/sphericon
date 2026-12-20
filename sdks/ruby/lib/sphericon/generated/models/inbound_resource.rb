# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The Inbound adapter an Integration reads its callbacks with, as saved
      class InboundResource
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # The adapter's name, as the Provider's manifest in the provider catalog lists it
        def adapter
          @backing_store.get("adapter")
        end

        def adapter=(value)
          @backing_store.set("adapter", value)
        end

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The names of the secret fields that are rotating: their old value is still accepted
        def secrets_retiring
          @backing_store.get("secretsRetiring")
        end

        def secrets_retiring=(value)
          @backing_store.set("secretsRetiring", value)
        end

        # The names of the secret fields that have a saved value, which no read shows
        def secrets_set
          @backing_store.get("secretsSet")
        end

        def secrets_set=(value)
          @backing_store.set("secretsSet", value)
        end

        # The settings that are not secrets, by field name
        def values
          @backing_store.get("values")
        end

        def values=(value)
          @backing_store.set("values", value)
        end

        # Instantiates a new InboundResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a inbound_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          InboundResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "adapter" => ->(n) { @backing_store.set("adapter", n.get_string_value) },
            "secretsRetiring" => ->(n) { @backing_store.set("secretsRetiring", n.get_collection_of_primitive_values(String)) },
            "secretsSet" => ->(n) { @backing_store.set("secretsSet", n.get_collection_of_primitive_values(String)) },
            "values" => ->(n) { @backing_store.set("values", n.get_object_value(->(pn) { Sphericon::Generated::Models::InboundValues.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("adapter", @backing_store.get("adapter"))
          writer.write_collection_of_primitive_values("secretsRetiring", @backing_store.get("secretsRetiring"))
          writer.write_collection_of_primitive_values("secretsSet", @backing_store.get("secretsSet"))
          writer.write_object_value("values", @backing_store.get("values"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
