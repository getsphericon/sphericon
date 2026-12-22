# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The data of `contact.opt_outs_carried`
      class OptOutsCarriedWebhookData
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

        # A Channel whose messages track opens and clicks, so a Destination on it can consent to being tracked (ADR 0120)
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
        def contact_id
          @backing_store.get("contactId")
        end

        def contact_id=(value)
          @backing_store.set("contactId", value)
        end

        # The Contact's new address, on email
        def email
          @backing_store.get("email")
        end

        def email=(value)
          @backing_store.set("email", value)
        end

        # The observedAt property
        def observed_at
          @backing_store.get("observedAt")
        end

        def observed_at=(value)
          @backing_store.set("observedAt", value)
        end

        # The Contact's new number, on sms
        def phone
          @backing_store.get("phone")
        end

        def phone=(value)
          @backing_store.set("phone", value)
        end

        # The Sending sources whose Unsubscribes were carried to the new destination
        def sources
          @backing_store.get("sources")
        end

        def sources=(value)
          @backing_store.set("sources", value)
        end

        # How they came: `address_change`
        def via
          @backing_store.get("via")
        end

        def via=(value)
          @backing_store.set("via", value)
        end

        # Instantiates a new OptOutsCarriedWebhookData and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a opt_outs_carried_webhook_data
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          OptOutsCarriedWebhookData.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::EngagementTrackingChannel)) },
            "contactId" => ->(n) { @backing_store.set("contactId", n.get_string_value) },
            "email" => ->(n) { @backing_store.set("email", n.get_object_value(->(pn) { Sphericon::Generated::Models::OptOutsCarriedWebhookDataEmail.create_from_discriminator_value(pn) })) },
            "observedAt" => ->(n) { @backing_store.set("observedAt", n.get_date_time_value) },
            "phone" => ->(n) { @backing_store.set("phone", n.get_object_value(->(pn) { Sphericon::Generated::Models::OptOutsCarriedWebhookDataPhone.create_from_discriminator_value(pn) })) },
            "sources" => ->(n) { @backing_store.set("sources", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::CarriedSourceWebhookData.create_from_discriminator_value(pn) })) },
            "via" => ->(n) { @backing_store.set("via", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_string_value("contactId", @backing_store.get("contactId"))
          writer.write_object_value("email", @backing_store.get("email"))
          writer.write_date_time_value("observedAt", @backing_store.get("observedAt"))
          writer.write_object_value("phone", @backing_store.get("phone"))
          writer.write_collection_of_object_values("sources", @backing_store.get("sources"))
          writer.write_string_value("via", @backing_store.get("via"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
