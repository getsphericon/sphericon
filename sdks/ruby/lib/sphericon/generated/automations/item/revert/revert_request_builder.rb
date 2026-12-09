# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../../models/models"
require_relative "../../automations"

module Sphericon
  module Generated
    module Automations
      module Item
        module Revert
          # Builds and executes requests for operations under #automations#{automation-id}#revert
          class RevertRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
            # Instantiates a new RevertRequestBuilder and sets the default values.
            # @param path_parameters Path parameters for the request
            # @param request_adapter The request adapter to use to execute the requests.
            # @return a void
            def initialize(path_parameters, request_adapter)
              super(path_parameters, request_adapter, "{+baseurl}/automations/{automation%2Did}/revert")
            end

            # Drop the draft: the live version is again the latest. 409 when there is no draft or nothing is live, or when the automation is archived. Needs the automations:write scope.
            # @param body The body of an editor's operation on stored content (Publish, Revert): the revision of what theeditor shows (ADR 0119)
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a Fiber of automation_resource
            def post(body, request_configuration = nil)
              raise StandardError, "body cannot be null" if body.nil?

              request_info = to_post_request_information(body, request_configuration)
              error_mapping = {}
              error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::AutomationResource.create_from_discriminator_value(pn) }, error_mapping)
            end

            # Drop the draft: the live version is again the latest. 409 when there is no draft or nothing is live, or when the automation is archived. Needs the automations:write scope.
            # @param body The body of an editor's operation on stored content (Publish, Revert): the revision of what theeditor shows (ADR 0119)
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
            # @return a revert_request_builder
            def with_url(raw_url)
              raise StandardError, "raw_url cannot be null" if raw_url.nil?

              RevertRequestBuilder.new(raw_url, @request_adapter)
            end
          end
        end
      end
    end
  end
end
