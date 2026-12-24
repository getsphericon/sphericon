# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      class AnalyticsTelegramRow
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The channel property
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # Telegram over some Report days. Telegram reports no delivery and no opens.
        def current
          @backing_store.get("current")
        end

        def current=(value)
          @backing_store.set("current", value)
        end

        # Telegram over some Report days. Telegram reports no delivery and no opens.
        def previous
          @backing_store.get("previous")
        end

        def previous=(value)
          @backing_store.set("previous", value)
        end

        # The same of the messages sent in the period before
        def previous_revenue_per_recipient
          @backing_store.get("previousRevenuePerRecipient")
        end

        def previous_revenue_per_recipient=(value)
          @backing_store.set("previousRevenuePerRecipient", value)
        end

        # Contacts a marketing Broadcast on the Channel would reach now
        def reachable
          @backing_store.get("reachable")
        end

        def reachable=(value)
          @backing_store.set("reachable", value)
        end

        # What the messages sent in the period earned, whenever the Orders were paid. It is not a part of `attributedRevenue`, which is by the day of the Order.
        def revenue_per_recipient
          @backing_store.get("revenuePerRecipient")
        end

        def revenue_per_recipient=(value)
          @backing_store.set("revenuePerRecipient", value)
        end

        # The period by `interval`, oldest first; absent without `interval`
        def series
          @backing_store.get("series")
        end

        def series=(value)
          @backing_store.set("series", value)
        end

        # Instantiates a new AnalyticsTelegramRow and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a analytics_telegram_row
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AnalyticsTelegramRow.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::AnalyticsTelegramRowChannel)) },
            "current" => ->(n) { @backing_store.set("current", n.get_object_value(->(pn) { Sphericon::Generated::Models::AnalyticsTelegramFigures.create_from_discriminator_value(pn) })) },
            "previous" => ->(n) { @backing_store.set("previous", n.get_object_value(->(pn) { Sphericon::Generated::Models::AnalyticsTelegramFigures.create_from_discriminator_value(pn) })) },
            "previousRevenuePerRecipient" => ->(n) { @backing_store.set("previousRevenuePerRecipient", n.get_object_value(->(pn) { Sphericon::Generated::Models::RevenuePerRecipient.create_from_discriminator_value(pn) })) },
            "reachable" => ->(n) { @backing_store.set("reachable", n.get_number_value) },
            "revenuePerRecipient" => ->(n) { @backing_store.set("revenuePerRecipient", n.get_object_value(->(pn) { Sphericon::Generated::Models::RevenuePerRecipient.create_from_discriminator_value(pn) })) },
            "series" => ->(n) { @backing_store.set("series", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::AnalyticsTelegramFigures.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_object_value("current", @backing_store.get("current"))
          writer.write_object_value("previous", @backing_store.get("previous"))
          writer.write_object_value("previousRevenuePerRecipient", @backing_store.get("previousRevenuePerRecipient"))
          writer.write_number_value("reachable", @backing_store.get("reachable"))
          writer.write_object_value("revenuePerRecipient", @backing_store.get("revenuePerRecipient"))
          writer.write_collection_of_object_values("series", @backing_store.get("series"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
