# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A test of the net revenue of a Contact's Orders in one currency: at least or at most `amount`,over all time or within the last `withinDays` days of their placement. It sums the net revenue ofthe Orders in `currency` only, which an Order's refunds and cancellation already lower, a refundmade after the window included; nothing is converted, and the Workspace's reporting currency isnot read (ADR 0162).
      class OrderRevenueTest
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

        # The bound in the minor unit of `currency` (cents for USD, whole yen for JPY): zero or more
        def amount
          @backing_store.get("amount")
        end

        def amount=(value)
          @backing_store.set("amount", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The currency of the Orders summed and of the bound
        def currency
          @backing_store.get("currency")
        end

        def currency=(value)
          @backing_store.set("currency", value)
        end

        # Narrow the Orders to those with a line matching this filter on the line's keys: `product_id`,`sku`, `name`, `category`, `brand`, `variant`, `quantity` and `price` (ADR 0162, ADR 0180). AnOrder without lines matches none; the revenue is the whole net revenue of the Orders that pass, never the lines' amounts.
        def line
          @backing_store.get("line")
        end

        def line=(value)
          @backing_store.set("line", value)
        end

        # The measure property
        def measure
          @backing_store.get("measure")
        end

        def measure=(value)
          @backing_store.set("measure", value)
        end

        # How the revenue is bounded
        def operator
          @backing_store.get("operator")
        end

        def operator=(value)
          @backing_store.set("operator", value)
        end

        # Sum only the Orders placed in the last this many days; absent sums all time
        def within_days
          @backing_store.get("withinDays")
        end

        def within_days=(value)
          @backing_store.set("withinDays", value)
        end

        # Instantiates a new OrderRevenueTest and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a order_revenue_test
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          OrderRevenueTest.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "amount" => ->(n) { @backing_store.set("amount", n.get_number_value) },
            "currency" => ->(n) { @backing_store.set("currency", n.get_string_value) },
            "line" => ->(n) { @backing_store.set("line", n.get_object_value(->(pn) { Sphericon::Generated::Models::LineFilter.create_from_discriminator_value(pn) })) },
            "measure" => ->(n) { @backing_store.set("measure", n.get_enum_value(Sphericon::Generated::Models::OrderRevenueTestMeasure)) },
            "operator" => ->(n) { @backing_store.set("operator", n.get_enum_value(Sphericon::Generated::Models::EventCountOperator)) },
            "withinDays" => ->(n) { @backing_store.set("withinDays", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("amount", @backing_store.get("amount"))
          writer.write_string_value("currency", @backing_store.get("currency"))
          writer.write_object_value("line", @backing_store.get("line"))
          writer.write_enum_value("measure", @backing_store.get("measure"))
          writer.write_enum_value("operator", @backing_store.get("operator"))
          writer.write_number_value("withinDays", @backing_store.get("withinDays"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
