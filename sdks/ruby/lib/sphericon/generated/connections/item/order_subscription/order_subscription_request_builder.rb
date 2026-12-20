# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../../models/models"

module Sphericon
  module Generated
    module Connections
      module Item
        module OrderSubscription
          # Builds and executes requests for operations under #connections#{connectionId}#order-subscription
          class OrderSubscriptionRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
            # Instantiates a new OrderSubscriptionRequestBuilder and sets the default values.
            # @param path_parameters Path parameters for the request
            # @param request_adapter The request adapter to use to execute the requests.
            # @return a void
            def initialize(path_parameters, request_adapter)
              super(path_parameters, request_adapter, "{+baseurl}/connections/{connectionId}/order-subscription")
            end

            # Release this Connection's live paid order subscription. Releasing an inactive subscription changes nothing.
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a Fiber of void
            def delete(request_configuration = nil)
              request_info = to_delete_request_information(request_configuration)
              error_mapping = {}
              error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              @request_adapter.send_no_response_content_async(request_info, error_mapping)
            end

            # Read where this Connection's paid order subscription stands.
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a Fiber of order_subscription
            def get(request_configuration = nil)
              request_info = to_get_request_information(request_configuration)
              error_mapping = {}
              error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::OrderSubscription.create_from_discriminator_value(pn) }, error_mapping)
            end

            # Register this Connection's live paid order subscription with the Provider. Registering an active subscription changes nothing.
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a Fiber of order_subscription
            def put(request_configuration = nil)
              request_info = to_put_request_information(request_configuration)
              error_mapping = {}
              error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::OrderSubscription.create_from_discriminator_value(pn) }, error_mapping)
            end

            # Release this Connection's live paid order subscription. Releasing an inactive subscription changes nothing.
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a request_information
            def to_delete_request_information(request_configuration = nil)
              request_info = MicrosoftKiotaAbstractions::RequestInformation.new
              unless request_configuration.nil?
                request_info.add_headers_from_raw_object(request_configuration.headers)
                request_info.add_request_options(request_configuration.options)
              end
              request_info.url_template = @url_template
              request_info.path_parameters = @path_parameters
              request_info.http_method = :DELETE
              request_info.headers.try_add("Accept", "application/problem+json")
              request_info
            end

            # Read where this Connection's paid order subscription stands.
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a request_information
            def to_get_request_information(request_configuration = nil)
              request_info = MicrosoftKiotaAbstractions::RequestInformation.new
              unless request_configuration.nil?
                request_info.add_headers_from_raw_object(request_configuration.headers)
                request_info.add_request_options(request_configuration.options)
              end
              request_info.url_template = @url_template
              request_info.path_parameters = @path_parameters
              request_info.http_method = :GET
              request_info.headers.try_add("Accept", "application/json")
              request_info
            end

            # Register this Connection's live paid order subscription with the Provider. Registering an active subscription changes nothing.
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a request_information
            def to_put_request_information(request_configuration = nil)
              request_info = MicrosoftKiotaAbstractions::RequestInformation.new
              unless request_configuration.nil?
                request_info.add_headers_from_raw_object(request_configuration.headers)
                request_info.add_request_options(request_configuration.options)
              end
              request_info.url_template = @url_template
              request_info.path_parameters = @path_parameters
              request_info.http_method = :PUT
              request_info.headers.try_add("Accept", "application/json")
              request_info
            end

            # Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
            # @param raw_url The raw URL to use for the request builder.
            # @return a order_subscription_request_builder
            def with_url(raw_url)
              raise StandardError, "raw_url cannot be null" if raw_url.nil?

              OrderSubscriptionRequestBuilder.new(raw_url, @request_adapter)
            end
          end
        end
      end
    end
  end
end
