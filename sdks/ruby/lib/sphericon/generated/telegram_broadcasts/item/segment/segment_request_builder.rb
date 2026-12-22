# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../../models/models"

module Sphericon
  module Generated
    module TelegramBroadcasts
      module Item
        module Segment
          # Builds and executes requests for operations under #telegram-broadcasts#{broadcastId}#segment
          class SegmentRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
            # Instantiates a new SegmentRequestBuilder and sets the default values.
            # @param path_parameters Path parameters for the request
            # @param request_adapter The request adapter to use to execute the requests.
            # @return a void
            def initialize(path_parameters, request_adapter)
              super(path_parameters, request_adapter, "{+baseurl}/telegram-broadcasts/{broadcastId}/segment")
            end

            # Clear the Segment of a draft broadcast, which leaves its audience to be chosen again: Send and Schedule refuse it with 400 until a Segment is set. Requires `If-Match`. Clearing a cleared Segment changes nothing. An archived broadcast is a 409.
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a Fiber of void
            def delete(request_configuration = nil)
              request_info = to_delete_request_information(request_configuration)
              error_mapping = {}
              error_mapping["412"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              error_mapping["428"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              @request_adapter.send_no_response_content_async(request_info, error_mapping)
            end

            # Read the Segment the broadcast goes to: the broadcast's summary, whose `segment` is null while its audience is not chosen. The answer's `ETag` is its Revision
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a Fiber of broadcast_summary
            def get(request_configuration = nil)
              request_info = to_get_request_information(request_configuration)
              error_mapping = {}
              error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::BroadcastSummary.create_from_discriminator_value(pn) }, error_mapping)
            end

            # Set the Segment of a draft broadcast, which chooses its audience. Does not send. Requires `If-Match`. An archived broadcast is a 409.
            # @param body Request body for setting a broadcast's Segment. The broadcast's Revision is the request's `If-Match`.
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a Fiber of broadcast_summary
            def put(body, request_configuration = nil)
              raise StandardError, "body cannot be null" if body.nil?

              request_info = to_put_request_information(body, request_configuration)
              error_mapping = {}
              error_mapping["412"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              error_mapping["428"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::BroadcastSummary.create_from_discriminator_value(pn) }, error_mapping)
            end

            # Clear the Segment of a draft broadcast, which leaves its audience to be chosen again: Send and Schedule refuse it with 400 until a Segment is set. Requires `If-Match`. Clearing a cleared Segment changes nothing. An archived broadcast is a 409.
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a request_information
            def to_delete_request_information(request_configuration = nil)
              request_info = MicrosoftKiotaAbstractions::RequestInformation.new
              unless request_configuration.nil?
                request_info.add_headers_from_raw_object(request_configuration.headers)
                request_info.add_request_options(request_configuration.options)
              end
              request_info.url_template = @url_template
              request_info.path_parameters = @path_parameters
              request_info.http_method = :DELETE
              request_info.headers.try_add("Accept", "application/problem+json")
              request_info
            end

            # Read the Segment the broadcast goes to: the broadcast's summary, whose `segment` is null while its audience is not chosen. The answer's `ETag` is its Revision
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

            # Set the Segment of a draft broadcast, which chooses its audience. Does not send. Requires `If-Match`. An archived broadcast is a 409.
            # @param body Request body for setting a broadcast's Segment. The broadcast's Revision is the request's `If-Match`.
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a request_information
            def to_put_request_information(body, request_configuration = nil)
              raise StandardError, "body cannot be null" if body.nil?

              request_info = MicrosoftKiotaAbstractions::RequestInformation.new
              unless request_configuration.nil?
                request_info.add_headers_from_raw_object(request_configuration.headers)
                request_info.add_request_options(request_configuration.options)
              end
              request_info.set_content_from_parsable(@request_adapter, "application/json", body)
              request_info.url_template = @url_template
              request_info.path_parameters = @path_parameters
              request_info.http_method = :PUT
              request_info.headers.try_add("Accept", "application/json")
              request_info
            end

            # Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
            # @param raw_url The raw URL to use for the request builder.
            # @return a segment_request_builder
            def with_url(raw_url)
              raise StandardError, "raw_url cannot be null" if raw_url.nil?

              SegmentRequestBuilder.new(raw_url, @request_adapter)
            end
          end
        end
      end
    end
  end
end
