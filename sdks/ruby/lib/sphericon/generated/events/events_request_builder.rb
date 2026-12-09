# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../models/models"
require_relative "./actions/actions_request_builder"
require_relative "./batch/batch_request_builder"

module Sphericon
  module Generated
    module Events
      # Builds and executes requests for operations under #events
      class EventsRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # The actions property
        def actions
          Sphericon::Generated::Events::Actions::ActionsRequestBuilder.new(@path_parameters, @request_adapter)
        end

        # The batch property
        def batch
          Sphericon::Generated::Events::Batch::BatchRequestBuilder.new(@path_parameters, @request_adapter)
        end

        # Instantiates a new EventsRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/events")
        end

        # Record events in batch
        # @param body Request body for recording events
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of void
        def post(body, request_configuration = nil)
          raise StandardError, "body cannot be null" if body.nil?

          request_info = to_post_request_information(body, request_configuration)
          error_mapping = {}
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_no_response_content_async(request_info, error_mapping)
        end

        # Record events in batch
        # @param body Request body for recording events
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
          request_info.headers.try_add("Accept", "application/problem+json")
          request_info
        end

        # Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        # @param raw_url The raw URL to use for the request builder.
        # @return a events_request_builder
        def with_url(raw_url)
          raise StandardError, "raw_url cannot be null" if raw_url.nil?

          EventsRequestBuilder.new(raw_url, @request_adapter)
        end
      end
    end
  end
end
