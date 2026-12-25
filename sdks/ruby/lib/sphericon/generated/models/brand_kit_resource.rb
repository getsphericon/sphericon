# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The Workspace's Brand kit (ADR 0040): its colors, fonts, logo, website, button style and footer (the paragraphs a new message starts with, ADR 0255).It sets the style a message starts with (ADR 0218): a message written without a `style` takesits colors, fonts and button style.Its values are copied into a message when the message is authored, so saving it never changes amessage already written. A Workspace that has not saved one has the defaults and `saved` false.
      class BrandKitResource
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # Brand color of buttons and links, `#rrggbb`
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

        # Color of the message background, `#rrggbb`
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

        # The default footer, in the Instance's language: what `footer` is while none is set, and what a save restores it to
        def default_footer
          @backing_store.get("defaultFooter")
        end

        def default_footer=(value)
          @backing_store.set("defaultFooter", value)
        end

        # The footer a new message and a new marketing Template start with (ADR 0255): paragraphs of Email blocks, as a message's `doc`, carrying `{{ unsubscribe_url }}` and the Postal address, `{{ postal_address }}` in its country's layout or `{{ postal_address_line }}` on one line, as variables. The default footer while the Workspace has set none
        def footer
          @backing_store.get("footer")
        end

        def footer=(value)
          @backing_store.set("footer", value)
        end

        # The lint's warnings over the footer (ADR 0255): the tag it lacks, which the send would add to a message that starts from it. Never blocks a save
        def footer_warnings
          @backing_store.get("footerWarnings")
        end

        def footer_warnings=(value)
          @backing_store.set("footerWarnings", value)
        end

        # Font of headings: a CSS font-family list of web-safe families
        def heading_font
          @backing_store.get("headingFont")
        end

        def heading_font=(value)
          @backing_store.set("headingFont", value)
        end

        # Address (http or https) of the logo image; empty for none
        def logo_url
          @backing_store.get("logoUrl")
        end

        def logo_url=(value)
          @backing_store.set("logoUrl", value)
        end

        # The revision of the state this answer shows (ADR 0119): a save names it. A Brand kit not saved yet is revision 1
        def revision
          @backing_store.get("revision")
        end

        def revision=(value)
          @backing_store.set("revision", value)
        end

        # False until the Brand kit is first saved; the values are then the defaults
        def saved
          @backing_store.get("saved")
        end

        def saved=(value)
          @backing_store.set("saved", value)
        end

        # Color of text, `#rrggbb`
        def text_color
          @backing_store.get("textColor")
        end

        def text_color=(value)
          @backing_store.set("textColor", value)
        end

        # When the Brand kit was last saved; null while it is not saved
        def updated_at
          @backing_store.get("updatedAt")
        end

        def updated_at=(value)
          @backing_store.set("updatedAt", value)
        end

        # Address (https) of the business's website, where the starter Templates' buttons link; empty for none. Link a message there rather than to a placeholder
        def website_url
          @backing_store.get("websiteUrl")
        end

        def website_url=(value)
          @backing_store.set("websiteUrl", value)
        end

        # Instantiates a new BrandKitResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a brand_kit_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          BrandKitResource.new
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
            "defaultFooter" => ->(n) { @backing_store.set("defaultFooter", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::EmailBlock.create_from_discriminator_value(pn) })) },
            "footer" => ->(n) { @backing_store.set("footer", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::EmailBlock.create_from_discriminator_value(pn) })) },
            "footerWarnings" => ->(n) { @backing_store.set("footerWarnings", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::LintFinding.create_from_discriminator_value(pn) })) },
            "headingFont" => ->(n) { @backing_store.set("headingFont", n.get_string_value) },
            "logoUrl" => ->(n) { @backing_store.set("logoUrl", n.get_string_value) },
            "revision" => ->(n) { @backing_store.set("revision", n.get_number_value) },
            "saved" => ->(n) { @backing_store.set("saved", n.get_boolean_value) },
            "textColor" => ->(n) { @backing_store.set("textColor", n.get_string_value) },
            "updatedAt" => ->(n) { @backing_store.set("updatedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "websiteUrl" => ->(n) { @backing_store.set("websiteUrl", n.get_string_value) }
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
          writer.write_collection_of_object_values("defaultFooter", @backing_store.get("defaultFooter"))
          writer.write_collection_of_object_values("footer", @backing_store.get("footer"))
          writer.write_collection_of_object_values("footerWarnings", @backing_store.get("footerWarnings"))
          writer.write_string_value("headingFont", @backing_store.get("headingFont"))
          writer.write_string_value("logoUrl", @backing_store.get("logoUrl"))
          writer.write_number_value("revision", @backing_store.get("revision"))
          writer.write_boolean_value("saved", @backing_store.get("saved"))
          writer.write_string_value("textColor", @backing_store.get("textColor"))
          writer.write_object_value("updatedAt", @backing_store.get("updatedAt"))
          writer.write_string_value("websiteUrl", @backing_store.get("websiteUrl"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
