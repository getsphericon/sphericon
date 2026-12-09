# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "./me/me_request_builder"
require_relative "./tokens/tokens_request_builder"

module Sphericon
  module Generated
    module Auth
      # Builds and executes requests for operations under #auth
      class AuthRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # The me property
        def me
          Sphericon::Generated::Auth::Me::MeRequestBuilder.new(@path_parameters, @request_adapter)
        end

        # The tokens property
        def tokens
          Sphericon::Generated::Auth::Tokens::TokensRequestBuilder.new(@path_parameters, @request_adapter)
        end

        # Instantiates a new AuthRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/auth")
        end
      end
    end
  end
end
