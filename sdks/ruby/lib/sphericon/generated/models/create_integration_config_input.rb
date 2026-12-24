# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Sender settings submitted on creation, discriminated by `kind`.
      class CreateIntegrationConfigInput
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

        # The Channel the sender sends on.
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # The Connection the sender sends through.
        def connection_id
          @backing_store.get("connectionId")
        end

        def connection_id=(value)
          @backing_store.set("connectionId", value)
        end

        # The kind property
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # The Provider's id, as the provider catalog names it.
        def provider_id
          @backing_store.get("providerId")
        end

        def provider_id=(value)
          @backing_store.set("providerId", value)
        end

        # The sender's fields, each a string, as the use schema for the Channel's Capability describes them. A refused value is reported at `config.values.<property>`. A read leaves out the secrets (`writeOnly` in the schema); an edit that leaves one blank keeps the saved one.
        def values
          @backing_store.get("values")
        end

        def values=(value)
          @backing_store.set("values", value)
        end

        # Instantiates a new CreateIntegrationConfigInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a create_integration_config_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          CreateIntegrationConfigInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::IntegrationChannel)) },
            "connectionId" => ->(n) { @backing_store.set("connectionId", n.get_string_value) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::CreateIntegrationConfigInputKind)) },
            "providerId" => ->(n) { @backing_store.set("providerId", n.get_string_value) },
            "values" => ->(n) { @backing_store.set("values", n.get_object_value(->(pn) { Sphericon::Generated::Models::SenderValues.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_string_value("connectionId", @backing_store.get("connectionId"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_string_value("providerId", @backing_store.get("providerId"))
          writer.write_object_value("values", @backing_store.get("values"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
