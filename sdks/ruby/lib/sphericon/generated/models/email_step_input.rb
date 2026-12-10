# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Step that sends an email, as a request writes it
      class EmailStepInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The message's document of Email blocks (ADR 0218). The server checks it and the style and renders the body from them, the subject and the preview text in the same save; an invalid document, style or preview text refuses the whole save, naming the Step and every reason. Null is as omitted: a Step with nothing written yet.
        def doc
          @backing_store.get("doc")
        end

        def doc=(value)
          @backing_store.set("doc", value)
        end

        # The Step's id; omitted, the Step is given one
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # The Integration the Step sends through, of the email Channel; null or omitted is the Channel's default
        def integration_id
          @backing_store.get("integrationId")
        end

        def integration_id=(value)
          @backing_store.set("integrationId", value)
        end

        # The line an inbox shows after the subject; empty for none
        def preview_text
          @backing_store.get("previewText")
        end

        def preview_text=(value)
          @backing_store.set("previewText", value)
        end

        # The message's style. A Step is written whole: one written without a style takes the Workspace's Brand kit's as it is at that save
        def style
          @backing_store.get("style")
        end

        def style=(value)
          @backing_store.set("style", value)
        end

        # Email subject
        def subject
          @backing_store.get("subject")
        end

        def subject=(value)
          @backing_store.set("subject", value)
        end

        # The type property
        def type
          @backing_store.get("type")
        end

        def type=(value)
          @backing_store.set("type", value)
        end

        # Instantiates a new EmailStepInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a email_step_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          EmailStepInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "doc" => ->(n) { @backing_store.set("doc", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::EmailBlock.create_from_discriminator_value(pn) })) },
            "id" => ->(n) { @backing_store.set("id", n.get_guid_value) },
            "integrationId" => ->(n) { @backing_store.set("integrationId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "previewText" => ->(n) { @backing_store.set("previewText", n.get_string_value) },
            "style" => ->(n) { @backing_store.set("style", n.get_object_value(->(pn) { Sphericon::Generated::Models::MessageStyleInput.create_from_discriminator_value(pn) })) },
            "subject" => ->(n) { @backing_store.set("subject", n.get_string_value) },
            "type" => ->(n) { @backing_store.set("type", n.get_enum_value(Sphericon::Generated::Models::EmailStepInputType)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_collection_of_object_values("doc", @backing_store.get("doc"))
          writer.write_guid_value("id", @backing_store.get("id"))
          writer.write_object_value("integrationId", @backing_store.get("integrationId"))
          writer.write_string_value("previewText", @backing_store.get("previewText"))
          writer.write_object_value("style", @backing_store.get("style"))
          writer.write_string_value("subject", @backing_store.get("subject"))
          writer.write_enum_value("type", @backing_store.get("type"))
        end
      end
    end
  end
end
