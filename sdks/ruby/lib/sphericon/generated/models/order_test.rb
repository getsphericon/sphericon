# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes OrderCountTest, OrderLastTest, OrderRevenueTest
      class OrderTest
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type OrderCountTest
        def order_count_test
          @backing_store.get("OrderCountTest")
        end

        def order_count_test=(value)
          @backing_store.set("OrderCountTest", value)
        end

        # Composed type representation for type OrderLastTest
        def order_last_test
          @backing_store.get("OrderLastTest")
        end

        def order_last_test=(value)
          @backing_store.set("OrderLastTest", value)
        end

        # Composed type representation for type OrderRevenueTest
        def order_revenue_test
          @backing_store.get("OrderRevenueTest")
        end

        def order_revenue_test=(value)
          @backing_store.set("OrderRevenueTest", value)
        end

        # Instantiates a new OrderTest and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a order_test
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = OrderTest.new
          mapping_value = parse_node.get_child_node("measure")&.get_string_value
          if mapping_value&.downcase == "count".downcase
            result.order_count_test = Sphericon::Generated::Models::OrderCountTest.new
          elsif mapping_value&.downcase == "last".downcase
            result.order_last_test = Sphericon::Generated::Models::OrderLastTest.new
          elsif mapping_value&.downcase == "revenue".downcase
            result.order_revenue_test = Sphericon::Generated::Models::OrderRevenueTest.new
          else
            result.order_count_test = Sphericon::Generated::Models::OrderCountTest.new
            result.order_last_test = Sphericon::Generated::Models::OrderLastTest.new
            result.order_revenue_test = Sphericon::Generated::Models::OrderRevenueTest.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("OrderCountTest"), @backing_store.get("OrderLastTest"), @backing_store.get("OrderRevenueTest")) if @backing_store.get("OrderCountTest") || @backing_store.get("OrderLastTest") || @backing_store.get("OrderRevenueTest")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("OrderCountTest"), @backing_store.get("OrderLastTest"), @backing_store.get("OrderRevenueTest")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
