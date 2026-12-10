# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../models/models"

module Sphericon
  module Generated
    module Contacts
      module Erasures
        # Builds and executes requests for operations under #contacts#erasures
        class ErasuresRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
          # Instantiates a new ErasuresRequestBuilder and sets the default values.
          # @param path_parameters Path parameters for the request
          # @param request_adapter The request adapter to use to execute the requests.
          # @return a void
          def initialize(path_parameters, request_adapter)
            super(path_parameters, request_adapter, "{+baseurl}/contacts/erasures")
          end

          # Erase a contact by `id`, by `email` (also anonymizes delivery records to an address thatnever had a contact) or by `visitorId` (an anonymous visitor and its events), exactly one ofthe three, named in the body (GDPR Art. 17; ADR 0222). The same rules as deleting by idapply. Requires the contacts:erase scope.
          # @param body The Contact an Erasure names: exactly one of `id`, `email` or `visitorId`.
          # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
          # @return a Fiber of void
          def post(body, request_configuration = nil)
            raise StandardError, "body cannot be null" if body.nil?

            request_info = to_post_request_information(body, request_configuration)
            error_mapping = {}
            error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            @request_adapter.send_no_response_content_async(request_info, error_mapping)
          end

          # Erase a contact by `id`, by `email` (also anonymizes delivery records to an address thatnever had a contact) or by `visitorId` (an anonymous visitor and its events), exactly one ofthe three, named in the body (GDPR Art. 17; ADR 0222). The same rules as deleting by idapply. Requires the contacts:erase scope.
          # @param body The Contact an Erasure names: exactly one of `id`, `email` or `visitorId`.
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
          # @return a erasures_request_builder
          def with_url(raw_url)
            raise StandardError, "raw_url cannot be null" if raw_url.nil?

            ErasuresRequestBuilder.new(raw_url, @request_adapter)
          end
        end
      end
    end
  end
end
