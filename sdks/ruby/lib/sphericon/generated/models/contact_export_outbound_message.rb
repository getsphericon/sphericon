# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Delivery metadata of one outbound message; the rendered message is not included
      class ContactExportOutboundMessage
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

        # Automation that produced the message
        def automation_id
          @backing_store.get("automationId")
        end

        def automation_id=(value)
          @backing_store.set("automationId", value)
        end

        # Id of the automation Step that produced the message, the same in every version
        def automation_step_id
          @backing_store.get("automationStepId")
        end

        def automation_step_id=(value)
          @backing_store.set("automationStepId", value)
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

        # Broadcast that produced the message
        def broadcast_id
          @backing_store.get("broadcastId")
        end

        def broadcast_id=(value)
          @backing_store.set("broadcastId", value)
        end

        # True when the message went through a Test inbox: captured, not delivered
        def captured
          @backing_store.get("captured")
        end

        def captured=(value)
          @backing_store.set("captured", value)
        end

        # Channel the message was sent over
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # When the send was claimed
        def claimed_at
          @backing_store.get("claimedAt")
        end

        def claimed_at=(value)
          @backing_store.set("claimedAt", value)
        end

        # When the contact first clicked a link of the message (a person, not a mail client)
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

        # When the SMS provider refused the message for its content, at send time or in a final delivery report
        def content_refused_at
          @backing_store.get("contentRefusedAt")
        end

        def content_refused_at=(value)
          @backing_store.set("contentRefusedAt", value)
        end

        # Creation timestamp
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

        # Address the message was sent to
        def destination
          @backing_store.get("destination")
        end

        def destination=(value)
          @backing_store.set("destination", value)
        end

        # Every address a message rendered once for several went to (a Telegram message to thecontact's chats), `destination` among them; null for a message to one
        def destinations
          @backing_store.get("destinations")
        end

        def destinations=(value)
          @backing_store.set("destinations", value)
        end

        # What a failed message failed with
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

        # What kind of send produced the message
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # When the contact first opened the message (a person, not a mail client)
        def opened_at
          @backing_store.get("openedAt")
        end

        def opened_at=(value)
          @backing_store.set("openedAt", value)
        end

        # The provider's message id
        def provider_message_id
          @backing_store.get("providerMessageId")
        end

        def provider_message_id=(value)
          @backing_store.set("providerMessageId", value)
        end

        # Sending domain
        def sending_domain
          @backing_store.get("sendingDomain")
        end

        def sending_domain=(value)
          @backing_store.set("sendingDomain", value)
        end

        # The unsubscribe Sending source; null for a transactional or confirmation message
        def sending_source
          @backing_store.get("sendingSource")
        end

        def sending_source=(value)
          @backing_store.set("sendingSource", value)
        end

        # When the message was sent
        def sent_at
          @backing_store.get("sentAt")
        end

        def sent_at=(value)
          @backing_store.set("sentAt", value)
        end

        # Why a skipped message was skipped
        def skipped_reason
          @backing_store.get("skippedReason")
        end

        def skipped_reason=(value)
          @backing_store.set("skippedReason", value)
        end

        # Template the message was rendered from
        def template_id
          @backing_store.get("templateId")
        end

        def template_id=(value)
          @backing_store.set("templateId", value)
        end

        # Whether the message went out tracked: with an open pixel and its links rewritten, or itslinks made Short tracked links (ADR 0120). False for a message no render decided (skippedbefore its render, or not rendered yet)
        def tracked
          @backing_store.get("tracked")
        end

        def tracked=(value)
          @backing_store.set("tracked", value)
        end

        # When a render decided whether the message goes out tracked; null for a message no renderdecided, and for one sent before the moment was recorded, which went out tracked
        def tracking_decided_at
          @backing_store.get("trackingDecidedAt")
        end

        def tracking_decided_at=(value)
          @backing_store.set("trackingDecidedAt", value)
        end

        # When the message's tracking was withdrawn (a refusal of the contact's, or the Workspace'sdefault turned to `dont_track`); null while it was not
        def tracking_withdrawn_at
          @backing_store.get("trackingWithdrawnAt")
        end

        def tracking_withdrawn_at=(value)
          @backing_store.set("trackingWithdrawnAt", value)
        end

        # When the provider reported the message undelivered (SMS); a message delivered first is never undelivered after
        def undelivered_at
          @backing_store.get("undeliveredAt")
        end

        def undelivered_at=(value)
          @backing_store.set("undeliveredAt", value)
        end

        # The provider's error code of the undelivered report (Twilio's ErrorCode)
        def undelivered_code
          @backing_store.get("undeliveredCode")
        end

        def undelivered_code=(value)
          @backing_store.set("undeliveredCode", value)
        end

        # When the contact first opted out by a link in the message, null when they did not
        def unsubscribed_at
          @backing_store.get("unsubscribedAt")
        end

        def unsubscribed_at=(value)
          @backing_store.set("unsubscribedAt", value)
        end

        # Instantiates a new ContactExportOutboundMessage and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a contact_export_outbound_message
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ContactExportOutboundMessage.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "automationId" => ->(n) { @backing_store.set("automationId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "automationStepId" => ->(n) { @backing_store.set("automationStepId", n.get_object_value(->(pn) { Sphericon::Generated::Models::StepId.create_from_discriminator_value(pn) })) },
            "bouncedAt" => ->(n) { @backing_store.set("bouncedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "broadcastId" => ->(n) { @backing_store.set("broadcastId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "captured" => ->(n) { @backing_store.set("captured", n.get_boolean_value) },
            "channel" => ->(n) { @backing_store.set("channel", n.get_string_value) },
            "claimedAt" => ->(n) { @backing_store.set("claimedAt", n.get_date_time_value) },
            "clickedAt" => ->(n) { @backing_store.set("clickedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "complainedAt" => ->(n) { @backing_store.set("complainedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "contentRefusedAt" => ->(n) { @backing_store.set("contentRefusedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "createdAt" => ->(n) { @backing_store.set("createdAt", n.get_date_time_value) },
            "deliveredAt" => ->(n) { @backing_store.set("deliveredAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "deliveryState" => ->(n) { @backing_store.set("deliveryState", n.get_string_value) },
            "destination" => ->(n) { @backing_store.set("destination", n.get_string_value) },
            "destinations" => ->(n) { @backing_store.set("destinations", n.get_object_value(->(pn) { Sphericon::Generated::Models::ContactExportOutboundMessageDestinations.create_from_discriminator_value(pn) })) },
            "failure" => ->(n) { @backing_store.set("failure", n.get_object_value(->(pn) { Sphericon::Generated::Models::ContactExportOutboundMessageFailure.create_from_discriminator_value(pn) })) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_string_value) },
            "openedAt" => ->(n) { @backing_store.set("openedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "providerMessageId" => ->(n) { @backing_store.set("providerMessageId", n.get_object_value(->(pn) { Sphericon::Generated::Models::ContactExportOutboundMessageProviderMessageId.create_from_discriminator_value(pn) })) },
            "sendingDomain" => ->(n) { @backing_store.set("sendingDomain", n.get_object_value(->(pn) { Sphericon::Generated::Models::ContactExportOutboundMessageSendingDomain.create_from_discriminator_value(pn) })) },
            "sendingSource" => ->(n) { @backing_store.set("sendingSource", n.get_object_value(->(pn) { Sphericon::Generated::Models::SendingSource.create_from_discriminator_value(pn) })) },
            "sentAt" => ->(n) { @backing_store.set("sentAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "skippedReason" => ->(n) { @backing_store.set("skippedReason", n.get_enum_value(Sphericon::Generated::Models::SkippedReason)) },
            "templateId" => ->(n) { @backing_store.set("templateId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "tracked" => ->(n) { @backing_store.set("tracked", n.get_boolean_value) },
            "trackingDecidedAt" => ->(n) { @backing_store.set("trackingDecidedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "trackingWithdrawnAt" => ->(n) { @backing_store.set("trackingWithdrawnAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "undeliveredAt" => ->(n) { @backing_store.set("undeliveredAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "undeliveredCode" => ->(n) { @backing_store.set("undeliveredCode", n.get_object_value(->(pn) { Sphericon::Generated::Models::ContactExportOutboundMessageUndeliveredCode.create_from_discriminator_value(pn) })) },
            "unsubscribedAt" => ->(n) { @backing_store.set("unsubscribedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("automationId", @backing_store.get("automationId"))
          writer.write_object_value("automationStepId", @backing_store.get("automationStepId"))
          writer.write_object_value("bouncedAt", @backing_store.get("bouncedAt"))
          writer.write_object_value("broadcastId", @backing_store.get("broadcastId"))
          writer.write_boolean_value("captured", @backing_store.get("captured"))
          writer.write_string_value("channel", @backing_store.get("channel"))
          writer.write_date_time_value("claimedAt", @backing_store.get("claimedAt"))
          writer.write_object_value("clickedAt", @backing_store.get("clickedAt"))
          writer.write_object_value("complainedAt", @backing_store.get("complainedAt"))
          writer.write_object_value("contentRefusedAt", @backing_store.get("contentRefusedAt"))
          writer.write_date_time_value("createdAt", @backing_store.get("createdAt"))
          writer.write_object_value("deliveredAt", @backing_store.get("deliveredAt"))
          writer.write_string_value("deliveryState", @backing_store.get("deliveryState"))
          writer.write_string_value("destination", @backing_store.get("destination"))
          writer.write_object_value("destinations", @backing_store.get("destinations"))
          writer.write_object_value("failure", @backing_store.get("failure"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_string_value("kind", @backing_store.get("kind"))
          writer.write_object_value("openedAt", @backing_store.get("openedAt"))
          writer.write_object_value("providerMessageId", @backing_store.get("providerMessageId"))
          writer.write_object_value("sendingDomain", @backing_store.get("sendingDomain"))
          writer.write_object_value("sendingSource", @backing_store.get("sendingSource"))
          writer.write_object_value("sentAt", @backing_store.get("sentAt"))
          writer.write_enum_value("skippedReason", @backing_store.get("skippedReason"))
          writer.write_object_value("templateId", @backing_store.get("templateId"))
          writer.write_boolean_value("tracked", @backing_store.get("tracked"))
          writer.write_object_value("trackingDecidedAt", @backing_store.get("trackingDecidedAt"))
          writer.write_object_value("trackingWithdrawnAt", @backing_store.get("trackingWithdrawnAt"))
          writer.write_object_value("undeliveredAt", @backing_store.get("undeliveredAt"))
          writer.write_object_value("undeliveredCode", @backing_store.get("undeliveredCode"))
          writer.write_object_value("unsubscribedAt", @backing_store.get("unsubscribedAt"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
