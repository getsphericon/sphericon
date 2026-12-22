# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The data sent to a receiver of needs_attention.opened or needs_attention.resolved.
      class AttentionWebhookData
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

        # The hard bounces, the messages sent and the Recipients left of a Broadcast held for its bounces, as they stood when the item opened; null on any other item and on needs_attention.resolved.
        def bounces
          @backing_store.get("bounces")
        end

        def bounces=(value)
          @backing_store.set("bounces", value)
        end

        # The kind, an open enum (ADR 0345): `AttentionWebhookKind` lists the kinds known today, and a later release may add one, so a receiver accepts a string it does not know and ignores it. It is a plain string, as the generators ogen and Kiota cannot take `anyOf` of a string and its enum.
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # The object property
        def object
          @backing_store.get("object")
        end

        def object=(value)
          @backing_store.set("object", value)
        end

        # When the observer first found the item clear; null on needs_attention.opened.
        def resolved_at
          @backing_store.get("resolvedAt")
        end

        def resolved_at=(value)
          @backing_store.set("resolvedAt", value)
        end

        # When the source became blocked, or when first observed blocked if the source has no start time.
        def started_at
          @backing_store.get("startedAt")
        end

        def started_at=(value)
          @backing_store.set("startedAt", value)
        end

        # Instantiates a new AttentionWebhookData and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a attention_webhook_data
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AttentionWebhookData.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "bounces" => ->(n) { @backing_store.set("bounces", n.get_object_value(->(pn) { Sphericon::Generated::Models::AttentionBounces.create_from_discriminator_value(pn) })) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_string_value) },
            "object" => ->(n) { @backing_store.set("object", n.get_object_value(->(pn) { Sphericon::Generated::Models::AttentionWebhookDataObject.create_from_discriminator_value(pn) })) },
            "resolvedAt" => ->(n) { @backing_store.set("resolvedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "startedAt" => ->(n) { @backing_store.set("startedAt", n.get_date_time_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("bounces", @backing_store.get("bounces"))
          writer.write_string_value("kind", @backing_store.get("kind"))
          writer.write_object_value("object", @backing_store.get("object"))
          writer.write_object_value("resolvedAt", @backing_store.get("resolvedAt"))
          writer.write_date_time_value("startedAt", @backing_store.get("startedAt"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
