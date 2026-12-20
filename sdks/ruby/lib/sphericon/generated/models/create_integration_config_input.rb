# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes ConnectedSesConfigInput, ConnectedSmsConfigInput, ConnectedSmtpConfigInput, ConnectedTelegramConfigInput, GenericConfigInput
      class CreateIntegrationConfigInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type ConnectedSesConfigInput
        def connected_ses_config_input
          @backing_store.get("ConnectedSesConfigInput")
        end

        def connected_ses_config_input=(value)
          @backing_store.set("ConnectedSesConfigInput", value)
        end

        # Composed type representation for type ConnectedSmsConfigInput
        def connected_sms_config_input
          @backing_store.get("ConnectedSmsConfigInput")
        end

        def connected_sms_config_input=(value)
          @backing_store.set("ConnectedSmsConfigInput", value)
        end

        # Composed type representation for type ConnectedSmtpConfigInput
        def connected_smtp_config_input
          @backing_store.get("ConnectedSmtpConfigInput")
        end

        def connected_smtp_config_input=(value)
          @backing_store.set("ConnectedSmtpConfigInput", value)
        end

        # Composed type representation for type ConnectedTelegramConfigInput
        def connected_telegram_config_input
          @backing_store.get("ConnectedTelegramConfigInput")
        end

        def connected_telegram_config_input=(value)
          @backing_store.set("ConnectedTelegramConfigInput", value)
        end

        # Composed type representation for type GenericConfigInput
        def generic_config_input
          @backing_store.get("GenericConfigInput")
        end

        def generic_config_input=(value)
          @backing_store.set("GenericConfigInput", value)
        end

        # Instantiates a new CreateIntegrationConfigInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a create_integration_config_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = CreateIntegrationConfigInput.new
          mapping_value = parse_node.get_child_node("kind")&.get_string_value
          if mapping_value&.downcase == "connectedSes".downcase
            result.connected_ses_config_input = Sphericon::Generated::Models::ConnectedSesConfigInput.new
          elsif mapping_value&.downcase == "connectedSms".downcase
            result.connected_sms_config_input = Sphericon::Generated::Models::ConnectedSmsConfigInput.new
          elsif mapping_value&.downcase == "connectedSmtp".downcase
            result.connected_smtp_config_input = Sphericon::Generated::Models::ConnectedSmtpConfigInput.new
          elsif mapping_value&.downcase == "connectedTelegram".downcase
            result.connected_telegram_config_input = Sphericon::Generated::Models::ConnectedTelegramConfigInput.new
          elsif mapping_value&.downcase == "generic".downcase
            result.generic_config_input = Sphericon::Generated::Models::GenericConfigInput.new
          else
            result.connected_ses_config_input = Sphericon::Generated::Models::ConnectedSesConfigInput.new
            result.connected_sms_config_input = Sphericon::Generated::Models::ConnectedSmsConfigInput.new
            result.connected_smtp_config_input = Sphericon::Generated::Models::ConnectedSmtpConfigInput.new
            result.connected_telegram_config_input = Sphericon::Generated::Models::ConnectedTelegramConfigInput.new
            result.generic_config_input = Sphericon::Generated::Models::GenericConfigInput.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("ConnectedSesConfigInput"), @backing_store.get("ConnectedSmsConfigInput"), @backing_store.get("ConnectedSmtpConfigInput"), @backing_store.get("ConnectedTelegramConfigInput"), @backing_store.get("GenericConfigInput")) if @backing_store.get("ConnectedSesConfigInput") || @backing_store.get("ConnectedSmsConfigInput") || @backing_store.get("ConnectedSmtpConfigInput") || @backing_store.get("ConnectedTelegramConfigInput") || @backing_store.get("GenericConfigInput")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("ConnectedSesConfigInput"), @backing_store.get("ConnectedSmsConfigInput"), @backing_store.get("ConnectedSmtpConfigInput"), @backing_store.get("ConnectedTelegramConfigInput"), @backing_store.get("GenericConfigInput")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
