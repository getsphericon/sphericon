# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../models/models"
require_relative "./actions/actions_request_builder"

module Sphericon
  module Generated
    module Events
      # Builds and executes requests for operations under #events
      class EventsRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # The actions property
        def actions
          Sphericon::Generated::Events::Actions::ActionsRequestBuilder.new(@path_parameters, @request_adapter)
        end

        # Instantiates a new EventsRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/events")
        end

        # Record one Event or many, at most 1000. The answer is `200` with a result per Event, inrequest order: a failing Event does not affect the others, and each failed one carries itserror shaped like a problem. A request that is refused as a whole (a body that is not valid,more than 1000 Events) is a `400` problem. With `backfill: true` the Events are history.The Events are written as the HTTP API Data source. A Contact an Event creates is a claimwithout consent: it is not a confirmation of a subscription. The consent a customer collectedis recorded only through `POST /confirmations`.
        # @param body Request body for recording events
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of record_events_result
        def post(body, request_configuration = nil)
          raise StandardError, "body cannot be null" if body.nil?

          request_info = to_post_request_information(body, request_configuration)
          error_mapping = {}
          error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::RecordEventsResult.create_from_discriminator_value(pn) }, error_mapping)
        end

        # Record one Event or many, at most 1000. The answer is `200` with a result per Event, inrequest order: a failing Event does not affect the others, and each failed one carries itserror shaped like a problem. A request that is refused as a whole (a body that is not valid,more than 1000 Events) is a `400` problem. With `backfill: true` the Events are history.The Events are written as the HTTP API Data source. A Contact an Event creates is a claimwithout consent: it is not a confirmation of a subscription. The consent a customer collectedis recorded only through `POST /confirmations`.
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
          request_info.headers.try_add("Accept", "application/json")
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
