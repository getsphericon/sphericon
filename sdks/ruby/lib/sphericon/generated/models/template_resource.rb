# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Reusable email template
      class TemplateResource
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

        # Every author of a change to the template's name or content since it was made, earliest first (ADR 0132): a template is never approved, so its authors outlast the Schedules of the broadcasts that copy it
        def authors
          @backing_store.get("authors")
        end

        def authors=(value)
          @backing_store.set("authors", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # HTML body with Liquid merge tags: the server's render of `doc` in `style` with `previewText` as its preheader, empty while `doc` is null
        def body
          @backing_store.get("body")
        end

        def body=(value)
          @backing_store.set("body", value)
        end

        # Creation timestamp
        def created_at
          @backing_store.get("createdAt")
        end

        def created_at=(value)
          @backing_store.set("createdAt", value)
        end

        # The message's document of Email blocks the body is rendered from (ADR 0218); null while nothing is written
        def doc
          @backing_store.get("doc")
        end

        def doc=(value)
          @backing_store.set("doc", value)
        end

        # Unique identifier
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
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

        # What the template is for, fixed when it was created
        def purpose
          @backing_store.get("purpose")
        end

        def purpose=(value)
          @backing_store.set("purpose", value)
        end

        # The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match`
        def revision
          @backing_store.get("revision")
        end

        def revision=(value)
          @backing_store.set("revision", value)
        end

        # The message's style, copied from the Brand kit when the template was made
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

        # Last update timestamp
        def updated_at
          @backing_store.get("updatedAt")
        end

        def updated_at=(value)
          @backing_store.set("updatedAt", value)
        end

        # Instantiates a new TemplateResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a template_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          TemplateResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "authors" => ->(n) { @backing_store.set("authors", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::Author.create_from_discriminator_value(pn) })) },
            "body" => ->(n) { @backing_store.set("body", n.get_string_value) },
            "createdAt" => ->(n) { @backing_store.set("createdAt", n.get_date_time_value) },
            "doc" => ->(n) { @backing_store.set("doc", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::EmailBlock.create_from_discriminator_value(pn) })) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) },
            "previewText" => ->(n) { @backing_store.set("previewText", n.get_string_value) },
            "purpose" => ->(n) { @backing_store.set("purpose", n.get_enum_value(Sphericon::Generated::Models::TemplatePurpose)) },
            "revision" => ->(n) { @backing_store.set("revision", n.get_number_value) },
            "style" => ->(n) { @backing_store.set("style", n.get_object_value(->(pn) { Sphericon::Generated::Models::MessageStyle.create_from_discriminator_value(pn) })) },
            "subject" => ->(n) { @backing_store.set("subject", n.get_string_value) },
            "updatedAt" => ->(n) { @backing_store.set("updatedAt", n.get_date_time_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_collection_of_object_values("authors", @backing_store.get("authors"))
          writer.write_string_value("body", @backing_store.get("body"))
          writer.write_date_time_value("createdAt", @backing_store.get("createdAt"))
          writer.write_collection_of_object_values("doc", @backing_store.get("doc"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_string_value("name", @backing_store.get("name"))
          writer.write_string_value("previewText", @backing_store.get("previewText"))
          writer.write_enum_value("purpose", @backing_store.get("purpose"))
          writer.write_number_value("revision", @backing_store.get("revision"))
          writer.write_object_value("style", @backing_store.get("style"))
          writer.write_string_value("subject", @backing_store.get("subject"))
          writer.write_date_time_value("updatedAt", @backing_store.get("updatedAt"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
