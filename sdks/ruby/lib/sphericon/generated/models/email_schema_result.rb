# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The email's document and style described to an agent (ADR 0218): what it writes as `doc` and`style`
      class EmailSchemaResult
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

        # The JSON Schema (draft 2020-12) of the document: BlockNote's `Block[]` restricted to theEmail blocks, their props, inline content and styles
        def document
          @backing_store.get("document")
        end

        def document=(value)
          @backing_store.set("document", value)
        end

        # A valid document to start from
        def example
          @backing_store.get("example")
        end

        def example=(value)
          @backing_store.set("example", value)
        end

        # What the schemas leave to words: their custom formats (`link-url`, `image-url`,`variable-name`) and the limits of a document
        def rules
          @backing_store.get("rules")
        end

        def rules=(value)
          @backing_store.set("rules", value)
        end

        # The JSON Schema (draft 2020-12) of the message's style
        def style
          @backing_store.get("style")
        end

        def style=(value)
          @backing_store.set("style", value)
        end

        # Instantiates a new EmailSchemaResult and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a email_schema_result
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          EmailSchemaResult.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "document" => ->(n) { @backing_store.set("document", n.get_object_value(->(pn) { Sphericon::Generated::Models::JsonObject.create_from_discriminator_value(pn) })) },
            "example" => ->(n) { @backing_store.set("example", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::EmailBlock.create_from_discriminator_value(pn) })) },
            "rules" => ->(n) { @backing_store.set("rules", n.get_collection_of_primitive_values(String)) },
            "style" => ->(n) { @backing_store.set("style", n.get_object_value(->(pn) { Sphericon::Generated::Models::JsonObject.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("document", @backing_store.get("document"))
          writer.write_collection_of_object_values("example", @backing_store.get("example"))
          writer.write_collection_of_primitive_values("rules", @backing_store.get("rules"))
          writer.write_object_value("style", @backing_store.get("style"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
