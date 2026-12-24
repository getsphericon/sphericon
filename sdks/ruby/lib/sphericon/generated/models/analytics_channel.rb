# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes AnalyticsEmailRow, AnalyticsSmsRow, AnalyticsTelegramRow
      class AnalyticsChannel
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Composed type representation for type AnalyticsEmailRow
        def analytics_email_row
          @backing_store.get("AnalyticsEmailRow")
        end

        def analytics_email_row=(value)
          @backing_store.set("AnalyticsEmailRow", value)
        end

        # Composed type representation for type AnalyticsSmsRow
        def analytics_sms_row
          @backing_store.get("AnalyticsSmsRow")
        end

        def analytics_sms_row=(value)
          @backing_store.set("AnalyticsSmsRow", value)
        end

        # Composed type representation for type AnalyticsTelegramRow
        def analytics_telegram_row
          @backing_store.get("AnalyticsTelegramRow")
        end

        def analytics_telegram_row=(value)
          @backing_store.set("AnalyticsTelegramRow", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Instantiates a new AnalyticsChannel and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a analytics_channel
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = AnalyticsChannel.new
          mapping_value = parse_node.get_child_node("channel")&.get_string_value
          if mapping_value&.downcase == "email".downcase
            result.analytics_email_row = Sphericon::Generated::Models::AnalyticsEmailRow.new
          elsif mapping_value&.downcase == "sms".downcase
            result.analytics_sms_row = Sphericon::Generated::Models::AnalyticsSmsRow.new
          elsif mapping_value&.downcase == "telegram".downcase
            result.analytics_telegram_row = Sphericon::Generated::Models::AnalyticsTelegramRow.new
          else
            result.analytics_email_row = Sphericon::Generated::Models::AnalyticsEmailRow.new
            result.analytics_sms_row = Sphericon::Generated::Models::AnalyticsSmsRow.new
            result.analytics_telegram_row = Sphericon::Generated::Models::AnalyticsTelegramRow.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("AnalyticsEmailRow"), @backing_store.get("AnalyticsSmsRow"), @backing_store.get("AnalyticsTelegramRow")) if @backing_store.get("AnalyticsEmailRow") || @backing_store.get("AnalyticsSmsRow") || @backing_store.get("AnalyticsTelegramRow")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("AnalyticsEmailRow"), @backing_store.get("AnalyticsSmsRow"), @backing_store.get("AnalyticsTelegramRow")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
