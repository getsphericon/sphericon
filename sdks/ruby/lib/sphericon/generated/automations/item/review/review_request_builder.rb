# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../../models/models"

module Sphericon
  module Generated
    module Automations
      module Item
        module Review
          # Builds and executes requests for operations under #automations#{automationId}#review
          class ReviewRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
            # Instantiates a new ReviewRequestBuilder and sets the default values.
            # @param path_parameters Path parameters for the request
            # @param request_adapter The request adapter to use to execute the requests.
            # @return a void
            def initialize(path_parameters, request_adapter)
              super(path_parameters, request_adapter, "{+baseurl}/automations/{automationId}/review")
            end

            # Read what publishing the automation would approve (ADR 0132): every author of a change to its draft since it was last published, every host its messages reach and the host of every HTTP step URL the draft adds, and the revision that was read on. Publish does not need it read, but it is refused as Publish would refuse the draft, with the same problem and field (ADR 0203). Not send-class: over MCP no mcp:send. Needs the automations:read scope.
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a Fiber of automation_draft_review
            def get(request_configuration = nil)
              request_info = to_get_request_information(request_configuration)
              error_mapping = {}
              error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::AutomationDraftReview.create_from_discriminator_value(pn) }, error_mapping)
            end

            # Read what publishing the automation would approve (ADR 0132): every author of a change to its draft since it was last published, every host its messages reach and the host of every HTTP step URL the draft adds, and the revision that was read on. Publish does not need it read, but it is refused as Publish would refuse the draft, with the same problem and field (ADR 0203). Not send-class: over MCP no mcp:send. Needs the automations:read scope.
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a request_information
            def to_get_request_information(request_configuration = nil)
              request_info = MicrosoftKiotaAbstractions::RequestInformation.new
              unless request_configuration.nil?
                request_info.add_headers_from_raw_object(request_configuration.headers)
                request_info.add_request_options(request_configuration.options)
              end
              request_info.url_template = @url_template
              request_info.path_parameters = @path_parameters
              request_info.http_method = :GET
              request_info.headers.try_add("Accept", "application/json")
              request_info
            end

            # Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
            # @param raw_url The raw URL to use for the request builder.
            # @return a review_request_builder
            def with_url(raw_url)
              raise StandardError, "raw_url cannot be null" if raw_url.nil?

              ReviewRequestBuilder.new(raw_url, @request_adapter)
            end
          end
        end
      end
    end
  end
end
