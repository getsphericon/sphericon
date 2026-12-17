# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes ConnectedSesConfig, ConnectedSmsConfig, ConnectedSmtpConfig, ConnectedTelegramConfig, InboxConfig, SesCompatibleConfig, SesConfig, SmtpConfig, TelegramConfig, TwilioApiKeyConfig, TwilioAuthTokenConfig
      class IntegrationConfig
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type ConnectedSesConfig
        def connected_ses_config
          @backing_store.get("ConnectedSesConfig")
        end

        def connected_ses_config=(value)
          @backing_store.set("ConnectedSesConfig", value)
        end

        # Composed type representation for type ConnectedSmsConfig
        def connected_sms_config
          @backing_store.get("ConnectedSmsConfig")
        end

        def connected_sms_config=(value)
          @backing_store.set("ConnectedSmsConfig", value)
        end

        # Composed type representation for type ConnectedSmtpConfig
        def connected_smtp_config
          @backing_store.get("ConnectedSmtpConfig")
        end

        def connected_smtp_config=(value)
          @backing_store.set("ConnectedSmtpConfig", value)
        end

        # Composed type representation for type ConnectedTelegramConfig
        def connected_telegram_config
          @backing_store.get("ConnectedTelegramConfig")
        end

        def connected_telegram_config=(value)
          @backing_store.set("ConnectedTelegramConfig", value)
        end

        # Composed type representation for type InboxConfig
        def inbox_config
          @backing_store.get("InboxConfig")
        end

        def inbox_config=(value)
          @backing_store.set("InboxConfig", value)
        end

        # Composed type representation for type SesCompatibleConfig
        def ses_compatible_config
          @backing_store.get("SesCompatibleConfig")
        end

        def ses_compatible_config=(value)
          @backing_store.set("SesCompatibleConfig", value)
        end

        # Composed type representation for type SesConfig
        def ses_config
          @backing_store.get("SesConfig")
        end

        def ses_config=(value)
          @backing_store.set("SesConfig", value)
        end

        # Composed type representation for type SmtpConfig
        def smtp_config
          @backing_store.get("SmtpConfig")
        end

        def smtp_config=(value)
          @backing_store.set("SmtpConfig", value)
        end

        # Composed type representation for type TelegramConfig
        def telegram_config
          @backing_store.get("TelegramConfig")
        end

        def telegram_config=(value)
          @backing_store.set("TelegramConfig", value)
        end

        # Composed type representation for type TwilioApiKeyConfig
        def twilio_api_key_config
          @backing_store.get("TwilioApiKeyConfig")
        end

        def twilio_api_key_config=(value)
          @backing_store.set("TwilioApiKeyConfig", value)
        end

        # Composed type representation for type TwilioAuthTokenConfig
        def twilio_auth_token_config
          @backing_store.get("TwilioAuthTokenConfig")
        end

        def twilio_auth_token_config=(value)
          @backing_store.set("TwilioAuthTokenConfig", value)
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
          if mapping_value&.downcase == "connectedSes".downcase
            result.connected_ses_config = Sphericon::Generated::Models::ConnectedSesConfig.new
          elsif mapping_value&.downcase == "connectedSms".downcase
            result.connected_sms_config = Sphericon::Generated::Models::ConnectedSmsConfig.new
          elsif mapping_value&.downcase == "connectedSmtp".downcase
            result.connected_smtp_config = Sphericon::Generated::Models::ConnectedSmtpConfig.new
          elsif mapping_value&.downcase == "connectedTelegram".downcase
            result.connected_telegram_config = Sphericon::Generated::Models::ConnectedTelegramConfig.new
          elsif mapping_value&.downcase == "inbox".downcase
            result.inbox_config = Sphericon::Generated::Models::InboxConfig.new
          elsif mapping_value&.downcase == "sesCompatible".downcase
            result.ses_compatible_config = Sphericon::Generated::Models::SesCompatibleConfig.new
          elsif mapping_value&.downcase == "ses".downcase
            result.ses_config = Sphericon::Generated::Models::SesConfig.new
          elsif mapping_value&.downcase == "smtp".downcase
            result.smtp_config = Sphericon::Generated::Models::SmtpConfig.new
          elsif mapping_value&.downcase == "telegram".downcase
            result.telegram_config = Sphericon::Generated::Models::TelegramConfig.new
          elsif mapping_value&.downcase == "twilioApiKey".downcase
            result.twilio_api_key_config = Sphericon::Generated::Models::TwilioApiKeyConfig.new
          elsif mapping_value&.downcase == "twilioAuthToken".downcase
            result.twilio_auth_token_config = Sphericon::Generated::Models::TwilioAuthTokenConfig.new
          else
            result.connected_ses_config = Sphericon::Generated::Models::ConnectedSesConfig.new
            result.connected_sms_config = Sphericon::Generated::Models::ConnectedSmsConfig.new
            result.connected_smtp_config = Sphericon::Generated::Models::ConnectedSmtpConfig.new
            result.connected_telegram_config = Sphericon::Generated::Models::ConnectedTelegramConfig.new
            result.inbox_config = Sphericon::Generated::Models::InboxConfig.new
            result.ses_compatible_config = Sphericon::Generated::Models::SesCompatibleConfig.new
            result.ses_config = Sphericon::Generated::Models::SesConfig.new
            result.smtp_config = Sphericon::Generated::Models::SmtpConfig.new
            result.telegram_config = Sphericon::Generated::Models::TelegramConfig.new
            result.twilio_api_key_config = Sphericon::Generated::Models::TwilioApiKeyConfig.new
            result.twilio_auth_token_config = Sphericon::Generated::Models::TwilioAuthTokenConfig.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("ConnectedSesConfig"), @backing_store.get("ConnectedSmsConfig"), @backing_store.get("ConnectedSmtpConfig"), @backing_store.get("ConnectedTelegramConfig"), @backing_store.get("InboxConfig"), @backing_store.get("SesCompatibleConfig"), @backing_store.get("SesConfig"), @backing_store.get("SmtpConfig"), @backing_store.get("TelegramConfig"), @backing_store.get("TwilioApiKeyConfig"), @backing_store.get("TwilioAuthTokenConfig")) if @backing_store.get("ConnectedSesConfig") || @backing_store.get("ConnectedSmsConfig") || @backing_store.get("ConnectedSmtpConfig") || @backing_store.get("ConnectedTelegramConfig") || @backing_store.get("InboxConfig") || @backing_store.get("SesCompatibleConfig") || @backing_store.get("SesConfig") || @backing_store.get("SmtpConfig") || @backing_store.get("TelegramConfig") || @backing_store.get("TwilioApiKeyConfig") || @backing_store.get("TwilioAuthTokenConfig")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("ConnectedSesConfig"), @backing_store.get("ConnectedSmsConfig"), @backing_store.get("ConnectedSmtpConfig"), @backing_store.get("ConnectedTelegramConfig"), @backing_store.get("InboxConfig"), @backing_store.get("SesCompatibleConfig"), @backing_store.get("SesConfig"), @backing_store.get("SmtpConfig"), @backing_store.get("TelegramConfig"), @backing_store.get("TwilioApiKeyConfig"), @backing_store.get("TwilioAuthTokenConfig")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
