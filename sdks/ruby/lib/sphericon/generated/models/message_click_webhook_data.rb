# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A tracked link visit correlated with its Outbound message.
      class MessageClickWebhookData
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

        # The automationStep property
        def automation_step
          @backing_store.get("automationStep")
        end

        def automation_step=(value)
          @backing_store.set("automationStep", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The broadcastId property
        def broadcast_id
          @backing_store.get("broadcastId")
        end

        def broadcast_id=(value)
          @backing_store.set("broadcastId", value)
        end

        # A Channel a Contact has a Channel state on
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # The contactId property
        def contact_id
          @backing_store.get("contactId")
        end

        def contact_id=(value)
          @backing_store.set("contactId", value)
        end

        # Where the message went: an email address, a phone number in E.164, or a Telegram user ID
        def destination
          @backing_store.get("destination")
        end

        def destination=(value)
          @backing_store.set("destination", value)
        end

        # The email property
        def email
          @backing_store.get("email")
        end

        def email=(value)
          @backing_store.set("email", value)
        end

        # The enrollmentId property
        def enrollment_id
          @backing_store.get("enrollmentId")
        end

        def enrollment_id=(value)
          @backing_store.set("enrollmentId", value)
        end

        # The integrationId property
        def integration_id
          @backing_store.get("integrationId")
        end

        def integration_id=(value)
          @backing_store.set("integrationId", value)
        end

        # Whether software, not the person, clicked
        def machine
          @backing_store.get("machine")
        end

        def machine=(value)
          @backing_store.set("machine", value)
        end

        # When the click was observed
        def observed_at
          @backing_store.get("observedAt")
        end

        def observed_at=(value)
          @backing_store.set("observedAt", value)
        end

        # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
        def outbound_message_id
          @backing_store.get("outboundMessageId")
        end

        def outbound_message_id=(value)
          @backing_store.set("outboundMessageId", value)
        end

        # The providerMessageId property
        def provider_message_id
          @backing_store.get("providerMessageId")
        end

        def provider_message_id=(value)
          @backing_store.set("providerMessageId", value)
        end

        # The sendingDomain property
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

        # The surface property
        def surface
          @backing_store.get("surface")
        end

        def surface=(value)
          @backing_store.set("surface", value)
        end

        # The link's target
        def url
          @backing_store.get("url")
        end

        def url=(value)
          @backing_store.set("url", value)
        end

        # Instantiates a new MessageClickWebhookData and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a message_click_webhook_data
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          MessageClickWebhookData.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "automationId" => ->(n) { @backing_store.set("automationId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "automationStep" => ->(n) { @backing_store.set("automationStep", n.get_object_value(->(pn) { Sphericon::Generated::Models::WebhookAutomationStep.create_from_discriminator_value(pn) })) },
            "broadcastId" => ->(n) { @backing_store.set("broadcastId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::ChannelStateChannel)) },
            "contactId" => ->(n) { @backing_store.set("contactId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "destination" => ->(n) { @backing_store.set("destination", n.get_string_value) },
            "email" => ->(n) { @backing_store.set("email", n.get_object_value(->(pn) { Sphericon::Generated::Models::MessageClickWebhookDataEmail.create_from_discriminator_value(pn) })) },
            "enrollmentId" => ->(n) { @backing_store.set("enrollmentId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "integrationId" => ->(n) { @backing_store.set("integrationId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "machine" => ->(n) { @backing_store.set("machine", n.get_boolean_value) },
            "observedAt" => ->(n) { @backing_store.set("observedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "outboundMessageId" => ->(n) { @backing_store.set("outboundMessageId", n.get_string_value) },
            "providerMessageId" => ->(n) { @backing_store.set("providerMessageId", n.get_object_value(->(pn) { Sphericon::Generated::Models::MessageClickWebhookDataProviderMessageId.create_from_discriminator_value(pn) })) },
            "sendingDomain" => ->(n) { @backing_store.set("sendingDomain", n.get_object_value(->(pn) { Sphericon::Generated::Models::MessageClickWebhookDataSendingDomain.create_from_discriminator_value(pn) })) },
            "sendingSource" => ->(n) { @backing_store.set("sendingSource", n.get_enum_value(Sphericon::Generated::Models::SendingSourceKind)) },
            "surface" => ->(n) { @backing_store.set("surface", n.get_enum_value(Sphericon::Generated::Models::MessageSurface)) },
            "url" => ->(n) { @backing_store.set("url", n.get_string_value) }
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
          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_object_value("contactId", @backing_store.get("contactId"))
          writer.write_string_value("destination", @backing_store.get("destination"))
          writer.write_object_value("email", @backing_store.get("email"))
          writer.write_object_value("enrollmentId", @backing_store.get("enrollmentId"))
          writer.write_object_value("integrationId", @backing_store.get("integrationId"))
          writer.write_boolean_value("machine", @backing_store.get("machine"))
          writer.write_object_value("observedAt", @backing_store.get("observedAt"))
          writer.write_string_value("outboundMessageId", @backing_store.get("outboundMessageId"))
          writer.write_object_value("providerMessageId", @backing_store.get("providerMessageId"))
          writer.write_object_value("sendingDomain", @backing_store.get("sendingDomain"))
          writer.write_enum_value("sendingSource", @backing_store.get("sendingSource"))
          writer.write_enum_value("surface", @backing_store.get("surface"))
          writer.write_string_value("url", @backing_store.get("url"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
