# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes InboxConfig, SesCompatibleConfig, SesConfig, SmtpConfig, TelegramConfig, TwilioConfig
      class IntegrationConfig
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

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

        # Composed type representation for type TwilioConfig
        def twilio_config
          @backing_store.get("TwilioConfig")
        end

        def twilio_config=(value)
          @backing_store.set("TwilioConfig", value)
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
          if mapping_value&.downcase == "inbox".downcase
            result.inbox_config = Sphericon::Generated::Models::InboxConfig.new
          elsif mapping_value&.downcase == "sesCompatible".downcase
            result.ses_compatible_config = Sphericon::Generated::Models::SesCompatibleConfig.new
          elsif mapping_value&.downcase == "ses".downcase
            result.ses_config = Sphericon::Generated::Models::SesConfig.new
          elsif mapping_value&.downcase == "smtp".downcase
            result.smtp_config = Sphericon::Generated::Models::SmtpConfig.new
          elsif mapping_value&.downcase == "telegram".downcase
            result.telegram_config = Sphericon::Generated::Models::TelegramConfig.new
          elsif mapping_value&.downcase == "twilio".downcase
            result.twilio_config = Sphericon::Generated::Models::TwilioConfig.new
          else
            result.inbox_config = Sphericon::Generated::Models::InboxConfig.new
            result.ses_compatible_config = Sphericon::Generated::Models::SesCompatibleConfig.new
            result.ses_config = Sphericon::Generated::Models::SesConfig.new
            result.smtp_config = Sphericon::Generated::Models::SmtpConfig.new
            result.telegram_config = Sphericon::Generated::Models::TelegramConfig.new
            result.twilio_config = Sphericon::Generated::Models::TwilioConfig.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("InboxConfig"), @backing_store.get("SesCompatibleConfig"), @backing_store.get("SesConfig"), @backing_store.get("SmtpConfig"), @backing_store.get("TelegramConfig"), @backing_store.get("TwilioConfig")) if @backing_store.get("InboxConfig") || @backing_store.get("SesCompatibleConfig") || @backing_store.get("SesConfig") || @backing_store.get("SmtpConfig") || @backing_store.get("TelegramConfig") || @backing_store.get("TwilioConfig")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("InboxConfig"), @backing_store.get("SesCompatibleConfig"), @backing_store.get("SesConfig"), @backing_store.get("SmtpConfig"), @backing_store.get("TelegramConfig"), @backing_store.get("TwilioConfig")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
