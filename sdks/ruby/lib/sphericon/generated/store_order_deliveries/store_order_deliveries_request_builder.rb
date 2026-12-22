# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "./item/with_store_order_delivery_item_request_builder"

module Sphericon
  module Generated
    module StoreOrderDeliveries
      # Builds and executes requests for operations under #store-order-deliveries
      class StoreOrderDeliveriesRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # Gets an item from the Sphericon::Generated.storeOrderDeliveries.item collection
        # @param store_order_delivery_id Unique identifier
        # @return a with_store_order_delivery_item_request_builder
        def by_store_order_delivery_id(store_order_delivery_id)
          raise StandardError, "store_order_delivery_id cannot be null" if store_order_delivery_id.nil?

          url_tpl_params = @path_parameters.clone
          url_tpl_params["storeOrderDeliveryId"] = store_order_delivery_id
          Sphericon::Generated::StoreOrderDeliveries::Item::WithStoreOrderDeliveryItemRequestBuilder.new(url_tpl_params, @request_adapter)
        end

        # Instantiates a new StoreOrderDeliveriesRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/store-order-deliveries")
        end
      end
    end
  end
end
