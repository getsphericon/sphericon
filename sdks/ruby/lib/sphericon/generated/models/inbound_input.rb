# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The Inbound adapter an Integration reads its provider's callbacks with, and its settings, as an update writes it, discriminated by `adapter`. Changing the adapter requires its settings in full: no secret carries over. An Amazon SES integration may take `ses`; an SMTP integration may also take `postmark`, `mailgun` or `generic`; an SMS over HTTP integration may take `generic`; a Telegram integration always reads with `telegram`, and a Twilio integration with `twilio`, which no other integration takes
      class InboundInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # The adapter property
        def adapter
          @backing_store.get("adapter")
        end

        def adapter=(value)
          @backing_store.set("adapter", value)
        end

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # The Auth Token of the Twilio account, which signs every callback even when messages are sent with an API key. Rotates as `secret` of SES's event-publishing form does. A Twilio account that sends with its Auth Token has its callbacks signed with that token when a create leaves the adapter out
        def auth_token
          @backing_store.get("authToken")
        end

        def auth_token=(value)
          @backing_store.set("authToken", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The form SES's callbacks are read in, with its settings, as an update writes it. Changing the form requires the new form's settings in full: no secret carries over
        def form
          @backing_store.get("form")
        end

        def form=(value)
          @backing_store.set("form", value)
        end

        # Whether the SMS over HTTP translator forwards Inbound messages, independently of its Delivery notices. Defaults to false when omitted.
        def receives_replies
          @backing_store.get("receivesReplies")
        end

        def receives_replies=(value)
          @backing_store.set("receivesReplies", value)
        end

        # The kinds of notice, besides bounces, delays and drops, that this sender reports: a kind left out is stored but counts in no rate and no run of soft bounces. May be empty
        def reports
          @backing_store.get("reports")
        end

        def reports=(value)
          @backing_store.set("reports", value)
        end

        # The basic auth password set in the webhook URL. Rotates as `secret` of SES's event-publishing form does
        def secret
          @backing_store.get("secret")
        end

        def secret=(value)
          @backing_store.set("secret", value)
        end

        # The account-wide HTTP webhook signing key (Mailgun's Settings, API Security; not an API key). Rotates as `secret` of SES's event-publishing form does
        def signing_key
          @backing_store.get("signingKey")
        end

        def signing_key=(value)
          @backing_store.set("signingKey", value)
        end

        # The basic auth user name set in the webhook URL
        def user
          @backing_store.get("user")
        end

        def user=(value)
          @backing_store.set("user", value)
        end

        # Instantiates a new InboundInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a inbound_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          InboundInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "adapter" => ->(n) { @backing_store.set("adapter", n.get_enum_value(Sphericon::Generated::Models::InboundInputAdapter)) },
            "authToken" => ->(n) { @backing_store.set("authToken", n.get_string_value) },
            "form" => ->(n) { @backing_store.set("form", n.get_object_value(->(pn) { Sphericon::Generated::Models::SesFormInput.create_from_discriminator_value(pn) })) },
            "receivesReplies" => ->(n) { @backing_store.set("receivesReplies", n.get_boolean_value) },
            "reports" => ->(n) { @backing_store.set("reports", n.get_collection_of_enum_values(Sphericon::Generated::Models::GenericReport)) },
            "secret" => ->(n) { @backing_store.set("secret", n.get_string_value) },
            "signingKey" => ->(n) { @backing_store.set("signingKey", n.get_string_value) },
            "user" => ->(n) { @backing_store.set("user", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("adapter", @backing_store.get("adapter"))
          writer.write_string_value("authToken", @backing_store.get("authToken"))
          writer.write_object_value("form", @backing_store.get("form"))
          writer.write_boolean_value("receivesReplies", @backing_store.get("receivesReplies"))
          writer.write_collection_of_enum_values("reports", @backing_store.get("reports"))
          writer.write_string_value("secret", @backing_store.get("secret"))
          writer.write_string_value("signingKey", @backing_store.get("signingKey"))
          writer.write_string_value("user", @backing_store.get("user"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
