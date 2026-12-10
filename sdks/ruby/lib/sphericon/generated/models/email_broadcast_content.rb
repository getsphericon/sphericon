# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Email's content of a Broadcast as stored
      class EmailBroadcastContent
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

        # HTML body with Liquid merge tags: the server's render of `doc` in `style` with `previewText` as its preheader, empty while `doc` is null
        def body
          @backing_store.get("body")
        end

        def body=(value)
          @backing_store.set("body", value)
        end

        # The Channel the content is for
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # The message's document of Email blocks the body is rendered from (ADR 0218); null while nothing is written
        def doc
          @backing_store.get("doc")
        end

        def doc=(value)
          @backing_store.set("doc", value)
        end

        # Sender email address (defaults to the integration's)
        def from_email
          @backing_store.get("fromEmail")
        end

        def from_email=(value)
          @backing_store.set("fromEmail", value)
        end

        # Sender display name (defaults to the integration's)
        def from_name
          @backing_store.get("fromName")
        end

        def from_name=(value)
          @backing_store.set("fromName", value)
        end

        # The line an inbox shows after the subject; empty for none
        def preview_text
          @backing_store.get("previewText")
        end

        def preview_text=(value)
          @backing_store.set("previewText", value)
        end

        # The message's style, copied from the Brand kit when the broadcast was made
        def style
          @backing_store.get("style")
        end

        def style=(value)
          @backing_store.set("style", value)
        end

        # Email subject line
        def subject
          @backing_store.get("subject")
        end

        def subject=(value)
          @backing_store.set("subject", value)
        end

        # Instantiates a new EmailBroadcastContent and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a email_broadcast_content
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          EmailBroadcastContent.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "body" => ->(n) { @backing_store.set("body", n.get_string_value) },
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::EmailBroadcastContentChannel)) },
            "doc" => ->(n) { @backing_store.set("doc", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::EmailBlock.create_from_discriminator_value(pn) })) },
            "fromEmail" => ->(n) { @backing_store.set("fromEmail", n.get_object_value(->(pn) { Sphericon::Generated::Models::EmailAddress.create_from_discriminator_value(pn) })) },
            "fromName" => ->(n) { @backing_store.set("fromName", n.get_object_value(->(pn) { Sphericon::Generated::Models::EmailBroadcastContentFromName.create_from_discriminator_value(pn) })) },
            "previewText" => ->(n) { @backing_store.set("previewText", n.get_string_value) },
            "style" => ->(n) { @backing_store.set("style", n.get_object_value(->(pn) { Sphericon::Generated::Models::MessageStyle.create_from_discriminator_value(pn) })) },
            "subject" => ->(n) { @backing_store.set("subject", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("body", @backing_store.get("body"))
          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_collection_of_object_values("doc", @backing_store.get("doc"))
          writer.write_object_value("fromEmail", @backing_store.get("fromEmail"))
          writer.write_object_value("fromName", @backing_store.get("fromName"))
          writer.write_string_value("previewText", @backing_store.get("previewText"))
          writer.write_object_value("style", @backing_store.get("style"))
          writer.write_string_value("subject", @backing_store.get("subject"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
