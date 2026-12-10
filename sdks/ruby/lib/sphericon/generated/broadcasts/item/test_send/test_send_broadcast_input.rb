# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../../models/models"
require_relative "../../broadcasts"
require_relative "../item"

module Sphericon
  module Generated
    module Broadcasts
      module Item
        module TestSend
          # Composed type wrapper for classes TestSendEmailBroadcastInput, TestSendSmsBroadcastInput
          class TestSendBroadcastInput
            include MicrosoftKiotaAbstractions::Parsable
            include MicrosoftKiotaAbstractions::BackedModel

            # Stores model information.
            attr_accessor :backing_store

            # Composed type representation for type TestSendEmailBroadcastInput
            def test_send_email_broadcast_input
              @backing_store.get("TestSendEmailBroadcastInput")
            end

            def test_send_email_broadcast_input=(value)
              @backing_store.set("TestSendEmailBroadcastInput", value)
            end

            # Composed type representation for type TestSendSmsBroadcastInput
            def test_send_sms_broadcast_input
              @backing_store.get("TestSendSmsBroadcastInput")
            end

            def test_send_sms_broadcast_input=(value)
              @backing_store.set("TestSendSmsBroadcastInput", value)
            end

            # Instantiates a new TestSendBroadcastInput and sets the default values.
            # @return a void
            def initialize
              @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
            end

            # Creates a new instance of the appropriate class based on discriminator value
            # @param parse_node The parse node to use to read the discriminator value and create the object
            # @return a test_send_broadcast_input
            def self.create_from_discriminator_value(parse_node)
              raise StandardError, "parse_node cannot be null" if parse_node.nil?

              result = TestSendBroadcastInput.new
              mapping_value = parse_node.get_child_node("channel")&.get_string_value
              if mapping_value&.downcase == "email".downcase
                result.test_send_email_broadcast_input = Sphericon::Generated::Models::TestSendEmailBroadcastInput.new
              elsif mapping_value&.downcase == "sms".downcase
                result.test_send_sms_broadcast_input = Sphericon::Generated::Models::TestSendSmsBroadcastInput.new
              else
                result.test_send_email_broadcast_input = Sphericon::Generated::Models::TestSendEmailBroadcastInput.new
                result.test_send_sms_broadcast_input = Sphericon::Generated::Models::TestSendSmsBroadcastInput.new
              end
              result
            end

            # The deserialization information for the current model
            # @return a i_dictionary
            def get_field_deserializers
              return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("TestSendEmailBroadcastInput"), @backing_store.get("TestSendSmsBroadcastInput")) if @backing_store.get("TestSendEmailBroadcastInput") || @backing_store.get("TestSendSmsBroadcastInput")

              {}
            end

            # Serializes information the current object
            # @param writer Serialization writer to use to serialize this model
            # @return a void
            def serialize(writer)
              raise StandardError, "writer cannot be null" if writer.nil?

              composed_values = [@backing_store.get("TestSendEmailBroadcastInput"), @backing_store.get("TestSendSmsBroadcastInput")].compact
              writer.write_object_value(nil, *composed_values) unless composed_values.empty?
            end
          end
        end
      end
    end
  end
end
