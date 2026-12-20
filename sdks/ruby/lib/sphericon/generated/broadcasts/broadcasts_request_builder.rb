# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../models/models"
require_relative "./broadcasts"
require_relative "./item/with_broadcast_item_request_builder"

module Sphericon
  module Generated
    module Broadcasts
      # Builds and executes requests for operations under #broadcasts
      class BroadcastsRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # Gets an item from the Sphericon::Generated.broadcasts.item collection
        # @param broadcast_id Unique identifier
        # @return a with_broadcast_item_request_builder
        def by_broadcast_id(broadcast_id)
          raise StandardError, "broadcast_id cannot be null" if broadcast_id.nil?

          url_tpl_params = @path_parameters.clone
          url_tpl_params["broadcastId"] = broadcast_id
          Sphericon::Generated::Broadcasts::Item::WithBroadcastItemRequestBuilder.new(url_tpl_params, @request_adapter)
        end

        # Instantiates a new BroadcastsRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/broadcasts{?archived,channel,cursor,limit}")
        end

        # List the broadcasts of every Channel, each as its summary
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of broadcast_list
        def get(request_configuration = nil)
          request_info = to_get_request_information(request_configuration)
          error_mapping = {}
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::BroadcastList.create_from_discriminator_value(pn) }, error_mapping)
        end

        # Create a draft broadcast. Its `channel` chooses what the body and the answer look like, and what it sends on from then on.
        # @param body Request body for creating a broadcast, by its `channel` (ADR 0222). A field that is not its Channel's is refused with 400 and a pointer to it.
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of broadcast_resource
        def post(body, request_configuration = nil)
          raise StandardError, "body cannot be null" if body.nil?

          request_info = to_post_request_information(body, request_configuration)
          error_mapping = {}
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Broadcasts::BroadcastResource.create_from_discriminator_value(pn) }, error_mapping)
        end

        # List the broadcasts of every Channel, each as its summary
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

        # Create a draft broadcast. Its `channel` chooses what the body and the answer look like, and what it sends on from then on.
        # @param body Request body for creating a broadcast, by its `channel` (ADR 0222). A field that is not its Channel's is refused with 400 and a pointer to it.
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
        # @return a broadcasts_request_builder
        def with_url(raw_url)
          raise StandardError, "raw_url cannot be null" if raw_url.nil?

          BroadcastsRequestBuilder.new(raw_url, @request_adapter)
        end

        # List the broadcasts of every Channel, each as its summary
        class BroadcastsRequestBuilderGetQueryParameters
          # true lists the archived broadcasts instead of the kept ones; the default hides them
          attr_accessor :archived

          # Only the broadcasts on this Channel; every Channel when absent
          attr_accessor :channel

          # The `nextCursor` of the page before, opaque; absent for the first page
          attr_accessor :cursor

          # Most items on the page: 25 when absent, at most 100; a larger limit is refused
          attr_accessor :limit
        end
      end
    end
  end
end
