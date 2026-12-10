# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Revenue per recipient (ADR 0191): the attributed revenue of a set of messages over its trackedmessages, in the Reporting currency. A message sent untracked, or whose tracking was withdrawnsince, counts on neither side, and an Order in another currency in no sum. A credit of a messagewhose tracking the Workspace's default withdrew stays in the attributed revenue(`MessageRevenue`) but not in `amount`, so `amount` equals the attributed revenue only while nowithdrawn message holds a credit, and is never above it. It is revenue per tracked message, notper Contact: a Contact who received two messages counts twice.
      class RevenuePerRecipient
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

        # Net revenue of the Orders credited to clicks of the tracked messages, refunds included, in the minor unit of the Reporting currency
        def amount
          @backing_store.get("amount")
        end

        def amount=(value)
          @backing_store.set("amount", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # When the Attribution window of the last tracked message closes, with the window in force now: until then an Order can still be credited and the figure still accrues. Null when no message is tracked.
        def credit_closes_at
          @backing_store.get("creditClosesAt")
        end

        def credit_closes_at=(value)
          @backing_store.set("creditClosesAt", value)
        end

        # The Reporting currency, null until the first order or an owner or admin sets it
        def reporting_currency
          @backing_store.get("reportingCurrency")
        end

        def reporting_currency=(value)
          @backing_store.set("reportingCurrency", value)
        end

        # The messages that went out tracked and whose tracking was not withdrawn since, the denominator
        def tracked_messages
          @backing_store.get("trackedMessages")
        end

        def tracked_messages=(value)
          @backing_store.set("trackedMessages", value)
        end

        # `amount` over `trackedMessages`, in the minor unit of the Reporting currency, unrounded; null with no Reporting currency or no tracked message
        def value
          @backing_store.get("value")
        end

        def value=(value)
          @backing_store.set("value", value)
        end

        # Instantiates a new RevenuePerRecipient and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a revenue_per_recipient
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          RevenuePerRecipient.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "amount" => ->(n) { @backing_store.set("amount", n.get_number_value) },
            "creditClosesAt" => ->(n) { @backing_store.set("creditClosesAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "reportingCurrency" => ->(n) { @backing_store.set("reportingCurrency", n.get_object_value(->(pn) { Sphericon::Generated::Models::CurrencyCode.create_from_discriminator_value(pn) })) },
            "trackedMessages" => ->(n) { @backing_store.set("trackedMessages", n.get_number_value) },
            "value" => ->(n) { @backing_store.set("value", n.get_object_value(->(pn) { Sphericon::Generated::Models::RevenuePerRecipientValue.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("amount", @backing_store.get("amount"))
          writer.write_object_value("creditClosesAt", @backing_store.get("creditClosesAt"))
          writer.write_object_value("reportingCurrency", @backing_store.get("reportingCurrency"))
          writer.write_number_value("trackedMessages", @backing_store.get("trackedMessages"))
          writer.write_object_value("value", @backing_store.get("value"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
