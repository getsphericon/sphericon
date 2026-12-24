# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../models/models"

module Sphericon
  module Generated
    module InitialTokens
      # Builds and executes requests for operations under #initial-tokens
      class InitialTokensRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # Instantiates a new InitialTokensRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/initial-tokens")
        end

        # Create the first API token of a Workspace from the Instance's bootstrap token, without any other credential. The bootstrap token works once: after the call that mints, every call that presents it is refused with 409 `bootstrap_token_spent`, also once the minted token is revoked, and further tokens are created by an Owner or Admin in the console. A refused input does not spend it. It takes no `Idempotency-Key`: keys are kept per API token, and this call is made with none
        # @param body The request body
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of create_api_token_response
        def post(body, request_configuration = nil)
          raise StandardError, "body cannot be null" if body.nil?

          request_info = to_post_request_information(body, request_configuration)
          error_mapping = {}
          error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::CreateApiTokenResponse.create_from_discriminator_value(pn) }, error_mapping)
        end

        # Create the first API token of a Workspace from the Instance's bootstrap token, without any other credential. The bootstrap token works once: after the call that mints, every call that presents it is refused with 409 `bootstrap_token_spent`, also once the minted token is revoked, and further tokens are created by an Owner or Admin in the console. A refused input does not spend it. It takes no `Idempotency-Key`: keys are kept per API token, and this call is made with none
        # @param body The request body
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
        # @return a initial_tokens_request_builder
        def with_url(raw_url)
          raise StandardError, "raw_url cannot be null" if raw_url.nil?

          InitialTokensRequestBuilder.new(raw_url, @request_adapter)
        end
      end
    end
  end
end
