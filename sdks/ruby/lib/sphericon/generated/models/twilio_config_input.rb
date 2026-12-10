# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Workspace's own Twilio account on the `sms` channel. Saving it reads the sender with the credentials (a wrong or revoked key is a 422) and points the sender's inbound messages, and a Messaging Service's delivery reports, at the integration's hook. The Auth Token that signs Twilio's callbacks is the `twilio` Preset's `auth_token` param, kept and rotated apart from these credentials
      class TwilioConfigInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # The Account SID (`AC…`)
        def account_sid
          @backing_store.get("accountSid")
        end

        def account_sid=(value)
          @backing_store.set("accountSid", value)
        end

        # An API key's SID (`SK…`) to send with; omit or null to send with the Account SID and its Auth Token
        def api_key_sid
          @backing_store.get("apiKeySid")
        end

        def api_key_sid=(value)
          @backing_store.set("apiKeySid", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # What messages go out from: a phone number of the account in E.164 (`+15017250604`), an alphanumeric sender ID of up to 11 characters, or a Messaging Service SID (`MG…`)
        def from
          @backing_store.get("from")
        end

        def from=(value)
          @backing_store.set("from", value)
        end

        # The kind property
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # The API key's secret, or the Auth Token when no API key is given. Write-only: blank on an update keeps the stored one while the Account SID and the API key stay the same
        def secret
          @backing_store.get("secret")
        end

        def secret=(value)
          @backing_store.set("secret", value)
        end

        # Instantiates a new TwilioConfigInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a twilio_config_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          TwilioConfigInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "accountSid" => ->(n) { @backing_store.set("accountSid", n.get_string_value) },
            "apiKeySid" => ->(n) { @backing_store.set("apiKeySid", n.get_object_value(->(pn) { Sphericon::Generated::Models::TwilioConfigInputApiKeySid.create_from_discriminator_value(pn) })) },
            "from" => ->(n) { @backing_store.set("from", n.get_string_value) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::TwilioConfigInputKind)) },
            "secret" => ->(n) { @backing_store.set("secret", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("accountSid", @backing_store.get("accountSid"))
          writer.write_object_value("apiKeySid", @backing_store.get("apiKeySid"))
          writer.write_string_value("from", @backing_store.get("from"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_string_value("secret", @backing_store.get("secret"))
        end
      end
    end
  end
end
