# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The revenue of the Orders the Workspace sent, over some Report days, in the minor unit of theReporting currency (cents for USD). Each sale, refund and cancellation counts on the day ithappened. Orders in another currency are in no figure.
      class AnalyticsRevenueFigures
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

        # The part of `orders` credited to a Broadcast or an Automation
        def attributed_orders
          @backing_store.get("attributedOrders")
        end

        def attributed_orders=(value)
          @backing_store.set("attributedOrders", value)
        end

        # The part of `revenue` from Orders credited to a click of a Broadcast's or an Automation's message
        def attributed_revenue
          @backing_store.get("attributedRevenue")
        end

        def attributed_revenue=(value)
          @backing_store.set("attributedRevenue", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The first Report day, `YYYY-MM-DD`
        def from
          @backing_store.get("from")
        end

        def from=(value)
          @backing_store.set("from", value)
        end

        # Orders completed
        def orders
          @backing_store.get("orders")
        end

        def orders=(value)
          @backing_store.set("orders", value)
        end

        # Net revenue of every Order, whether or not a message led to it
        def revenue
          @backing_store.get("revenue")
        end

        def revenue=(value)
          @backing_store.set("revenue", value)
        end

        # The last Report day, included
        def to
          @backing_store.get("to")
        end

        def to=(value)
          @backing_store.set("to", value)
        end

        # Instantiates a new AnalyticsRevenueFigures and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a analytics_revenue_figures
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AnalyticsRevenueFigures.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "attributedOrders" => ->(n) { @backing_store.set("attributedOrders", n.get_number_value) },
            "attributedRevenue" => ->(n) { @backing_store.set("attributedRevenue", n.get_number_value) },
            "from" => ->(n) { @backing_store.set("from", n.get_string_value) },
            "orders" => ->(n) { @backing_store.set("orders", n.get_number_value) },
            "revenue" => ->(n) { @backing_store.set("revenue", n.get_number_value) },
            "to" => ->(n) { @backing_store.set("to", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("attributedOrders", @backing_store.get("attributedOrders"))
          writer.write_number_value("attributedRevenue", @backing_store.get("attributedRevenue"))
          writer.write_string_value("from", @backing_store.get("from"))
          writer.write_number_value("orders", @backing_store.get("orders"))
          writer.write_number_value("revenue", @backing_store.get("revenue"))
          writer.write_string_value("to", @backing_store.get("to"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
