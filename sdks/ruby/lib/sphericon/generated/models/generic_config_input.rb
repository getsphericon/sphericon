# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A sender of any Provider: the Channel, the Connection (absent for a Built-in provider such as the Test inbox) and string values checked against the Provider's use schema for the Channel's Capability. A refused value is reported at `config.values.<property>`.
      class GenericConfigInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The Channel the sender sends on.
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # The Connection the sender sends through; omitted for a Built-in provider.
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

        # The sender's fields, each a string, as the use schema for the Channel's Capability describes them.
        def values
          @backing_store.get("values")
        end

        def values=(value)
          @backing_store.set("values", value)
        end

        # Instantiates a new GenericConfigInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a generic_config_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          GenericConfigInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::IntegrationChannel)) },
            "connectionId" => ->(n) { @backing_store.set("connectionId", n.get_string_value) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::GenericConfigInputKind)) },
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
        end
      end
    end
  end
end
