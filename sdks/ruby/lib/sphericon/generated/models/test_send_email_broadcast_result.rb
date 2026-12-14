# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # What the Test send of an email broadcast did
      class TestSendEmailBroadcastResult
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

        # true when the Integration the broadcast sends through keeps what it is sent (a Test inbox):the preview was captured there, not sent to the address named.
        def captured
          @backing_store.get("captured")
        end

        def captured=(value)
          @backing_store.set("captured", value)
        end

        # The From address of the preview: the Workspace's own on a verified Sending domain, or else theSystem sender, which is not the address Contacts will see (ADR 0041). It is the Systemsender's address exactly when `sender` is `system`.
        def from
          @backing_store.get("from")
        end

        def from=(value)
          @backing_store.set("from", value)
        end

        # The sender that made the Test send: the System sender, or the Integration the broadcast sends through (ADR 0256)
        def sender
          @backing_store.get("sender")
        end

        def sender=(value)
          @backing_store.set("sender", value)
        end

        # Instantiates a new TestSendEmailBroadcastResult and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a test_send_email_broadcast_result
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          TestSendEmailBroadcastResult.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "captured" => ->(n) { @backing_store.set("captured", n.get_boolean_value) },
            "from" => ->(n) { @backing_store.set("from", n.get_string_value) },
            "sender" => ->(n) { @backing_store.set("sender", n.get_enum_value(Sphericon::Generated::Models::TestSendSender)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_boolean_value("captured", @backing_store.get("captured"))
          writer.write_string_value("from", @backing_store.get("from"))
          writer.write_enum_value("sender", @backing_store.get("sender"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
