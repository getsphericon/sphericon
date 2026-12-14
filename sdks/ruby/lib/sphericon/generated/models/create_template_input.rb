# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Request body for creating a template
      class CreateTemplateInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The message's document of Email blocks (ADR 0218). The server checks it and the style and renders the body from them, the subject and the preview text in the same save; an invalid document or style is a 400 with every reason and nothing is stored.
        def doc
          @backing_store.get("doc")
        end

        def doc=(value)
          @backing_store.set("doc", value)
        end

        # Template name
        def name
          @backing_store.get("name")
        end

        def name=(value)
          @backing_store.set("name", value)
        end

        # The line an inbox shows after the subject; empty for none
        def preview_text
          @backing_store.get("previewText")
        end

        def preview_text=(value)
          @backing_store.set("previewText", value)
        end

        # What the template is for; it cannot be changed afterwards
        def purpose
          @backing_store.get("purpose")
        end

        def purpose=(value)
          @backing_store.set("purpose", value)
        end

        # The message's style; without one the template takes the Workspace's Brand kit
        def style
          @backing_store.get("style")
        end

        def style=(value)
          @backing_store.set("style", value)
        end

        # Default subject line
        def subject
          @backing_store.get("subject")
        end

        def subject=(value)
          @backing_store.set("subject", value)
        end

        # Instantiates a new CreateTemplateInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a create_template_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          CreateTemplateInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "doc" => ->(n) { @backing_store.set("doc", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::EmailBlock.create_from_discriminator_value(pn) })) },
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) },
            "previewText" => ->(n) { @backing_store.set("previewText", n.get_string_value) },
            "purpose" => ->(n) { @backing_store.set("purpose", n.get_enum_value(Sphericon::Generated::Models::TemplatePurpose)) },
            "style" => ->(n) { @backing_store.set("style", n.get_object_value(->(pn) { Sphericon::Generated::Models::MessageStyleInput.create_from_discriminator_value(pn) })) },
            "subject" => ->(n) { @backing_store.set("subject", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_collection_of_object_values("doc", @backing_store.get("doc"))
          writer.write_string_value("name", @backing_store.get("name"))
          writer.write_string_value("previewText", @backing_store.get("previewText"))
          writer.write_enum_value("purpose", @backing_store.get("purpose"))
          writer.write_object_value("style", @backing_store.get("style"))
          writer.write_string_value("subject", @backing_store.get("subject"))
        end
      end
    end
  end
end
