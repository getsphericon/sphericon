# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Request body for creating a Telegram broadcast: an omitted field takes its default
      class CreateTelegramBroadcastInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The Channel the broadcast sends on: `content` is Telegram's
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # What the broadcast says; omitted is an empty text with no image, no buttons, the link preview on and no unsubscribe button
        def content
          @backing_store.get("content")
        end

        def content=(value)
          @backing_store.set("content", value)
        end

        # Sending integration, of the broadcast's Channel; null or omitted means the Channel's default. An archived integration, or one of another Channel, is refused with 400.
        def integration_id
          @backing_store.get("integrationId")
        end

        def integration_id=(value)
          @backing_store.set("integrationId", value)
        end

        # Internal broadcast name
        def name
          @backing_store.get("name")
        end

        def name=(value)
          @backing_store.set("name", value)
        end

        # The segment the broadcast goes to; all contacts is a segment whose condition is empty. Omitted leaves the audience to be chosen later (ADR 0202): Send and Schedule refuse the draft with 400 until an update or a change of its segment names one. An archived segment is refused with 400.
        def segment_id
          @backing_store.get("segmentId")
        end

        def segment_id=(value)
          @backing_store.set("segmentId", value)
        end

        # The topic the broadcast belongs to (ADR 0276): an opt-out of it stops the broadcast's email, and its unsubscribe link leaves the topic. Null or omitted is none. An unknown or archived topic is refused with 400.
        def topic_id
          @backing_store.get("topicId")
        end

        def topic_id=(value)
          @backing_store.set("topicId", value)
        end

        # Instantiates a new CreateTelegramBroadcastInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a create_telegram_broadcast_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          CreateTelegramBroadcastInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::CreateTelegramBroadcastInputChannel)) },
            "content" => ->(n) { @backing_store.set("content", n.get_object_value(->(pn) { Sphericon::Generated::Models::TelegramBroadcastContentInput.create_from_discriminator_value(pn) })) },
            "integrationId" => ->(n) { @backing_store.set("integrationId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) },
            "segmentId" => ->(n) { @backing_store.set("segmentId", n.get_string_value) },
            "topicId" => ->(n) { @backing_store.set("topicId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_object_value("content", @backing_store.get("content"))
          writer.write_object_value("integrationId", @backing_store.get("integrationId"))
          writer.write_string_value("name", @backing_store.get("name"))
          writer.write_string_value("segmentId", @backing_store.get("segmentId"))
          writer.write_object_value("topicId", @backing_store.get("topicId"))
        end
      end
    end
  end
end
