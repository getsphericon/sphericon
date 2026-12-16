# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Request body for updating a draft Telegram broadcast
      class UpdateTelegramBroadcastInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The broadcast's Channel, which an update cannot change: another is refused with 400
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # What the broadcast says; an omitted field of it keeps its value. Omitted keeps the content.
        def content
          @backing_store.get("content")
        end

        def content=(value)
          @backing_store.set("content", value)
        end

        # Sending integration, of the broadcast's Channel; null means the Channel's default. A change to an archived integration, or to one of another Channel, is refused with 400; the stored one written again is kept.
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

        # The segment the broadcast goes to. A change to an archived segment is refused with 400; the stored one written again is kept, archived or not.
        def segment_id
          @backing_store.get("segmentId")
        end

        def segment_id=(value)
          @backing_store.set("segmentId", value)
        end

        # The topic the broadcast belongs to (ADR 0276), chosen while it is a draft; null removes it, omitted keeps it. An unknown or archived topic is refused with 400; the stored one written again is kept.
        def topic_id
          @backing_store.get("topicId")
        end

        def topic_id=(value)
          @backing_store.set("topicId", value)
        end

        # Instantiates a new UpdateTelegramBroadcastInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a update_telegram_broadcast_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          UpdateTelegramBroadcastInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::UpdateTelegramBroadcastInputChannel)) },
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
