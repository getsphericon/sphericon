# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "./item/with_order_event_item_request_builder"

module Sphericon
  module Generated
    module OrderEvents
      # Builds and executes requests for operations under #order-events
      class OrderEventsRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # Gets an item from the Sphericon::Generated.orderEvents.item collection
        # @param order_event_id The failed order delivery ID.
        # @return a with_order_event_item_request_builder
        def by_order_event_id(order_event_id)
          raise StandardError, "order_event_id cannot be null" if order_event_id.nil?

          url_tpl_params = @path_parameters.clone
          url_tpl_params["orderEventId"] = order_event_id
          Sphericon::Generated::OrderEvents::Item::WithOrderEventItemRequestBuilder.new(url_tpl_params, @request_adapter)
        end

        # Instantiates a new OrderEventsRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/order-events")
        end
      end
    end
  end
end
