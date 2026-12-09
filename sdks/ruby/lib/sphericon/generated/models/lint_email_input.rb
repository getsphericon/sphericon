# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The message to lint
      class LintEmailInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The email's document: BlockNote's `Block[]` restricted to the Email blocks, as the JSONSchema `email_schema` returns describes it. It is checked and rendered to HTML with the styleand the preview text as a save would, then linted. A document or a style that cannot berendered is an error finding with the reason.
        def doc
          @backing_store.get("doc")
        end

        def doc=(value)
          @backing_store.set("doc", value)
        end

        # The sender email address the message goes out with (a Broadcast's `fromEmail`, else itsintegration's), checked as a sender: a no-reply address is a warning. Leave it out for aTemplate, whose sender is chosen when it is sent.
        def from_email
          @backing_store.get("fromEmail")
        end

        def from_email=(value)
          @backing_store.set("fromEmail", value)
        end

        # The preview text: the line an inbox shows after the subject, with Liquid merge tags. The bodycarries it as its first, hidden element, which the lint reads as the preheader
        def preview_text
          @backing_store.get("previewText")
        end

        def preview_text=(value)
          @backing_store.set("previewText", value)
        end

        # The message's style. Left out, the Workspace's Brand kit's: what a save without one takes
        def style
          @backing_store.get("style")
        end

        def style=(value)
          @backing_store.set("style", value)
        end

        # Subject line, with Liquid merge tags
        def subject
          @backing_store.get("subject")
        end

        def subject=(value)
          @backing_store.set("subject", value)
        end

        # Instantiates a new LintEmailInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a lint_email_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          LintEmailInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "doc" => ->(n) { @backing_store.set("doc", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::EmailBlock.create_from_discriminator_value(pn) })) },
            "fromEmail" => ->(n) { @backing_store.set("fromEmail", n.get_string_value) },
            "previewText" => ->(n) { @backing_store.set("previewText", n.get_string_value) },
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
          writer.write_string_value("fromEmail", @backing_store.get("fromEmail"))
          writer.write_string_value("previewText", @backing_store.get("previewText"))
          writer.write_object_value("style", @backing_store.get("style"))
          writer.write_string_value("subject", @backing_store.get("subject"))
        end
      end
    end
  end
end
