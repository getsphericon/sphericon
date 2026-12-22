# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../../models/models"

module Sphericon
  module Generated
    module Webhooks
      module Item
        module Redeliveries
          # Builds and executes requests for operations under #webhooks#{webhookId}#redeliveries
          class RedeliveriesRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
            # Instantiates a new RedeliveriesRequestBuilder and sets the default values.
            # @param path_parameters Path parameters for the request
            # @param request_adapter The request adapter to use to execute the requests.
            # @return a void
            def initialize(path_parameters, request_adapter)
              super(path_parameters, request_adapter, "{+baseurl}/webhooks/{webhookId}/redeliveries")
            end

            # Send a kept delivery again, delivered or given up, with the same body and `webhook-id`, so a receiver that already has it drops it, signed at the time of sending. It is one attempt: no retry schedule, and a failure does not count toward disabling the endpoint. Answers `202`; the attempt appears in the attempt list with origin `redelivery`. A disabled endpoint answers `409` (`webhook_endpoint_disabled`); a delivery no longer kept, aged out after 30 days or erased with its Contact, answers `404`. Needs the webhooks:write scope.
            # @param body Request body for redelivering a kept delivery
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a Fiber of webhook_redelivery
            def post(body, request_configuration = nil)
              raise StandardError, "body cannot be null" if body.nil?

              request_info = to_post_request_information(body, request_configuration)
              error_mapping = {}
              error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::WebhookRedelivery.create_from_discriminator_value(pn) }, error_mapping)
            end

            # Send a kept delivery again, delivered or given up, with the same body and `webhook-id`, so a receiver that already has it drops it, signed at the time of sending. It is one attempt: no retry schedule, and a failure does not count toward disabling the endpoint. Answers `202`; the attempt appears in the attempt list with origin `redelivery`. A disabled endpoint answers `409` (`webhook_endpoint_disabled`); a delivery no longer kept, aged out after 30 days or erased with its Contact, answers `404`. Needs the webhooks:write scope.
            # @param body Request body for redelivering a kept delivery
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a request_information
            def to_post_request_information(body, request_configuration = nil)
              raise StandardError, "body cannot be null" if body.nil?

              request_info = MicrosoftKiotaAbstractions::RequestInformation.new
              unless request_configuration.nil?
                request_info.add_headers_from_raw_object(request_configuration.headers)
                request_info.add_request_options(request_configuration.options)
              end
              request_info.set_content_from_parsable(@request_adapter, "application/json", body)
              request_info.url_template = @url_template
              request_info.path_parameters = @path_parameters
              request_info.http_method = :POST
              request_info.headers.try_add("Accept", "application/json")
              request_info
            end

            # Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
            # @param raw_url The raw URL to use for the request builder.
            # @return a redeliveries_request_builder
            def with_url(raw_url)
              raise StandardError, "raw_url cannot be null" if raw_url.nil?

              RedeliveriesRequestBuilder.new(raw_url, @request_adapter)
            end
          end
        end
      end
    end
  end
end
