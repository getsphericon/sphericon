# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "./retry_escaped/retry_request_builder"

module Sphericon
  module Generated
    module Connections
      module Item
        module OrderEvents
          module Item
            # Builds and executes requests for operations under #connections#{connectionId}#order-events#{orderEventId}
            class WithOrderEventItemRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
              # The retry property
              def retry_escaped
                Sphericon::Generated::Connections::Item::OrderEvents::Item::Retry_escaped::RetryRequestBuilder.new(@path_parameters, @request_adapter)
              end

              # Instantiates a new WithOrderEventItemRequestBuilder and sets the default values.
              # @param path_parameters Path parameters for the request
              # @param request_adapter The request adapter to use to execute the requests.
              # @return a void
              def initialize(path_parameters, request_adapter)
                super(path_parameters, request_adapter, "{+baseurl}/connections/{connectionId}/order-events/{orderEventId}")
              end
            end
          end
        end
      end
    end
  end
end
