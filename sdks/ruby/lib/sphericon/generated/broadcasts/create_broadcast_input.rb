# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../models/models"

module Sphericon
  module Generated
    module Broadcasts
      # Composed type wrapper for classes CreateEmailBroadcastInput, CreateSmsBroadcastInput, CreateTelegramBroadcastInput
      class CreateBroadcastInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type CreateEmailBroadcastInput
        def create_email_broadcast_input
          @backing_store.get("CreateEmailBroadcastInput")
        end

        def create_email_broadcast_input=(value)
          @backing_store.set("CreateEmailBroadcastInput", value)
        end

        # Composed type representation for type CreateSmsBroadcastInput
        def create_sms_broadcast_input
          @backing_store.get("CreateSmsBroadcastInput")
        end

        def create_sms_broadcast_input=(value)
          @backing_store.set("CreateSmsBroadcastInput", value)
        end

        # Composed type representation for type CreateTelegramBroadcastInput
        def create_telegram_broadcast_input
          @backing_store.get("CreateTelegramBroadcastInput")
        end

        def create_telegram_broadcast_input=(value)
          @backing_store.set("CreateTelegramBroadcastInput", value)
        end

        # Instantiates a new CreateBroadcastInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a create_broadcast_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = CreateBroadcastInput.new
          mapping_value = parse_node.get_child_node("channel")&.get_string_value
          if mapping_value&.downcase == "email".downcase
            result.create_email_broadcast_input = Sphericon::Generated::Models::CreateEmailBroadcastInput.new
          elsif mapping_value&.downcase == "sms".downcase
            result.create_sms_broadcast_input = Sphericon::Generated::Models::CreateSmsBroadcastInput.new
          elsif mapping_value&.downcase == "telegram".downcase
            result.create_telegram_broadcast_input = Sphericon::Generated::Models::CreateTelegramBroadcastInput.new
          else
            result.create_email_broadcast_input = Sphericon::Generated::Models::CreateEmailBroadcastInput.new
            result.create_sms_broadcast_input = Sphericon::Generated::Models::CreateSmsBroadcastInput.new
            result.create_telegram_broadcast_input = Sphericon::Generated::Models::CreateTelegramBroadcastInput.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("CreateEmailBroadcastInput"), @backing_store.get("CreateSmsBroadcastInput"), @backing_store.get("CreateTelegramBroadcastInput")) if @backing_store.get("CreateEmailBroadcastInput") || @backing_store.get("CreateSmsBroadcastInput") || @backing_store.get("CreateTelegramBroadcastInput")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("CreateEmailBroadcastInput"), @backing_store.get("CreateSmsBroadcastInput"), @backing_store.get("CreateTelegramBroadcastInput")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
