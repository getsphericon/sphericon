# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes OrderCountTestInput, OrderLastTestInput, OrderRevenueTestInput
      class OrderTestInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type OrderCountTestInput
        def order_count_test_input
          @backing_store.get("OrderCountTestInput")
        end

        def order_count_test_input=(value)
          @backing_store.set("OrderCountTestInput", value)
        end

        # Composed type representation for type OrderLastTestInput
        def order_last_test_input
          @backing_store.get("OrderLastTestInput")
        end

        def order_last_test_input=(value)
          @backing_store.set("OrderLastTestInput", value)
        end

        # Composed type representation for type OrderRevenueTestInput
        def order_revenue_test_input
          @backing_store.get("OrderRevenueTestInput")
        end

        def order_revenue_test_input=(value)
          @backing_store.set("OrderRevenueTestInput", value)
        end

        # Instantiates a new OrderTestInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a order_test_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = OrderTestInput.new
          mapping_value = parse_node.get_child_node("measure")&.get_string_value
          if mapping_value&.downcase == "count".downcase
            result.order_count_test_input = Sphericon::Generated::Models::OrderCountTestInput.new
          elsif mapping_value&.downcase == "last".downcase
            result.order_last_test_input = Sphericon::Generated::Models::OrderLastTestInput.new
          elsif mapping_value&.downcase == "revenue".downcase
            result.order_revenue_test_input = Sphericon::Generated::Models::OrderRevenueTestInput.new
          else
            result.order_count_test_input = Sphericon::Generated::Models::OrderCountTestInput.new
            result.order_last_test_input = Sphericon::Generated::Models::OrderLastTestInput.new
            result.order_revenue_test_input = Sphericon::Generated::Models::OrderRevenueTestInput.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("OrderCountTestInput"), @backing_store.get("OrderLastTestInput"), @backing_store.get("OrderRevenueTestInput")) if @backing_store.get("OrderCountTestInput") || @backing_store.get("OrderLastTestInput") || @backing_store.get("OrderRevenueTestInput")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("OrderCountTestInput"), @backing_store.get("OrderLastTestInput"), @backing_store.get("OrderRevenueTestInput")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
