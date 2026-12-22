# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The data of `email.delayed`, `email.dropped`, `email.bounced` and `email.complained`
      class EmailDeliveryWebhookData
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

        # The automationId property
        def automation_id
          @backing_store.get("automationId")
        end

        def automation_id=(value)
          @backing_store.set("automationId", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # `hard`, `soft` or `sender`, on a bounce. `sender` is a Sender rejection: the receiving side refused the sender or the message, not the address, as its status code says (subject 7 or 6, `x.3.4`, `x.2.3`, `x.1.7`, `x.1.8`); it suppresses no one and counts in no Bounce rate. The address is fine: do not delete it
        def bounce_kind
          @backing_store.get("bounceKind")
        end

        def bounce_kind=(value)
          @backing_store.set("bounceKind", value)
        end

        # The broadcastId property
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

        # The Contact of the address; null when the address belongs to no Contact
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

        # When the provider observed it
        def observed_at
          @backing_store.get("observedAt")
        end

        def observed_at=(value)
          @backing_store.set("observedAt", value)
        end

        # The Message the report was linked to
        def outbound_message_id
          @backing_store.get("outboundMessageId")
        end

        def outbound_message_id=(value)
          @backing_store.set("outboundMessageId", value)
        end

        # The provider that reported it, its id in the provider catalog
        def provider
          @backing_store.get("provider")
        end

        def provider=(value)
          @backing_store.set("provider", value)
        end

        # The provider's id of the message
        def provider_message_id
          @backing_store.get("providerMessageId")
        end

        def provider_message_id=(value)
          @backing_store.set("providerMessageId", value)
        end

        # The provider's short explanation of a bounce, delay or drop
        def reason
          @backing_store.get("reason")
        end

        def reason=(value)
          @backing_store.set("reason", value)
        end

        # The Sending domain the email was sent from
        def sending_domain
          @backing_store.get("sendingDomain")
        end

        def sending_domain=(value)
          @backing_store.set("sendingDomain", value)
        end

        # The sendingSource property
        def sending_source
          @backing_store.get("sendingSource")
        end

        def sending_source=(value)
          @backing_store.set("sendingSource", value)
        end

        # The RFC 3463 status code of a bounce
        def status_code
          @backing_store.get("statusCode")
        end

        def status_code=(value)
          @backing_store.set("statusCode", value)
        end

        # The surface that sent the email
        def surface
          @backing_store.get("surface")
        end

        def surface=(value)
          @backing_store.set("surface", value)
        end

        # Instantiates a new EmailDeliveryWebhookData and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a email_delivery_webhook_data
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          EmailDeliveryWebhookData.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "automationId" => ->(n) { @backing_store.set("automationId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "bounceKind" => ->(n) { @backing_store.set("bounceKind", n.get_enum_value(Sphericon::Generated::Models::BounceKind)) },
            "broadcastId" => ->(n) { @backing_store.set("broadcastId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "captured" => ->(n) { @backing_store.set("captured", n.get_boolean_value) },
            "contactId" => ->(n) { @backing_store.set("contactId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "email" => ->(n) { @backing_store.set("email", n.get_string_value) },
            "observedAt" => ->(n) { @backing_store.set("observedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "outboundMessageId" => ->(n) { @backing_store.set("outboundMessageId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "provider" => ->(n) { @backing_store.set("provider", n.get_object_value(->(pn) { Sphericon::Generated::Models::EmailDeliveryWebhookDataProvider.create_from_discriminator_value(pn) })) },
            "providerMessageId" => ->(n) { @backing_store.set("providerMessageId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EmailDeliveryWebhookDataProviderMessageId.create_from_discriminator_value(pn) })) },
            "reason" => ->(n) { @backing_store.set("reason", n.get_object_value(->(pn) { Sphericon::Generated::Models::EmailDeliveryWebhookDataReason.create_from_discriminator_value(pn) })) },
            "sendingDomain" => ->(n) { @backing_store.set("sendingDomain", n.get_object_value(->(pn) { Sphericon::Generated::Models::EmailDeliveryWebhookDataSendingDomain.create_from_discriminator_value(pn) })) },
            "sendingSource" => ->(n) { @backing_store.set("sendingSource", n.get_enum_value(Sphericon::Generated::Models::SendingSourceKind)) },
            "statusCode" => ->(n) { @backing_store.set("statusCode", n.get_object_value(->(pn) { Sphericon::Generated::Models::EmailDeliveryWebhookDataStatusCode.create_from_discriminator_value(pn) })) },
            "surface" => ->(n) { @backing_store.set("surface", n.get_enum_value(Sphericon::Generated::Models::MessageSurface)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("automationId", @backing_store.get("automationId"))
          writer.write_enum_value("bounceKind", @backing_store.get("bounceKind"))
          writer.write_object_value("broadcastId", @backing_store.get("broadcastId"))
          writer.write_boolean_value("captured", @backing_store.get("captured"))
          writer.write_object_value("contactId", @backing_store.get("contactId"))
          writer.write_string_value("email", @backing_store.get("email"))
          writer.write_object_value("observedAt", @backing_store.get("observedAt"))
          writer.write_object_value("outboundMessageId", @backing_store.get("outboundMessageId"))
          writer.write_object_value("provider", @backing_store.get("provider"))
          writer.write_object_value("providerMessageId", @backing_store.get("providerMessageId"))
          writer.write_object_value("reason", @backing_store.get("reason"))
          writer.write_object_value("sendingDomain", @backing_store.get("sendingDomain"))
          writer.write_enum_value("sendingSource", @backing_store.get("sendingSource"))
          writer.write_object_value("statusCode", @backing_store.get("statusCode"))
          writer.write_enum_value("surface", @backing_store.get("surface"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
