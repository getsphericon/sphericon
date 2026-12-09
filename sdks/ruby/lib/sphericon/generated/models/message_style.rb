# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The style of an email message (ADR 0218): its colors, fonts and button radius, the Brand kit'smessage fields copied when the message is authored and changed for that message alone, held tothe Brand kit's rules. A write without one takes the Workspace's Brand kit. Every field isrequired.
      class MessageStyle
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # Color of buttons and links, `#rrggbb`
        def accent_color
          @backing_store.get("accentColor")
        end

        def accent_color=(value)
          @backing_store.set("accentColor", value)
        end

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # Color behind the message, `#rrggbb`
        def background_color
          @backing_store.get("backgroundColor")
        end

        def background_color=(value)
          @backing_store.set("backgroundColor", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Font of body text: a CSS font-family list of web-safe families
        def body_font
          @backing_store.get("bodyFont")
        end

        def body_font=(value)
          @backing_store.set("bodyFont", value)
        end

        # Corner radius of a button in pixels, 0 to 32
        def button_radius
          @backing_store.get("buttonRadius")
        end

        def button_radius=(value)
          @backing_store.set("buttonRadius", value)
        end

        # Color of the text on a button, `#rrggbb`
        def button_text_color
          @backing_store.get("buttonTextColor")
        end

        def button_text_color=(value)
          @backing_store.set("buttonTextColor", value)
        end

        # Font of headings: a CSS font-family list of web-safe families
        def heading_font
          @backing_store.get("headingFont")
        end

        def heading_font=(value)
          @backing_store.set("headingFont", value)
        end

        # Color of text, `#rrggbb`
        def text_color
          @backing_store.get("textColor")
        end

        def text_color=(value)
          @backing_store.set("textColor", value)
        end

        # Instantiates a new MessageStyle and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a message_style
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          MessageStyle.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "accentColor" => ->(n) { @backing_store.set("accentColor", n.get_string_value) },
            "backgroundColor" => ->(n) { @backing_store.set("backgroundColor", n.get_string_value) },
            "bodyFont" => ->(n) { @backing_store.set("bodyFont", n.get_string_value) },
            "buttonRadius" => ->(n) { @backing_store.set("buttonRadius", n.get_number_value) },
            "buttonTextColor" => ->(n) { @backing_store.set("buttonTextColor", n.get_string_value) },
            "headingFont" => ->(n) { @backing_store.set("headingFont", n.get_string_value) },
            "textColor" => ->(n) { @backing_store.set("textColor", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("accentColor", @backing_store.get("accentColor"))
          writer.write_string_value("backgroundColor", @backing_store.get("backgroundColor"))
          writer.write_string_value("bodyFont", @backing_store.get("bodyFont"))
          writer.write_number_value("buttonRadius", @backing_store.get("buttonRadius"))
          writer.write_string_value("buttonTextColor", @backing_store.get("buttonTextColor"))
          writer.write_string_value("headingFont", @backing_store.get("headingFont"))
          writer.write_string_value("textColor", @backing_store.get("textColor"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
