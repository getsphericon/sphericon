# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One email the Workspace sent or tried to send: the record of a transactional send, which`POST /emails` answers and `GET /messages/{messageId}` reads again. Its `deliveryState` moves as the deliverydoes: `pending`, then `sent`, then `delivered` or `bounced`.
      class MessageResource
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

        # When the provider first reported the message bounced
        def bounced_at
          @backing_store.get("bouncedAt")
        end

        def bounced_at=(value)
          @backing_store.set("bouncedAt", value)
        end

        # The delivery channel
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # When the send was claimed, before the provider was called
        def created_at
          @backing_store.get("createdAt")
        end

        def created_at=(value)
          @backing_store.set("createdAt", value)
        end

        # When the provider first reported the message delivered
        def delivered_at
          @backing_store.get("deliveredAt")
        end

        def delivered_at=(value)
          @backing_store.set("deliveredAt", value)
        end

        # Where the message is in its delivery
        def delivery_state
          @backing_store.get("deliveryState")
        end

        def delivery_state=(value)
          @backing_store.set("deliveryState", value)
        end

        # The normalized destination address; null once an Erasure anonymized the message
        def destination
          @backing_store.get("destination")
        end

        def destination=(value)
          @backing_store.set("destination", value)
        end

        # What a `failed` message failed with, in the provider's or the renderer's words; null on every other delivery state
        def failure
          @backing_store.get("failure")
        end

        def failure=(value)
          @backing_store.set("failure", value)
        end

        # Unique identifier
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # When the provider accepted the message
        def sent_at
          @backing_store.get("sentAt")
        end

        def sent_at=(value)
          @backing_store.set("sentAt", value)
        end

        # Why a `skipped` message was skipped; null on every other delivery state
        def skipped_reason
          @backing_store.get("skippedReason")
        end

        def skipped_reason=(value)
          @backing_store.set("skippedReason", value)
        end

        # The Template the send referenced
        def template_id
          @backing_store.get("templateId")
        end

        def template_id=(value)
          @backing_store.set("templateId", value)
        end

        # Instantiates a new MessageResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a message_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          MessageResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "bouncedAt" => ->(n) { @backing_store.set("bouncedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "channel" => ->(n) { @backing_store.set("channel", n.get_string_value) },
            "createdAt" => ->(n) { @backing_store.set("createdAt", n.get_date_time_value) },
            "deliveredAt" => ->(n) { @backing_store.set("deliveredAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "deliveryState" => ->(n) { @backing_store.set("deliveryState", n.get_enum_value(Sphericon::Generated::Models::MessageDeliveryState)) },
            "destination" => ->(n) { @backing_store.set("destination", n.get_object_value(->(pn) { Sphericon::Generated::Models::MessageResourceDestination.create_from_discriminator_value(pn) })) },
            "failure" => ->(n) { @backing_store.set("failure", n.get_object_value(->(pn) { Sphericon::Generated::Models::MessageResourceFailure.create_from_discriminator_value(pn) })) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "sentAt" => ->(n) { @backing_store.set("sentAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "skippedReason" => ->(n) { @backing_store.set("skippedReason", n.get_enum_value(Sphericon::Generated::Models::SkippedReason)) },
            "templateId" => ->(n) { @backing_store.set("templateId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("bouncedAt", @backing_store.get("bouncedAt"))
          writer.write_string_value("channel", @backing_store.get("channel"))
          writer.write_date_time_value("createdAt", @backing_store.get("createdAt"))
          writer.write_object_value("deliveredAt", @backing_store.get("deliveredAt"))
          writer.write_enum_value("deliveryState", @backing_store.get("deliveryState"))
          writer.write_object_value("destination", @backing_store.get("destination"))
          writer.write_object_value("failure", @backing_store.get("failure"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_object_value("sentAt", @backing_store.get("sentAt"))
          writer.write_enum_value("skippedReason", @backing_store.get("skippedReason"))
          writer.write_object_value("templateId", @backing_store.get("templateId"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
