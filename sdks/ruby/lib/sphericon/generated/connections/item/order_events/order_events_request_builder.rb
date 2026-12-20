# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../../models/models"
require_relative "./item/with_order_event_item_request_builder"

module Sphericon
  module Generated
    module Connections
      module Item
        module OrderEvents
          # Builds and executes requests for operations under #connections#{connectionId}#order-events
          class OrderEventsRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
            # Gets an item from the Sphericon::Generated.connections.item.orderEvents.item collection
            # @param order_event_id The failed order delivery ID.
            # @return a with_order_event_item_request_builder
            def by_order_event_id(order_event_id)
              raise StandardError, "order_event_id cannot be null" if order_event_id.nil?

              url_tpl_params = @path_parameters.clone
              url_tpl_params["orderEventId"] = order_event_id
              Sphericon::Generated::Connections::Item::OrderEvents::Item::WithOrderEventItemRequestBuilder.new(url_tpl_params, @request_adapter)
            end

            # Instantiates a new OrderEventsRequestBuilder and sets the default values.
            # @param path_parameters Path parameters for the request
            # @param request_adapter The request adapter to use to execute the requests.
            # @return a void
            def initialize(path_parameters, request_adapter)
              super(path_parameters, request_adapter, "{+baseurl}/connections/{connectionId}/order-events{?before}")
            end

            # Read a page of verified order deliveries for this Connection, newest first.
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a Fiber of store_order_event_history
            def get(request_configuration = nil)
              request_info = to_get_request_information(request_configuration)
              error_mapping = {}
              error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::StoreOrderEventHistory.create_from_discriminator_value(pn) }, error_mapping)
            end

            # Read a page of verified order deliveries for this Connection, newest first.
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a request_information
            def to_get_request_information(request_configuration = nil)
              request_info = MicrosoftKiotaAbstractions::RequestInformation.new
              unless request_configuration.nil?
                request_info.add_headers_from_raw_object(request_configuration.headers)
                request_info.set_query_string_parameters_from_raw_object(request_configuration.query_parameters)
                request_info.add_request_options(request_configuration.options)
              end
              request_info.url_template = @url_template
              request_info.path_parameters = @path_parameters
              request_info.http_method = :GET
              request_info.headers.try_add("Accept", "application/json")
              request_info
            end

            # Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
            # @param raw_url The raw URL to use for the request builder.
            # @return a order_events_request_builder
            def with_url(raw_url)
              raise StandardError, "raw_url cannot be null" if raw_url.nil?

              OrderEventsRequestBuilder.new(raw_url, @request_adapter)
            end

            # Read a page of verified order deliveries for this Connection, newest first.
            class OrderEventsRequestBuilderGetQueryParameters
              # The cursor from the previous page, omitted for the first page.
              attr_accessor :before
            end
          end
        end
      end
    end
  end
end
