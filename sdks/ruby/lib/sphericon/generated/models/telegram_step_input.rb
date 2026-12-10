# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Step that sends a Telegram message, as a request writes it
      class TelegramStepInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Up to 8 link buttons under the message, one per row, in order.
        def buttons
          @backing_store.get("buttons")
        end

        def buttons=(value)
          @backing_store.set("buttons", value)
        end

        # The Step's id; omitted, the Step is given one
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # An https image sent with the message; the text becomes its caption. Omitted or empty for a text message.
        def image_url
          @backing_store.get("imageUrl")
        end

        def image_url=(value)
          @backing_store.set("imageUrl", value)
        end

        # The Integration the Step sends through, of the Telegram Channel; null or omitted is the Channel's default
        def integration_id
          @backing_store.get("integrationId")
        end

        def integration_id=(value)
          @backing_store.set("integrationId", value)
        end

        # Whether a link in the text unfolds a preview. On when omitted; no effect with an image.
        def link_preview
          @backing_store.get("linkPreview")
        end

        def link_preview=(value)
          @backing_store.set("linkPreview", value)
        end

        # The message, as on a stored Telegram Step. Up to 4096 characters as written, or 1024 with an image (its caption): publishing a longer one is refused.
        def text
          @backing_store.get("text")
        end

        def text=(value)
          @backing_store.set("text", value)
        end

        # The type property
        def type
          @backing_store.get("type")
        end

        def type=(value)
          @backing_store.set("type", value)
        end

        # The label of an unsubscribe button under the message, up to 64 characters. Pressing it is the person's Channel-wide Telegram opt-out; empty or omitted adds no button.
        def unsubscribe_button
          @backing_store.get("unsubscribeButton")
        end

        def unsubscribe_button=(value)
          @backing_store.set("unsubscribeButton", value)
        end

        # Instantiates a new TelegramStepInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a telegram_step_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          TelegramStepInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "buttons" => ->(n) { @backing_store.set("buttons", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::TelegramButtonInput.create_from_discriminator_value(pn) })) },
            "id" => ->(n) { @backing_store.set("id", n.get_guid_value) },
            "imageUrl" => ->(n) { @backing_store.set("imageUrl", n.get_string_value) },
            "integrationId" => ->(n) { @backing_store.set("integrationId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "linkPreview" => ->(n) { @backing_store.set("linkPreview", n.get_boolean_value) },
            "text" => ->(n) { @backing_store.set("text", n.get_string_value) },
            "type" => ->(n) { @backing_store.set("type", n.get_enum_value(Sphericon::Generated::Models::TelegramStepInputType)) },
            "unsubscribeButton" => ->(n) { @backing_store.set("unsubscribeButton", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_collection_of_object_values("buttons", @backing_store.get("buttons"))
          writer.write_guid_value("id", @backing_store.get("id"))
          writer.write_string_value("imageUrl", @backing_store.get("imageUrl"))
          writer.write_object_value("integrationId", @backing_store.get("integrationId"))
          writer.write_boolean_value("linkPreview", @backing_store.get("linkPreview"))
          writer.write_string_value("text", @backing_store.get("text"))
          writer.write_enum_value("type", @backing_store.get("type"))
          writer.write_string_value("unsubscribeButton", @backing_store.get("unsubscribeButton"))
        end
      end
    end
  end
end
