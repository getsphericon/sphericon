# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The message and sending verdict a send Step would have.
      class PathPreviewSend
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

        # The buttons property
        def buttons
          @backing_store.get("buttons")
        end

        def buttons=(value)
          @backing_store.set("buttons", value)
        end

        # Why the send would wait until `deferredUntil`.
        def deferral_cause
          @backing_store.get("deferralCause")
        end

        def deferral_cause=(value)
          @backing_store.set("deferralCause", value)
        end

        # The deferredUntil property
        def deferred_until
          @backing_store.get("deferredUntil")
        end

        def deferred_until=(value)
          @backing_store.set("deferredUntil", value)
        end

        # Why the send would be held: its Sending setup is not ready.
        def hold_reason
          @backing_store.get("holdReason")
        end

        def hold_reason=(value)
          @backing_store.set("holdReason", value)
        end

        # The html property
        def html
          @backing_store.get("html")
        end

        def html=(value)
          @backing_store.set("html", value)
        end

        # The imageUrl property
        def image_url
          @backing_store.get("imageUrl")
        end

        def image_url=(value)
          @backing_store.set("imageUrl", value)
        end

        # Why the message cannot be rendered for the Contact, in the renderer's words.
        def render_error
          @backing_store.get("renderError")
        end

        def render_error=(value)
          @backing_store.set("renderError", value)
        end

        # Why the send would be skipped for its recipients.
        def skipped_reason
          @backing_store.get("skippedReason")
        end

        def skipped_reason=(value)
          @backing_store.set("skippedReason", value)
        end

        # The subject property
        def subject
          @backing_store.get("subject")
        end

        def subject=(value)
          @backing_store.set("subject", value)
        end

        # The text property
        def text
          @backing_store.get("text")
        end

        def text=(value)
          @backing_store.set("text", value)
        end

        # The verdict property
        def verdict
          @backing_store.get("verdict")
        end

        def verdict=(value)
          @backing_store.set("verdict", value)
        end

        # Instantiates a new PathPreviewSend and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a path_preview_send
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          PathPreviewSend.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "buttons" => ->(n) { @backing_store.set("buttons", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::PreviewMessageButton.create_from_discriminator_value(pn) })) },
            "deferralCause" => ->(n) { @backing_store.set("deferralCause", n.get_enum_value(Sphericon::Generated::Models::DeferralCause)) },
            "deferredUntil" => ->(n) { @backing_store.set("deferredUntil", n.get_date_time_value) },
            "holdReason" => ->(n) { @backing_store.set("holdReason", n.get_enum_value(Sphericon::Generated::Models::HoldReason)) },
            "html" => ->(n) { @backing_store.set("html", n.get_string_value) },
            "imageUrl" => ->(n) { @backing_store.set("imageUrl", n.get_string_value) },
            "renderError" => ->(n) { @backing_store.set("renderError", n.get_string_value) },
            "skippedReason" => ->(n) { @backing_store.set("skippedReason", n.get_enum_value(Sphericon::Generated::Models::SkippedReason)) },
            "subject" => ->(n) { @backing_store.set("subject", n.get_string_value) },
            "text" => ->(n) { @backing_store.set("text", n.get_string_value) },
            "verdict" => ->(n) { @backing_store.set("verdict", n.get_enum_value(Sphericon::Generated::Models::PreviewSendVerdict)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_collection_of_object_values("buttons", @backing_store.get("buttons"))
          writer.write_enum_value("deferralCause", @backing_store.get("deferralCause"))
          writer.write_date_time_value("deferredUntil", @backing_store.get("deferredUntil"))
          writer.write_enum_value("holdReason", @backing_store.get("holdReason"))
          writer.write_string_value("html", @backing_store.get("html"))
          writer.write_string_value("imageUrl", @backing_store.get("imageUrl"))
          writer.write_string_value("renderError", @backing_store.get("renderError"))
          writer.write_enum_value("skippedReason", @backing_store.get("skippedReason"))
          writer.write_string_value("subject", @backing_store.get("subject"))
          writer.write_string_value("text", @backing_store.get("text"))
          writer.write_enum_value("verdict", @backing_store.get("verdict"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
