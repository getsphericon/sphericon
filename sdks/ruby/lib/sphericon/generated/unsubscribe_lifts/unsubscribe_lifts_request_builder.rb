# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../models/models"

module Sphericon
  module Generated
    module UnsubscribeLifts
      # Builds and executes requests for operations under #unsubscribe-lifts
      class UnsubscribeLiftsRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # Instantiates a new UnsubscribeLiftsRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/unsubscribe-lifts")
        end

        # Lift the email opt-out you recorded (ADR 0270), for the box a person ticks again in your ownaccount page. The body names the Channel (`email` only), the address and the Sending source(`broadcasts` if omitted). The lift only applies to that source. For example, lifting`broadcasts` leaves an `everything` opt-out standing. It lifts an opt-out whose `via` is `api` only: one with another `via` is a 409`unsubscribe_not_liftable` whose `via` says how the person stopped. None standing is a successthat lifted nothing (`lifted` false), so a retry is safe. It lifts no Suppression and records noConfirmation: a Workspace that requires confirmed opt-in still needs one for an address that lefteverything. It publishes `email.resubscribed` with the `via` `api`, enrolls nobody and leaves aBroadcast's unsubscribe count as it was. The lift takes the place of the opt-out in the order ofconsent observations (ADR 0154) at the time of the call. It is not an MCP tool.
        # @param body Request body for recording an unsubscribe
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of lift_unsubscribe_result
        def post(body, request_configuration = nil)
          raise StandardError, "body cannot be null" if body.nil?

          request_info = to_post_request_information(body, request_configuration)
          error_mapping = {}
          error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::LiftUnsubscribeResult.create_from_discriminator_value(pn) }, error_mapping)
        end

        # Lift the email opt-out you recorded (ADR 0270), for the box a person ticks again in your ownaccount page. The body names the Channel (`email` only), the address and the Sending source(`broadcasts` if omitted). The lift only applies to that source. For example, lifting`broadcasts` leaves an `everything` opt-out standing. It lifts an opt-out whose `via` is `api` only: one with another `via` is a 409`unsubscribe_not_liftable` whose `via` says how the person stopped. None standing is a successthat lifted nothing (`lifted` false), so a retry is safe. It lifts no Suppression and records noConfirmation: a Workspace that requires confirmed opt-in still needs one for an address that lefteverything. It publishes `email.resubscribed` with the `via` `api`, enrolls nobody and leaves aBroadcast's unsubscribe count as it was. The lift takes the place of the opt-out in the order ofconsent observations (ADR 0154) at the time of the call. It is not an MCP tool.
        # @param body Request body for recording an unsubscribe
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
        # @return a unsubscribe_lifts_request_builder
        def with_url(raw_url)
          raise StandardError, "raw_url cannot be null" if raw_url.nil?

          UnsubscribeLiftsRequestBuilder.new(raw_url, @request_adapter)
        end
      end
    end
  end
end
