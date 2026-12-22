# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The data of `email.unsubscribed`: an email's data, which names the Topic when the address left one (ADR 0276). `sendingSource` is then `topic`, and `broadcastId` and `automationId` go on naming the message whose link was used, when there was one
      class EmailUnsubscribedWebhookData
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

        # The Automation the email came from; null for any other email
        def automation_id
          @backing_store.get("automationId")
        end

        def automation_id=(value)
          @backing_store.set("automationId", value)
        end

        # The Automation message's version and Step; null for any other email
        def automation_step
          @backing_store.get("automationStep")
        end

        def automation_step=(value)
          @backing_store.set("automationStep", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The Broadcast the email came from; null for any other email
        def broadcast_id
          @backing_store.get("broadcastId")
        end

        def broadcast_id=(value)
          @backing_store.set("broadcastId", value)
        end

        # Whether the email went to a sender that delivers nowhere outside (a Test inbox)
        def captured
          @backing_store.get("captured")
        end

        def captured=(value)
          @backing_store.set("captured", value)
        end

        # The contactId property
        def contact_id
          @backing_store.get("contactId")
        end

        def contact_id=(value)
          @backing_store.set("contactId", value)
        end

        # The address the email went to
        def email
          @backing_store.get("email")
        end

        def email=(value)
          @backing_store.set("email", value)
        end

        # Whether software, not the person, opened or clicked
        def machine
          @backing_store.get("machine")
        end

        def machine=(value)
          @backing_store.set("machine", value)
        end

        # When the provider or the tracker observed it; null when it was not observed apart from the event
        def observed_at
          @backing_store.get("observedAt")
        end

        def observed_at=(value)
          @backing_store.set("observedAt", value)
        end

        # The Message the event is about
        def outbound_message_id
          @backing_store.get("outboundMessageId")
        end

        def outbound_message_id=(value)
          @backing_store.set("outboundMessageId", value)
        end

        # The provider's id of the message
        def provider_message_id
          @backing_store.get("providerMessageId")
        end

        def provider_message_id=(value)
          @backing_store.set("providerMessageId", value)
        end

        # The Sending domain the email was sent from
        def sending_domain
          @backing_store.get("sendingDomain")
        end

        def sending_domain=(value)
          @backing_store.set("sendingDomain", value)
        end

        # The kind of the Sending source the email was sent under
        def sending_source
          @backing_store.get("sendingSource")
        end

        def sending_source=(value)
          @backing_store.set("sendingSource", value)
        end

        # The surface that sent the email
        def surface
          @backing_store.get("surface")
        end

        def surface=(value)
          @backing_store.set("surface", value)
        end

        # The Topic of a `topic` Sending source; null on every other kind
        def topic_id
          @backing_store.get("topicId")
        end

        def topic_id=(value)
          @backing_store.set("topicId", value)
        end

        # The link of a click; null for any other event
        def url
          @backing_store.get("url")
        end

        def url=(value)
          @backing_store.set("url", value)
        end

        # How the person unsubscribed, on `email.unsubscribed`; null on every other event
        def via
          @backing_store.get("via")
        end

        def via=(value)
          @backing_store.set("via", value)
        end

        # Instantiates a new EmailUnsubscribedWebhookData and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a email_unsubscribed_webhook_data
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          EmailUnsubscribedWebhookData.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "automationId" => ->(n) { @backing_store.set("automationId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "automationStep" => ->(n) { @backing_store.set("automationStep", n.get_object_value(->(pn) { Sphericon::Generated::Models::WebhookAutomationStep.create_from_discriminator_value(pn) })) },
            "broadcastId" => ->(n) { @backing_store.set("broadcastId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "captured" => ->(n) { @backing_store.set("captured", n.get_boolean_value) },
            "contactId" => ->(n) { @backing_store.set("contactId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "email" => ->(n) { @backing_store.set("email", n.get_string_value) },
            "machine" => ->(n) { @backing_store.set("machine", n.get_boolean_value) },
            "observedAt" => ->(n) { @backing_store.set("observedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "outboundMessageId" => ->(n) { @backing_store.set("outboundMessageId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "providerMessageId" => ->(n) { @backing_store.set("providerMessageId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EmailUnsubscribedWebhookDataProviderMessageId.create_from_discriminator_value(pn) })) },
            "sendingDomain" => ->(n) { @backing_store.set("sendingDomain", n.get_object_value(->(pn) { Sphericon::Generated::Models::EmailUnsubscribedWebhookDataSendingDomain.create_from_discriminator_value(pn) })) },
            "sendingSource" => ->(n) { @backing_store.set("sendingSource", n.get_enum_value(Sphericon::Generated::Models::SendingSourceKind)) },
            "surface" => ->(n) { @backing_store.set("surface", n.get_enum_value(Sphericon::Generated::Models::MessageSurface)) },
            "topicId" => ->(n) { @backing_store.set("topicId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "url" => ->(n) { @backing_store.set("url", n.get_object_value(->(pn) { Sphericon::Generated::Models::EmailUnsubscribedWebhookDataUrl.create_from_discriminator_value(pn) })) },
            "via" => ->(n) { @backing_store.set("via", n.get_enum_value(Sphericon::Generated::Models::OptOutVia)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("automationId", @backing_store.get("automationId"))
          writer.write_object_value("automationStep", @backing_store.get("automationStep"))
          writer.write_object_value("broadcastId", @backing_store.get("broadcastId"))
          writer.write_boolean_value("captured", @backing_store.get("captured"))
          writer.write_object_value("contactId", @backing_store.get("contactId"))
          writer.write_string_value("email", @backing_store.get("email"))
          writer.write_boolean_value("machine", @backing_store.get("machine"))
          writer.write_object_value("observedAt", @backing_store.get("observedAt"))
          writer.write_object_value("outboundMessageId", @backing_store.get("outboundMessageId"))
          writer.write_object_value("providerMessageId", @backing_store.get("providerMessageId"))
          writer.write_object_value("sendingDomain", @backing_store.get("sendingDomain"))
          writer.write_enum_value("sendingSource", @backing_store.get("sendingSource"))
          writer.write_enum_value("surface", @backing_store.get("surface"))
          writer.write_object_value("topicId", @backing_store.get("topicId"))
          writer.write_object_value("url", @backing_store.get("url"))
          writer.write_enum_value("via", @backing_store.get("via"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
