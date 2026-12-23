# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../models/models"
require_relative "./item/with_segment_item_request_builder"
require_relative "./preview/preview_request_builder"

module Sphericon
  module Generated
    module Segments
      # Builds and executes requests for operations under #segments
      class SegmentsRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # The preview property
        def preview
          Sphericon::Generated::Segments::Preview::PreviewRequestBuilder.new(@path_parameters, @request_adapter)
        end

        # Gets an item from the Sphericon::Generated.segments.item collection
        # @param segment_id Unique identifier
        # @return a with_segment_item_request_builder
        def by_segment_id(segment_id)
          raise StandardError, "segment_id cannot be null" if segment_id.nil?

          url_tpl_params = @path_parameters.clone
          url_tpl_params["segmentId"] = segment_id
          Sphericon::Generated::Segments::Item::WithSegmentItemRequestBuilder.new(url_tpl_params, @request_adapter)
        end

        # Instantiates a new SegmentsRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/segments{?archived,page,pageSize}")
        end

        # List Segments, a page at a time, each without its condition, which the get answers
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of segment_page
        def get(request_configuration = nil)
          request_info = to_get_request_information(request_configuration)
          error_mapping = {}
          error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::SegmentPage.create_from_discriminator_value(pn) }, error_mapping)
        end

        # Create a Segment
        # @param body Request body for creating a segment
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of segment_resource
        def post(body, request_configuration = nil)
          raise StandardError, "body cannot be null" if body.nil?

          request_info = to_post_request_information(body, request_configuration)
          error_mapping = {}
          error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::SegmentResource.create_from_discriminator_value(pn) }, error_mapping)
        end

        # List Segments, a page at a time, each without its condition, which the get answers
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a request_information
        def to_get_request_information(request_configuration = nil)
          request_info = MicrosoftKiotaAbstractions::RequestInformation.new
          unless request_configuration.nil?
            request_info.add_headers_from_raw_object(request_configuration.headers)
            request_info.set_query_string_parameters_from_raw_object(request_configuration.query_parameters)
            request_info.add_request_options(request_configuration.options)
          end
          request_info.url_template = @url_template
          request_info.path_parameters = @path_parameters
          request_info.http_method = :GET
          request_info.headers.try_add("Accept", "application/json")
          request_info
        end

        # Create a Segment
        # @param body Request body for creating a segment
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
        # @return a segments_request_builder
        def with_url(raw_url)
          raise StandardError, "raw_url cannot be null" if raw_url.nil?

          SegmentsRequestBuilder.new(raw_url, @request_adapter)
        end

        # List Segments, a page at a time, each without its condition, which the get answers
        class SegmentsRequestBuilderGetQueryParameters
          # true lists the archived resources instead of the kept ones; the default hides them
          attr_accessor :archived

          # The number of the page, from 1: 1 when absent. A page past the last one is empty
          attr_accessor :page

          # Most items on the page: 25 when absent, at most 100; a larger size is refused
          attr_accessor :page_size

          # Maps the query parameters names to their encoded names for the URI template parsing.
          # @param original_name The original query parameter name in the class.
          # @return a string
          def get_query_parameter(original_name)
            raise StandardError, "original_name cannot be null" if original_name.nil?

            case original_name
            when "page_size"
              "pageSize"
            else
              original_name
            end
          end
        end
      end
    end
  end
end
