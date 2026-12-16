# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes CreateSesCompatibleConfigInput, CreateSesConfigInput, CreateSmsHttpConfigInput, CreateTelegramConfigInput, CreateTwilioApiKeyConfigInput, CreateTwilioAuthTokenConfigInput, InboxConfigInput, SmtpConfigInput
      class CreateIntegrationConfigInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type CreateSesCompatibleConfigInput
        def create_ses_compatible_config_input
          @backing_store.get("CreateSesCompatibleConfigInput")
        end

        def create_ses_compatible_config_input=(value)
          @backing_store.set("CreateSesCompatibleConfigInput", value)
        end

        # Composed type representation for type CreateSesConfigInput
        def create_ses_config_input
          @backing_store.get("CreateSesConfigInput")
        end

        def create_ses_config_input=(value)
          @backing_store.set("CreateSesConfigInput", value)
        end

        # Composed type representation for type CreateSmsHttpConfigInput
        def create_sms_http_config_input
          @backing_store.get("CreateSmsHttpConfigInput")
        end

        def create_sms_http_config_input=(value)
          @backing_store.set("CreateSmsHttpConfigInput", value)
        end

        # Composed type representation for type CreateTelegramConfigInput
        def create_telegram_config_input
          @backing_store.get("CreateTelegramConfigInput")
        end

        def create_telegram_config_input=(value)
          @backing_store.set("CreateTelegramConfigInput", value)
        end

        # Composed type representation for type CreateTwilioApiKeyConfigInput
        def create_twilio_api_key_config_input
          @backing_store.get("CreateTwilioApiKeyConfigInput")
        end

        def create_twilio_api_key_config_input=(value)
          @backing_store.set("CreateTwilioApiKeyConfigInput", value)
        end

        # Composed type representation for type CreateTwilioAuthTokenConfigInput
        def create_twilio_auth_token_config_input
          @backing_store.get("CreateTwilioAuthTokenConfigInput")
        end

        def create_twilio_auth_token_config_input=(value)
          @backing_store.set("CreateTwilioAuthTokenConfigInput", value)
        end

        # Composed type representation for type InboxConfigInput
        def inbox_config_input
          @backing_store.get("InboxConfigInput")
        end

        def inbox_config_input=(value)
          @backing_store.set("InboxConfigInput", value)
        end

        # Composed type representation for type SmtpConfigInput
        def smtp_config_input
          @backing_store.get("SmtpConfigInput")
        end

        def smtp_config_input=(value)
          @backing_store.set("SmtpConfigInput", value)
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
          if mapping_value&.downcase == "sesCompatible".downcase
            result.create_ses_compatible_config_input = Sphericon::Generated::Models::CreateSesCompatibleConfigInput.new
          elsif mapping_value&.downcase == "ses".downcase
            result.create_ses_config_input = Sphericon::Generated::Models::CreateSesConfigInput.new
          elsif mapping_value&.downcase == "smsHttp".downcase
            result.create_sms_http_config_input = Sphericon::Generated::Models::CreateSmsHttpConfigInput.new
          elsif mapping_value&.downcase == "telegram".downcase
            result.create_telegram_config_input = Sphericon::Generated::Models::CreateTelegramConfigInput.new
          elsif mapping_value&.downcase == "twilioApiKey".downcase
            result.create_twilio_api_key_config_input = Sphericon::Generated::Models::CreateTwilioApiKeyConfigInput.new
          elsif mapping_value&.downcase == "twilioAuthToken".downcase
            result.create_twilio_auth_token_config_input = Sphericon::Generated::Models::CreateTwilioAuthTokenConfigInput.new
          elsif mapping_value&.downcase == "inbox".downcase
            result.inbox_config_input = Sphericon::Generated::Models::InboxConfigInput.new
          elsif mapping_value&.downcase == "smtp".downcase
            result.smtp_config_input = Sphericon::Generated::Models::SmtpConfigInput.new
          else
            result.create_ses_compatible_config_input = Sphericon::Generated::Models::CreateSesCompatibleConfigInput.new
            result.create_ses_config_input = Sphericon::Generated::Models::CreateSesConfigInput.new
            result.create_sms_http_config_input = Sphericon::Generated::Models::CreateSmsHttpConfigInput.new
            result.create_telegram_config_input = Sphericon::Generated::Models::CreateTelegramConfigInput.new
            result.create_twilio_api_key_config_input = Sphericon::Generated::Models::CreateTwilioApiKeyConfigInput.new
            result.create_twilio_auth_token_config_input = Sphericon::Generated::Models::CreateTwilioAuthTokenConfigInput.new
            result.inbox_config_input = Sphericon::Generated::Models::InboxConfigInput.new
            result.smtp_config_input = Sphericon::Generated::Models::SmtpConfigInput.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("CreateSesCompatibleConfigInput"), @backing_store.get("CreateSesConfigInput"), @backing_store.get("CreateSmsHttpConfigInput"), @backing_store.get("CreateTelegramConfigInput"), @backing_store.get("CreateTwilioApiKeyConfigInput"), @backing_store.get("CreateTwilioAuthTokenConfigInput"), @backing_store.get("InboxConfigInput"), @backing_store.get("SmtpConfigInput")) if @backing_store.get("CreateSesCompatibleConfigInput") || @backing_store.get("CreateSesConfigInput") || @backing_store.get("CreateSmsHttpConfigInput") || @backing_store.get("CreateTelegramConfigInput") || @backing_store.get("CreateTwilioApiKeyConfigInput") || @backing_store.get("CreateTwilioAuthTokenConfigInput") || @backing_store.get("InboxConfigInput") || @backing_store.get("SmtpConfigInput")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("CreateSesCompatibleConfigInput"), @backing_store.get("CreateSesConfigInput"), @backing_store.get("CreateSmsHttpConfigInput"), @backing_store.get("CreateTelegramConfigInput"), @backing_store.get("CreateTwilioApiKeyConfigInput"), @backing_store.get("CreateTwilioAuthTokenConfigInput"), @backing_store.get("InboxConfigInput"), @backing_store.get("SmtpConfigInput")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
