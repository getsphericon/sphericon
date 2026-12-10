# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../models/models"
require_relative "../broadcasts"

module Sphericon
  module Generated
    module Broadcasts
      module Item
        # Composed type wrapper for classes EmailBroadcastResource, SmsBroadcastResource, TelegramBroadcastResource
        class BroadcastResource
          include MicrosoftKiotaAbstractions::Parsable
          include MicrosoftKiotaAbstractions::BackedModel

          # Stores model information.
          attr_accessor :backing_store

          # Composed type representation for type EmailBroadcastResource
          def email_broadcast_resource
            @backing_store.get("EmailBroadcastResource")
          end

          def email_broadcast_resource=(value)
            @backing_store.set("EmailBroadcastResource", value)
          end

          # Composed type representation for type SmsBroadcastResource
          def sms_broadcast_resource
            @backing_store.get("SmsBroadcastResource")
          end

          def sms_broadcast_resource=(value)
            @backing_store.set("SmsBroadcastResource", value)
          end

          # Composed type representation for type TelegramBroadcastResource
          def telegram_broadcast_resource
            @backing_store.get("TelegramBroadcastResource")
          end

          def telegram_broadcast_resource=(value)
            @backing_store.set("TelegramBroadcastResource", value)
          end

          # Instantiates a new BroadcastResource and sets the default values.
          # @return a void
          def initialize
            @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          end

          # Creates a new instance of the appropriate class based on discriminator value
          # @param parse_node The parse node to use to read the discriminator value and create the object
          # @return a broadcast_resource
          def self.create_from_discriminator_value(parse_node)
            raise StandardError, "parse_node cannot be null" if parse_node.nil?

            result = BroadcastResource.new
            mapping_value = parse_node.get_child_node("channel")&.get_string_value
            if mapping_value&.downcase == "email".downcase
              result.email_broadcast_resource = Sphericon::Generated::Models::EmailBroadcastResource.new
            elsif mapping_value&.downcase == "sms".downcase
              result.sms_broadcast_resource = Sphericon::Generated::Models::SmsBroadcastResource.new
            elsif mapping_value&.downcase == "telegram".downcase
              result.telegram_broadcast_resource = Sphericon::Generated::Models::TelegramBroadcastResource.new
            else
              result.email_broadcast_resource = Sphericon::Generated::Models::EmailBroadcastResource.new
              result.sms_broadcast_resource = Sphericon::Generated::Models::SmsBroadcastResource.new
              result.telegram_broadcast_resource = Sphericon::Generated::Models::TelegramBroadcastResource.new
            end
            result
          end

          # The deserialization information for the current model
          # @return a i_dictionary
          def get_field_deserializers
            return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("EmailBroadcastResource"), @backing_store.get("SmsBroadcastResource"), @backing_store.get("TelegramBroadcastResource")) if @backing_store.get("EmailBroadcastResource") || @backing_store.get("SmsBroadcastResource") || @backing_store.get("TelegramBroadcastResource")

            {}
          end

          # Serializes information the current object
          # @param writer Serialization writer to use to serialize this model
          # @return a void
          def serialize(writer)
            raise StandardError, "writer cannot be null" if writer.nil?

            composed_values = [@backing_store.get("EmailBroadcastResource"), @backing_store.get("SmsBroadcastResource"), @backing_store.get("TelegramBroadcastResource")].compact
            writer.write_object_value(nil, *composed_values) unless composed_values.empty?
          end
        end
      end
    end
  end
end
