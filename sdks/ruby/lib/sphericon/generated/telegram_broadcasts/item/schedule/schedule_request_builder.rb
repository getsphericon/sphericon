# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../../models/models"

module Sphericon
  module Generated
    module TelegramBroadcasts
      module Item
        module Schedule
          # Builds and executes requests for operations under #telegram-broadcasts#{broadcastId}#schedule
          class ScheduleRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
            # Instantiates a new ScheduleRequestBuilder and sets the default values.
            # @param path_parameters Path parameters for the request
            # @param request_adapter The request adapter to use to execute the requests.
            # @return a void
            def initialize(path_parameters, request_adapter)
              super(path_parameters, request_adapter, "{+baseurl}/telegram-broadcasts/{broadcastId}/schedule")
            end

            # Schedule a draft or scheduled broadcast to send to its audience at a future time, with the checks, the `If-Match` rule and the refusals of `POST /broadcasts/{broadcastId}/schedule`. Requires `If-Match`: a broadcast changed since is a 412 and is not scheduled. Send-class: needs the broadcasts:send scope, and mcp:send over MCP.
            # @param body Request body for scheduling a broadcast. The broadcast's Revision is the request's `If-Match`: the one of what the person scheduling was shown, so a broadcast changed since is refused with 412 and is not scheduled.
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a Fiber of broadcast_summary
            def post(body, request_configuration = nil)
              raise StandardError, "body cannot be null" if body.nil?

              request_info = to_post_request_information(body, request_configuration)
              error_mapping = {}
              error_mapping["412"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              error_mapping["428"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::BroadcastSummary.create_from_discriminator_value(pn) }, error_mapping)
            end

            # Schedule a draft or scheduled broadcast to send to its audience at a future time, with the checks, the `If-Match` rule and the refusals of `POST /broadcasts/{broadcastId}/schedule`. Requires `If-Match`: a broadcast changed since is a 412 and is not scheduled. Send-class: needs the broadcasts:send scope, and mcp:send over MCP.
            # @param body Request body for scheduling a broadcast. The broadcast's Revision is the request's `If-Match`: the one of what the person scheduling was shown, so a broadcast changed since is refused with 412 and is not scheduled.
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
            # @return a schedule_request_builder
            def with_url(raw_url)
              raise StandardError, "raw_url cannot be null" if raw_url.nil?

              ScheduleRequestBuilder.new(raw_url, @request_adapter)
            end
          end
        end
      end
    end
  end
end
