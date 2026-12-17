# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      class ConnectedSesConfig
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

        # The compatible property
        def compatible
          @backing_store.get("compatible")
        end

        def compatible=(value)
          @backing_store.set("compatible", value)
        end

        # The configurationSet property
        def configuration_set
          @backing_store.get("configurationSet")
        end

        def configuration_set=(value)
          @backing_store.set("configurationSet", value)
        end

        # The configurationSetMissing property
        def configuration_set_missing
          @backing_store.get("configurationSetMissing")
        end

        def configuration_set_missing=(value)
          @backing_store.set("configurationSetMissing", value)
        end

        # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
        def connection_id
          @backing_store.get("connectionId")
        end

        def connection_id=(value)
          @backing_store.set("connectionId", value)
        end

        # The from property
        def from
          @backing_store.get("from")
        end

        def from=(value)
          @backing_store.set("from", value)
        end

        # The fromName property
        def from_name
          @backing_store.get("fromName")
        end

        def from_name=(value)
          @backing_store.set("fromName", value)
        end

        # The kind property
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # Instantiates a new ConnectedSesConfig and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a connected_ses_config
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ConnectedSesConfig.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "compatible" => ->(n) { @backing_store.set("compatible", n.get_boolean_value) },
            "configurationSet" => ->(n) { @backing_store.set("configurationSet", n.get_object_value(->(pn) { Sphericon::Generated::Models::SesConfigurationSetName.create_from_discriminator_value(pn) })) },
            "configurationSetMissing" => ->(n) { @backing_store.set("configurationSetMissing", n.get_boolean_value) },
            "connectionId" => ->(n) { @backing_store.set("connectionId", n.get_string_value) },
            "from" => ->(n) { @backing_store.set("from", n.get_string_value) },
            "fromName" => ->(n) { @backing_store.set("fromName", n.get_string_value) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::ConnectedSesConfigKind)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_boolean_value("compatible", @backing_store.get("compatible"))
          writer.write_object_value("configurationSet", @backing_store.get("configurationSet"))
          writer.write_boolean_value("configurationSetMissing", @backing_store.get("configurationSetMissing"))
          writer.write_string_value("connectionId", @backing_store.get("connectionId"))
          writer.write_string_value("from", @backing_store.get("from"))
          writer.write_string_value("fromName", @backing_store.get("fromName"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
