# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../models/models"

module Sphericon
  module Generated
    module PrivacyErasures
      # Builds and executes requests for operations under #privacy-erasures
      class PrivacyErasuresRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # Instantiates a new PrivacyErasuresRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/privacy-erasures")
        end

        # Erase by email address or phone number (GDPR Art. 17, a Privacy request): the same Erasure as deleting thecontact that holds it. It needs no contact: what else carries the address or number is removed oranonymized, and it succeeds also when nothing holds it. The address travels in the body (ADR 0222). Requires the contacts:erase scope.
        # @param body The person a Privacy request erases. The address travels in the body: no address is ever put in a URL (ADR 0222, ADR 0330).
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of void
        def post(body, request_configuration = nil)
          raise StandardError, "body cannot be null" if body.nil?

          request_info = to_post_request_information(body, request_configuration)
          error_mapping = {}
          error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_no_response_content_async(request_info, error_mapping)
        end

        # Erase by email address or phone number (GDPR Art. 17, a Privacy request): the same Erasure as deleting thecontact that holds it. It needs no contact: what else carries the address or number is removed oranonymized, and it succeeds also when nothing holds it. The address travels in the body (ADR 0222). Requires the contacts:erase scope.
        # @param body The person a Privacy request erases. The address travels in the body: no address is ever put in a URL (ADR 0222, ADR 0330).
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
        # @return a privacy_erasures_request_builder
        def with_url(raw_url)
          raise StandardError, "raw_url cannot be null" if raw_url.nil?

          PrivacyErasuresRequestBuilder.new(raw_url, @request_adapter)
        end
      end
    end
  end
end
