# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes ConnectedSmsConfig, ConnectedTelegramConfig, GenericConfig, TelegramConfig
      class IntegrationConfig
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type ConnectedSmsConfig
        def connected_sms_config
          @backing_store.get("ConnectedSmsConfig")
        end

        def connected_sms_config=(value)
          @backing_store.set("ConnectedSmsConfig", value)
        end

        # Composed type representation for type ConnectedTelegramConfig
        def connected_telegram_config
          @backing_store.get("ConnectedTelegramConfig")
        end

        def connected_telegram_config=(value)
          @backing_store.set("ConnectedTelegramConfig", value)
        end

        # Composed type representation for type GenericConfig
        def generic_config
          @backing_store.get("GenericConfig")
        end

        def generic_config=(value)
          @backing_store.set("GenericConfig", value)
        end

        # Composed type representation for type TelegramConfig
        def telegram_config
          @backing_store.get("TelegramConfig")
        end

        def telegram_config=(value)
          @backing_store.set("TelegramConfig", value)
        end

        # Instantiates a new IntegrationConfig and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a integration_config
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = IntegrationConfig.new
          mapping_value = parse_node.get_child_node("kind")&.get_string_value
          if mapping_value&.downcase == "connectedSms".downcase
            result.connected_sms_config = Sphericon::Generated::Models::ConnectedSmsConfig.new
          elsif mapping_value&.downcase == "connectedTelegram".downcase
            result.connected_telegram_config = Sphericon::Generated::Models::ConnectedTelegramConfig.new
          elsif mapping_value&.downcase == "generic".downcase
            result.generic_config = Sphericon::Generated::Models::GenericConfig.new
          elsif mapping_value&.downcase == "telegram".downcase
            result.telegram_config = Sphericon::Generated::Models::TelegramConfig.new
          else
            result.connected_sms_config = Sphericon::Generated::Models::ConnectedSmsConfig.new
            result.connected_telegram_config = Sphericon::Generated::Models::ConnectedTelegramConfig.new
            result.generic_config = Sphericon::Generated::Models::GenericConfig.new
            result.telegram_config = Sphericon::Generated::Models::TelegramConfig.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("ConnectedSmsConfig"), @backing_store.get("ConnectedTelegramConfig"), @backing_store.get("GenericConfig"), @backing_store.get("TelegramConfig")) if @backing_store.get("ConnectedSmsConfig") || @backing_store.get("ConnectedTelegramConfig") || @backing_store.get("GenericConfig") || @backing_store.get("TelegramConfig")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("ConnectedSmsConfig"), @backing_store.get("ConnectedTelegramConfig"), @backing_store.get("GenericConfig"), @backing_store.get("TelegramConfig")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
