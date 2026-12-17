# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The settings and callback setup outcome for a Connection-backed SMS sender.
      class ConnectedSmsConfig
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

        # The callbacksSet property
        def callbacks_set
          @backing_store.get("callbacksSet")
        end

        def callbacks_set=(value)
          @backing_store.set("callbacksSet", value)
        end

        # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
        def connection_id
          @backing_store.get("connectionId")
        end

        def connection_id=(value)
          @backing_store.set("connectionId", value)
        end

        # The upstream settings that determine the available resources.
        def dependencies
          @backing_store.get("dependencies")
        end

        def dependencies=(value)
          @backing_store.set("dependencies", value)
        end

        # The sender identifier declared by the SMS Provider.
        def from
          @backing_store.get("from")
        end

        def from=(value)
          @backing_store.set("from", value)
        end

        # The kind property
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # Instantiates a new ConnectedSmsConfig and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a connected_sms_config
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ConnectedSmsConfig.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "callbacksSet" => ->(n) { @backing_store.set("callbacksSet", n.get_boolean_value) },
            "connectionId" => ->(n) { @backing_store.set("connectionId", n.get_string_value) },
            "dependencies" => ->(n) { @backing_store.set("dependencies", n.get_object_value(->(pn) { Sphericon::Generated::Models::IntegrationOptionDependencies.create_from_discriminator_value(pn) })) },
            "from" => ->(n) { @backing_store.set("from", n.get_string_value) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::ConnectedSmsConfigKind)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_boolean_value("callbacksSet", @backing_store.get("callbacksSet"))
          writer.write_string_value("connectionId", @backing_store.get("connectionId"))
          writer.write_object_value("dependencies", @backing_store.get("dependencies"))
          writer.write_string_value("from", @backing_store.get("from"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
