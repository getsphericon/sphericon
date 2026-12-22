# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The data of `telegram.unsubscribed`
      class TelegramUnsubscribedWebhookData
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

        # The broadcastId property
        def broadcast_id
          @backing_store.get("broadcastId")
        end

        def broadcast_id=(value)
          @backing_store.set("broadcastId", value)
        end

        # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
        def contact_id
          @backing_store.get("contactId")
        end

        def contact_id=(value)
          @backing_store.set("contactId", value)
        end

        # The email property
        def email
          @backing_store.get("email")
        end

        def email=(value)
          @backing_store.set("email", value)
        end

        # The integrationId property
        def integration_id
          @backing_store.get("integrationId")
        end

        def integration_id=(value)
          @backing_store.set("integrationId", value)
        end

        # The Sending source the Telegram user left. Chat and provider stops cover everything.
        def scope
          @backing_store.get("scope")
        end

        def scope=(value)
          @backing_store.set("scope", value)
        end

        # How a person stopped on a Channel (ADR 0077, ADR 0213): a STOP keyword or `/stop` (keyword), a message's unsubscribe button (button) or link, on email the page that link leads to (link), a mailbox provider's one-click request on an email's `List-Unsubscribe` link (one_click), a blocked bot (block), a send the provider refused because the person had stopped at the provider (refused_send), an opt-out recorded by hand in the app or by an Agent connection, which reached the Workspace by another route (manual), one recorded through the external API by an API token (api), the one opt-out the customer's server lifts (ADR 0270), one brought by an import from another platform (imported), one carried from the Contact's previous email or phone when it changed (address_change), or one a Rule's Action or an Automation's Step recorded (action, ADR 0277)
        def via
          @backing_store.get("via")
        end

        def via=(value)
          @backing_store.set("via", value)
        end

        # Instantiates a new TelegramUnsubscribedWebhookData and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a telegram_unsubscribed_webhook_data
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          TelegramUnsubscribedWebhookData.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "automationId" => ->(n) { @backing_store.set("automationId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "broadcastId" => ->(n) { @backing_store.set("broadcastId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "contactId" => ->(n) { @backing_store.set("contactId", n.get_string_value) },
            "email" => ->(n) { @backing_store.set("email", n.get_object_value(->(pn) { Sphericon::Generated::Models::TelegramUnsubscribedWebhookDataEmail.create_from_discriminator_value(pn) })) },
            "integrationId" => ->(n) { @backing_store.set("integrationId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "scope" => ->(n) { @backing_store.set("scope", n.get_object_value(->(pn) { Sphericon::Generated::Models::TelegramOptOutWebhookScope.create_from_discriminator_value(pn) })) },
            "via" => ->(n) { @backing_store.set("via", n.get_enum_value(Sphericon::Generated::Models::OptOutVia)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("automationId", @backing_store.get("automationId"))
          writer.write_object_value("broadcastId", @backing_store.get("broadcastId"))
          writer.write_string_value("contactId", @backing_store.get("contactId"))
          writer.write_object_value("email", @backing_store.get("email"))
          writer.write_object_value("integrationId", @backing_store.get("integrationId"))
          writer.write_object_value("scope", @backing_store.get("scope"))
          writer.write_enum_value("via", @backing_store.get("via"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
