# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Telegram's content of a Broadcast as stored
      class TelegramBroadcastContent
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

        # The link buttons under the message, one per row, in order
        def buttons
          @backing_store.get("buttons")
        end

        def buttons=(value)
          @backing_store.set("buttons", value)
        end

        # The Channel the content is for
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # The https image sent with the message, its caption being the text; null for a text message
        def image_url
          @backing_store.get("imageUrl")
        end

        def image_url=(value)
          @backing_store.set("imageUrl", value)
        end

        # Whether a link in the text unfolds a preview
        def link_preview
          @backing_store.get("linkPreview")
        end

        def link_preview=(value)
          @backing_store.set("linkPreview", value)
        end

        # The message text in Telegram's HTML subset, with Liquid merge tags
        def text
          @backing_store.get("text")
        end

        def text=(value)
          @backing_store.set("text", value)
        end

        # The label of the unsubscribe button under the message; null for none
        def unsubscribe_button
          @backing_store.get("unsubscribeButton")
        end

        def unsubscribe_button=(value)
          @backing_store.set("unsubscribeButton", value)
        end

        # Instantiates a new TelegramBroadcastContent and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a telegram_broadcast_content
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          TelegramBroadcastContent.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "buttons" => ->(n) { @backing_store.set("buttons", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::TelegramButton.create_from_discriminator_value(pn) })) },
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::TelegramBroadcastContentChannel)) },
            "imageUrl" => ->(n) { @backing_store.set("imageUrl", n.get_object_value(->(pn) { Sphericon::Generated::Models::TelegramBroadcastContentImageUrl.create_from_discriminator_value(pn) })) },
            "linkPreview" => ->(n) { @backing_store.set("linkPreview", n.get_boolean_value) },
            "text" => ->(n) { @backing_store.set("text", n.get_string_value) },
            "unsubscribeButton" => ->(n) { @backing_store.set("unsubscribeButton", n.get_object_value(->(pn) { Sphericon::Generated::Models::TelegramBroadcastContentUnsubscribeButton.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_collection_of_object_values("buttons", @backing_store.get("buttons"))
          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_object_value("imageUrl", @backing_store.get("imageUrl"))
          writer.write_boolean_value("linkPreview", @backing_store.get("linkPreview"))
          writer.write_string_value("text", @backing_store.get("text"))
          writer.write_object_value("unsubscribeButton", @backing_store.get("unsubscribeButton"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
