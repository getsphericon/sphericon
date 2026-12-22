# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # An effective transition in the Workspace's Suppression registry.
      class SuppressionWebhookData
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

        # A Channel a destination can be suppressed on
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # Who or what caused this transition.
        def origin
          @backing_store.get("origin")
        end

        def origin=(value)
          @backing_store.set("origin", value)
        end

        # Why a destination is on the suppression (do-not-send) list. An Unsubscribe is not asuppression: it is a separate, per-source opt-out.
        def reason
          @backing_store.get("reason")
        end

        def reason=(value)
          @backing_store.set("reason", value)
        end

        # Shared by the addition and lift, including when the lift arrives first.
        def suppression_id
          @backing_store.get("suppressionId")
        end

        def suppression_id=(value)
          @backing_store.set("suppressionId", value)
        end

        # Instantiates a new SuppressionWebhookData and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a suppression_webhook_data
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SuppressionWebhookData.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::SuppressionChannel)) },
            "origin" => ->(n) { @backing_store.set("origin", n.get_enum_value(Sphericon::Generated::Models::SuppressionOrigin)) },
            "reason" => ->(n) { @backing_store.set("reason", n.get_enum_value(Sphericon::Generated::Models::SuppressionReason)) },
            "suppressionId" => ->(n) { @backing_store.set("suppressionId", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_enum_value("origin", @backing_store.get("origin"))
          writer.write_enum_value("reason", @backing_store.get("reason"))
          writer.write_string_value("suppressionId", @backing_store.get("suppressionId"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
