# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../models/models"

module Sphericon
  module Generated
    module EngagementTrackingConsents
      # Builds and executes requests for operations under #engagement-tracking-consents
      class EngagementTrackingConsentsRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # Instantiates a new EngagementTrackingConsentsRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/engagement-tracking-consents")
        end

        # Record whether a destination agreed to have its opens and clicks tracked, as an `imported`consent collected outside sphericon (a consent banner, an account setting). A `denied` alwaysapplies, and is kept in the immutable `<channel>.engagement_tracking_denied` event; a `granted`is kept in `<channel>.engagement_tracking_granted` and is refused with a conflict over a standing`denied`: only the person can lift a refusal. An observation that occurred before the consentstanding changes nothing and is answered as `superseded`; of two of the same moment therefusal wins.
        # @param body An Engagement tracking consent the customer collected for a Destination (ADR 0120), recorded as `imported`
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of engagement_tracking_observation_result
        def post(body, request_configuration = nil)
          raise StandardError, "body cannot be null" if body.nil?

          request_info = to_post_request_information(body, request_configuration)
          error_mapping = {}
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::EngagementTrackingObservationResult.create_from_discriminator_value(pn) }, error_mapping)
        end

        # Record whether a destination agreed to have its opens and clicks tracked, as an `imported`consent collected outside sphericon (a consent banner, an account setting). A `denied` alwaysapplies, and is kept in the immutable `<channel>.engagement_tracking_denied` event; a `granted`is kept in `<channel>.engagement_tracking_granted` and is refused with a conflict over a standing`denied`: only the person can lift a refusal. An observation that occurred before the consentstanding changes nothing and is answered as `superseded`; of two of the same moment therefusal wins.
        # @param body An Engagement tracking consent the customer collected for a Destination (ADR 0120), recorded as `imported`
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
        # @return a engagement_tracking_consents_request_builder
        def with_url(raw_url)
          raise StandardError, "raw_url cannot be null" if raw_url.nil?

          EngagementTrackingConsentsRequestBuilder.new(raw_url, @request_adapter)
        end
      end
    end
  end
end
