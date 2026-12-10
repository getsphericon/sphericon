# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../models/models"
require_relative "../broadcasts"

module Sphericon
  module Generated
    module Broadcasts
      module Item
        # Composed type wrapper for classes UpdateEmailBroadcastInput, UpdateSmsBroadcastInput, UpdateTelegramBroadcastInput
        class UpdateBroadcastInput
          include MicrosoftKiotaAbstractions::Parsable
          include MicrosoftKiotaAbstractions::BackedModel

          # Stores model information.
          attr_accessor :backing_store

          # Composed type representation for type UpdateEmailBroadcastInput
          def update_email_broadcast_input
            @backing_store.get("UpdateEmailBroadcastInput")
          end

          def update_email_broadcast_input=(value)
            @backing_store.set("UpdateEmailBroadcastInput", value)
          end

          # Composed type representation for type UpdateSmsBroadcastInput
          def update_sms_broadcast_input
            @backing_store.get("UpdateSmsBroadcastInput")
          end

          def update_sms_broadcast_input=(value)
            @backing_store.set("UpdateSmsBroadcastInput", value)
          end

          # Composed type representation for type UpdateTelegramBroadcastInput
          def update_telegram_broadcast_input
            @backing_store.get("UpdateTelegramBroadcastInput")
          end

          def update_telegram_broadcast_input=(value)
            @backing_store.set("UpdateTelegramBroadcastInput", value)
          end

          # Instantiates a new UpdateBroadcastInput and sets the default values.
          # @return a void
          def initialize
            @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          end

          # Creates a new instance of the appropriate class based on discriminator value
          # @param parse_node The parse node to use to read the discriminator value and create the object
          # @return a update_broadcast_input
          def self.create_from_discriminator_value(parse_node)
            raise StandardError, "parse_node cannot be null" if parse_node.nil?

            result = UpdateBroadcastInput.new
            mapping_value = parse_node.get_child_node("channel")&.get_string_value
            if mapping_value&.downcase == "email".downcase
              result.update_email_broadcast_input = Sphericon::Generated::Models::UpdateEmailBroadcastInput.new
            elsif mapping_value&.downcase == "sms".downcase
              result.update_sms_broadcast_input = Sphericon::Generated::Models::UpdateSmsBroadcastInput.new
            elsif mapping_value&.downcase == "telegram".downcase
              result.update_telegram_broadcast_input = Sphericon::Generated::Models::UpdateTelegramBroadcastInput.new
            else
              result.update_email_broadcast_input = Sphericon::Generated::Models::UpdateEmailBroadcastInput.new
              result.update_sms_broadcast_input = Sphericon::Generated::Models::UpdateSmsBroadcastInput.new
              result.update_telegram_broadcast_input = Sphericon::Generated::Models::UpdateTelegramBroadcastInput.new
            end
            result
          end

          # The deserialization information for the current model
          # @return a i_dictionary
          def get_field_deserializers
            return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("UpdateEmailBroadcastInput"), @backing_store.get("UpdateSmsBroadcastInput"), @backing_store.get("UpdateTelegramBroadcastInput")) if @backing_store.get("UpdateEmailBroadcastInput") || @backing_store.get("UpdateSmsBroadcastInput") || @backing_store.get("UpdateTelegramBroadcastInput")

            {}
          end

          # Serializes information the current object
          # @param writer Serialization writer to use to serialize this model
          # @return a void
          def serialize(writer)
            raise StandardError, "writer cannot be null" if writer.nil?

            composed_values = [@backing_store.get("UpdateEmailBroadcastInput"), @backing_store.get("UpdateSmsBroadcastInput"), @backing_store.get("UpdateTelegramBroadcastInput")].compact
            writer.write_object_value(nil, *composed_values) unless composed_values.empty?
          end
        end
      end
    end
  end
end
