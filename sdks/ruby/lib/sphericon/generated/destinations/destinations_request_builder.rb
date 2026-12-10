# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "./lookup/lookup_request_builder"

module Sphericon
  module Generated
    module Destinations
      # Builds and executes requests for operations under #destinations
      class DestinationsRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # The lookup property
        def lookup
          Sphericon::Generated::Destinations::Lookup::LookupRequestBuilder.new(@path_parameters, @request_adapter)
        end

        # Instantiates a new DestinationsRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/destinations")
        end
      end
    end
  end
end
