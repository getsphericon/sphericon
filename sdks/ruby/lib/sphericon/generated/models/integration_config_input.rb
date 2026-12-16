# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes InboxConfigInput, SesCompatibleConfigInput, SesConfigInput, SmsHttpConfigInput, SmtpConfigInput, TelegramConfigInput, TwilioApiKeyConfigInput, TwilioAuthTokenConfigInput
      class IntegrationConfigInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type InboxConfigInput
        def inbox_config_input
          @backing_store.get("InboxConfigInput")
        end

        def inbox_config_input=(value)
          @backing_store.set("InboxConfigInput", value)
        end

        # Composed type representation for type SesCompatibleConfigInput
        def ses_compatible_config_input
          @backing_store.get("SesCompatibleConfigInput")
        end

        def ses_compatible_config_input=(value)
          @backing_store.set("SesCompatibleConfigInput", value)
        end

        # Composed type representation for type SesConfigInput
        def ses_config_input
          @backing_store.get("SesConfigInput")
        end

        def ses_config_input=(value)
          @backing_store.set("SesConfigInput", value)
        end

        # Composed type representation for type SmsHttpConfigInput
        def sms_http_config_input
          @backing_store.get("SmsHttpConfigInput")
        end

        def sms_http_config_input=(value)
          @backing_store.set("SmsHttpConfigInput", value)
        end

        # Composed type representation for type SmtpConfigInput
        def smtp_config_input
          @backing_store.get("SmtpConfigInput")
        end

        def smtp_config_input=(value)
          @backing_store.set("SmtpConfigInput", value)
        end

        # Composed type representation for type TelegramConfigInput
        def telegram_config_input
          @backing_store.get("TelegramConfigInput")
        end

        def telegram_config_input=(value)
          @backing_store.set("TelegramConfigInput", value)
        end

        # Composed type representation for type TwilioApiKeyConfigInput
        def twilio_api_key_config_input
          @backing_store.get("TwilioApiKeyConfigInput")
        end

        def twilio_api_key_config_input=(value)
          @backing_store.set("TwilioApiKeyConfigInput", value)
        end

        # Composed type representation for type TwilioAuthTokenConfigInput
        def twilio_auth_token_config_input
          @backing_store.get("TwilioAuthTokenConfigInput")
        end

        def twilio_auth_token_config_input=(value)
          @backing_store.set("TwilioAuthTokenConfigInput", value)
        end

        # Instantiates a new IntegrationConfigInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a integration_config_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = IntegrationConfigInput.new
          mapping_value = parse_node.get_child_node("kind")&.get_string_value
          if mapping_value&.downcase == "inbox".downcase
            result.inbox_config_input = Sphericon::Generated::Models::InboxConfigInput.new
          elsif mapping_value&.downcase == "sesCompatible".downcase
            result.ses_compatible_config_input = Sphericon::Generated::Models::SesCompatibleConfigInput.new
          elsif mapping_value&.downcase == "ses".downcase
            result.ses_config_input = Sphericon::Generated::Models::SesConfigInput.new
          elsif mapping_value&.downcase == "smsHttp".downcase
            result.sms_http_config_input = Sphericon::Generated::Models::SmsHttpConfigInput.new
          elsif mapping_value&.downcase == "smtp".downcase
            result.smtp_config_input = Sphericon::Generated::Models::SmtpConfigInput.new
          elsif mapping_value&.downcase == "telegram".downcase
            result.telegram_config_input = Sphericon::Generated::Models::TelegramConfigInput.new
          elsif mapping_value&.downcase == "twilioApiKey".downcase
            result.twilio_api_key_config_input = Sphericon::Generated::Models::TwilioApiKeyConfigInput.new
          elsif mapping_value&.downcase == "twilioAuthToken".downcase
            result.twilio_auth_token_config_input = Sphericon::Generated::Models::TwilioAuthTokenConfigInput.new
          else
            result.inbox_config_input = Sphericon::Generated::Models::InboxConfigInput.new
            result.ses_compatible_config_input = Sphericon::Generated::Models::SesCompatibleConfigInput.new
            result.ses_config_input = Sphericon::Generated::Models::SesConfigInput.new
            result.sms_http_config_input = Sphericon::Generated::Models::SmsHttpConfigInput.new
            result.smtp_config_input = Sphericon::Generated::Models::SmtpConfigInput.new
            result.telegram_config_input = Sphericon::Generated::Models::TelegramConfigInput.new
            result.twilio_api_key_config_input = Sphericon::Generated::Models::TwilioApiKeyConfigInput.new
            result.twilio_auth_token_config_input = Sphericon::Generated::Models::TwilioAuthTokenConfigInput.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("InboxConfigInput"), @backing_store.get("SesCompatibleConfigInput"), @backing_store.get("SesConfigInput"), @backing_store.get("SmsHttpConfigInput"), @backing_store.get("SmtpConfigInput"), @backing_store.get("TelegramConfigInput"), @backing_store.get("TwilioApiKeyConfigInput"), @backing_store.get("TwilioAuthTokenConfigInput")) if @backing_store.get("InboxConfigInput") || @backing_store.get("SesCompatibleConfigInput") || @backing_store.get("SesConfigInput") || @backing_store.get("SmsHttpConfigInput") || @backing_store.get("SmtpConfigInput") || @backing_store.get("TelegramConfigInput") || @backing_store.get("TwilioApiKeyConfigInput") || @backing_store.get("TwilioAuthTokenConfigInput")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("InboxConfigInput"), @backing_store.get("SesCompatibleConfigInput"), @backing_store.get("SesConfigInput"), @backing_store.get("SmsHttpConfigInput"), @backing_store.get("SmtpConfigInput"), @backing_store.get("TelegramConfigInput"), @backing_store.get("TwilioApiKeyConfigInput"), @backing_store.get("TwilioAuthTokenConfigInput")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
