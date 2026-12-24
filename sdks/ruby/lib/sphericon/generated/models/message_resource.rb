# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One message the Workspace sent or decided not to send, on any Channel: what asked for it, where itsdelivery is, and why it was skipped or failed. Its `deliveryState` moves as the delivery does:`pending`, then `sent`, then `delivered`, `bounced` or `undelivered`.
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

        # The Automation that sent the message; null on every other kind
        def automation_id
          @backing_store.get("automationId")
        end

        def automation_id=(value)
          @backing_store.set("automationId", value)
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

        # The Broadcast that sent the message; null on every other kind
        def broadcast_id
          @backing_store.get("broadcastId")
        end

        def broadcast_id=(value)
          @backing_store.set("broadcastId", value)
        end

        # True when a Test inbox took the message: it was captured and reached nobody
        def captured
          @backing_store.get("captured")
        end

        def captured=(value)
          @backing_store.set("captured", value)
        end

        # The delivery channel
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # When the person first clicked a link of the message; a click made by software is not one
        def clicked_at
          @backing_store.get("clickedAt")
        end

        def clicked_at=(value)
          @backing_store.set("clickedAt", value)
        end

        # When the provider first reported a spam complaint about the message
        def complained_at
          @backing_store.get("complainedAt")
        end

        def complained_at=(value)
          @backing_store.set("complainedAt", value)
        end

        # The Contact the message is for; null when its address belongs to no Contact, and once the Contact is erased
        def contact_id
          @backing_store.get("contactId")
        end

        def contact_id=(value)
          @backing_store.set("contactId", value)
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

        # The normalized destination address; null when the Contact had none, and once an Erasure anonymized the message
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

        # What asked for the message
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # When the person first opened the message; an open made by software is not one
        def opened_at
          @backing_store.get("openedAt")
        end

        def opened_at=(value)
          @backing_store.set("openedAt", value)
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

        # The subject the person received, merge tags filled; null on every Channel but email, for a message that was not sent, and once the Contact is erased
        def subject
          @backing_store.get("subject")
        end

        def subject=(value)
          @backing_store.set("subject", value)
        end

        # The Template the send referenced
        def template_id
          @backing_store.get("templateId")
        end

        def template_id=(value)
          @backing_store.set("templateId", value)
        end

        # Whether opens and clicks of the message are recorded. False too once its tracking was withdrawn. When false, a null `openedAt` or `clickedAt` says nothing about the person
        def tracked
          @backing_store.get("tracked")
        end

        def tracked=(value)
          @backing_store.set("tracked", value)
        end

        # When the provider reported the message undelivered (SMS)
        def undelivered_at
          @backing_store.get("undeliveredAt")
        end

        def undelivered_at=(value)
          @backing_store.set("undeliveredAt", value)
        end

        # The provider's error code of the undelivered report; null when it gave none
        def undelivered_code
          @backing_store.get("undeliveredCode")
        end

        def undelivered_code=(value)
          @backing_store.set("undeliveredCode", value)
        end

        # When the person first opted out by a link in the message
        def unsubscribed_at
          @backing_store.get("unsubscribedAt")
        end

        def unsubscribed_at=(value)
          @backing_store.set("unsubscribedAt", value)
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
            "automationId" => ->(n) { @backing_store.set("automationId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "bouncedAt" => ->(n) { @backing_store.set("bouncedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "broadcastId" => ->(n) { @backing_store.set("broadcastId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "captured" => ->(n) { @backing_store.set("captured", n.get_boolean_value) },
            "channel" => ->(n) { @backing_store.set("channel", n.get_string_value) },
            "clickedAt" => ->(n) { @backing_store.set("clickedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "complainedAt" => ->(n) { @backing_store.set("complainedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "contactId" => ->(n) { @backing_store.set("contactId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "createdAt" => ->(n) { @backing_store.set("createdAt", n.get_date_time_value) },
            "deliveredAt" => ->(n) { @backing_store.set("deliveredAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "deliveryState" => ->(n) { @backing_store.set("deliveryState", n.get_enum_value(Sphericon::Generated::Models::MessageDeliveryState)) },
            "destination" => ->(n) { @backing_store.set("destination", n.get_object_value(->(pn) { Sphericon::Generated::Models::MessageResourceDestination.create_from_discriminator_value(pn) })) },
            "failure" => ->(n) { @backing_store.set("failure", n.get_object_value(->(pn) { Sphericon::Generated::Models::MessageResourceFailure.create_from_discriminator_value(pn) })) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::MessageKind)) },
            "openedAt" => ->(n) { @backing_store.set("openedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "sentAt" => ->(n) { @backing_store.set("sentAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "skippedReason" => ->(n) { @backing_store.set("skippedReason", n.get_enum_value(Sphericon::Generated::Models::SkippedReason)) },
            "subject" => ->(n) { @backing_store.set("subject", n.get_object_value(->(pn) { Sphericon::Generated::Models::MessageResourceSubject.create_from_discriminator_value(pn) })) },
            "templateId" => ->(n) { @backing_store.set("templateId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "tracked" => ->(n) { @backing_store.set("tracked", n.get_boolean_value) },
            "undeliveredAt" => ->(n) { @backing_store.set("undeliveredAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "undeliveredCode" => ->(n) { @backing_store.set("undeliveredCode", n.get_object_value(->(pn) { Sphericon::Generated::Models::MessageResourceUndeliveredCode.create_from_discriminator_value(pn) })) },
            "unsubscribedAt" => ->(n) { @backing_store.set("unsubscribedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("automationId", @backing_store.get("automationId"))
          writer.write_object_value("bouncedAt", @backing_store.get("bouncedAt"))
          writer.write_object_value("broadcastId", @backing_store.get("broadcastId"))
          writer.write_boolean_value("captured", @backing_store.get("captured"))
          writer.write_string_value("channel", @backing_store.get("channel"))
          writer.write_object_value("clickedAt", @backing_store.get("clickedAt"))
          writer.write_object_value("complainedAt", @backing_store.get("complainedAt"))
          writer.write_object_value("contactId", @backing_store.get("contactId"))
          writer.write_date_time_value("createdAt", @backing_store.get("createdAt"))
          writer.write_object_value("deliveredAt", @backing_store.get("deliveredAt"))
          writer.write_enum_value("deliveryState", @backing_store.get("deliveryState"))
          writer.write_object_value("destination", @backing_store.get("destination"))
          writer.write_object_value("failure", @backing_store.get("failure"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_object_value("openedAt", @backing_store.get("openedAt"))
          writer.write_object_value("sentAt", @backing_store.get("sentAt"))
          writer.write_enum_value("skippedReason", @backing_store.get("skippedReason"))
          writer.write_object_value("subject", @backing_store.get("subject"))
          writer.write_object_value("templateId", @backing_store.get("templateId"))
          writer.write_boolean_value("tracked", @backing_store.get("tracked"))
          writer.write_object_value("undeliveredAt", @backing_store.get("undeliveredAt"))
          writer.write_object_value("undeliveredCode", @backing_store.get("undeliveredCode"))
          writer.write_object_value("unsubscribedAt", @backing_store.get("unsubscribedAt"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
