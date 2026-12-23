# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "./item/with_business_event_delivery_item_request_builder"

module Sphericon
  module Generated
    module BusinessEventDeliveries
      # Builds and executes requests for operations under #business-event-deliveries
      class BusinessEventDeliveriesRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # Gets an item from the Sphericon::Generated.businessEventDeliveries.item collection
        # @param business_event_delivery_id Unique identifier
        # @return a with_business_event_delivery_item_request_builder
        def by_business_event_delivery_id(business_event_delivery_id)
          raise StandardError, "business_event_delivery_id cannot be null" if business_event_delivery_id.nil?

          url_tpl_params = @path_parameters.clone
          url_tpl_params["businessEventDeliveryId"] = business_event_delivery_id
          Sphericon::Generated::BusinessEventDeliveries::Item::WithBusinessEventDeliveryItemRequestBuilder.new(url_tpl_params, @request_adapter)
        end

        # Instantiates a new BusinessEventDeliveriesRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/business-event-deliveries")
        end
      end
    end
  end
end
