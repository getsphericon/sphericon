# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Twilio account without its secret
      class TwilioConfig
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # The Account SID
        def account_sid
          @backing_store.get("accountSid")
        end

        def account_sid=(value)
          @backing_store.set("accountSid", value)
        end

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # The API key messages are sent with; null when they are sent with the Auth Token
        def api_key_sid
          @backing_store.get("apiKeySid")
        end

        def api_key_sid=(value)
          @backing_store.set("apiKeySid", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Whether connecting pointed the sender's callbacks at the hook. False for an alphanumeric sender ID, which receives nothing, and when the credentials may not change the sender: then paste `hookUrl` into Twilio as the sender's inbound and status callback
        def callbacks_set
          @backing_store.get("callbacksSet")
        end

        def callbacks_set=(value)
          @backing_store.set("callbacksSet", value)
        end

        # What messages go out from
        def from
          @backing_store.get("from")
        end

        def from=(value)
          @backing_store.set("from", value)
        end

        # What kind of sender `from` is
        def from_kind
          @backing_store.get("fromKind")
        end

        def from_kind=(value)
          @backing_store.set("fromKind", value)
        end

        # The kind property
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # Instantiates a new TwilioConfig and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a twilio_config
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          TwilioConfig.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "accountSid" => ->(n) { @backing_store.set("accountSid", n.get_string_value) },
            "apiKeySid" => ->(n) { @backing_store.set("apiKeySid", n.get_object_value(->(pn) { Sphericon::Generated::Models::TwilioConfigApiKeySid.create_from_discriminator_value(pn) })) },
            "callbacksSet" => ->(n) { @backing_store.set("callbacksSet", n.get_boolean_value) },
            "from" => ->(n) { @backing_store.set("from", n.get_string_value) },
            "fromKind" => ->(n) { @backing_store.set("fromKind", n.get_enum_value(Sphericon::Generated::Models::SmsFromKind)) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::TwilioConfigKind)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("accountSid", @backing_store.get("accountSid"))
          writer.write_object_value("apiKeySid", @backing_store.get("apiKeySid"))
          writer.write_boolean_value("callbacksSet", @backing_store.get("callbacksSet"))
          writer.write_string_value("from", @backing_store.get("from"))
          writer.write_enum_value("fromKind", @backing_store.get("fromKind"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
