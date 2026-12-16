# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes AutomationEmailFigures, AutomationSmsFigures, AutomationTelegramFigures
      class AutomationChannelFigures
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Composed type representation for type AutomationEmailFigures
        def automation_email_figures
          @backing_store.get("AutomationEmailFigures")
        end

        def automation_email_figures=(value)
          @backing_store.set("AutomationEmailFigures", value)
        end

        # Composed type representation for type AutomationSmsFigures
        def automation_sms_figures
          @backing_store.get("AutomationSmsFigures")
        end

        def automation_sms_figures=(value)
          @backing_store.set("AutomationSmsFigures", value)
        end

        # Composed type representation for type AutomationTelegramFigures
        def automation_telegram_figures
          @backing_store.get("AutomationTelegramFigures")
        end

        def automation_telegram_figures=(value)
          @backing_store.set("AutomationTelegramFigures", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Instantiates a new AutomationChannelFigures and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_channel_figures
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = AutomationChannelFigures.new
          mapping_value = parse_node.get_child_node("channel")&.get_string_value
          if mapping_value&.downcase == "email".downcase
            result.automation_email_figures = Sphericon::Generated::Models::AutomationEmailFigures.new
          elsif mapping_value&.downcase == "sms".downcase
            result.automation_sms_figures = Sphericon::Generated::Models::AutomationSmsFigures.new
          elsif mapping_value&.downcase == "telegram".downcase
            result.automation_telegram_figures = Sphericon::Generated::Models::AutomationTelegramFigures.new
          else
            result.automation_email_figures = Sphericon::Generated::Models::AutomationEmailFigures.new
            result.automation_sms_figures = Sphericon::Generated::Models::AutomationSmsFigures.new
            result.automation_telegram_figures = Sphericon::Generated::Models::AutomationTelegramFigures.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("AutomationEmailFigures"), @backing_store.get("AutomationSmsFigures"), @backing_store.get("AutomationTelegramFigures")) if @backing_store.get("AutomationEmailFigures") || @backing_store.get("AutomationSmsFigures") || @backing_store.get("AutomationTelegramFigures")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("AutomationEmailFigures"), @backing_store.get("AutomationSmsFigures"), @backing_store.get("AutomationTelegramFigures")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
