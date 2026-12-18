# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The object that needs attention, by `type`.
      class AttentionObject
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

        # The Channel the Broadcast sends on.
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # The affected input's stable id.
        def input_id
          @backing_store.get("inputId")
        end

        def input_id=(value)
          @backing_store.set("inputId", value)
        end

        # The affected input's name.
        def input_name
          @backing_store.get("inputName")
        end

        def input_name=(value)
          @backing_store.set("inputName", value)
        end

        # The platform it receives from.
        def platform
          @backing_store.get("platform")
        end

        def platform=(value)
          @backing_store.set("platform", value)
        end

        # The type property
        def type
          @backing_store.get("type")
        end

        def type=(value)
          @backing_store.set("type", value)
        end

        # Instantiates a new AttentionObject and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a attention_object
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AttentionObject.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::BroadcastChannel)) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "inputId" => ->(n) { @backing_store.set("inputId", n.get_string_value) },
            "inputName" => ->(n) { @backing_store.set("inputName", n.get_string_value) },
            "platform" => ->(n) { @backing_store.set("platform", n.get_string_value) },
            "type" => ->(n) { @backing_store.set("type", n.get_enum_value(Sphericon::Generated::Models::AttentionObjectType)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_string_value("inputId", @backing_store.get("inputId"))
          writer.write_string_value("inputName", @backing_store.get("inputName"))
          writer.write_string_value("platform", @backing_store.get("platform"))
          writer.write_enum_value("type", @backing_store.get("type"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
