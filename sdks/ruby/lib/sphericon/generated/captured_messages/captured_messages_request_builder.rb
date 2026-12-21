# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../models/models"
require_relative "./item/with_captured_message_item_request_builder"

module Sphericon
  module Generated
    module CapturedMessages
      # Builds and executes requests for operations under #captured-messages
      class CapturedMessagesRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # Gets an item from the Sphericon::Generated.capturedMessages.item collection
        # @param captured_message_id Unique identifier
        # @return a with_captured_message_item_request_builder
        def by_captured_message_id(captured_message_id)
          raise StandardError, "captured_message_id cannot be null" if captured_message_id.nil?

          url_tpl_params = @path_parameters.clone
          url_tpl_params["capturedMessageId"] = captured_message_id
          Sphericon::Generated::CapturedMessages::Item::WithCapturedMessageItemRequestBuilder.new(url_tpl_params, @request_adapter)
        end

        # Instantiates a new CapturedMessagesRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/captured-messages{?page,pageSize}")
        end

        # Delete every Captured message of the Workspace. Needs a person: hidden from MCP.
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of void
        def delete(request_configuration = nil)
          request_info = to_delete_request_information(request_configuration)
          error_mapping = {}
          error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_no_response_content_async(request_info, error_mapping)
        end

        # List the Captured messages, newest first, without their content (read one for it)
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of captured_message_page
        def get(request_configuration = nil)
          request_info = to_get_request_information(request_configuration)
          error_mapping = {}
          error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::CapturedMessagePage.create_from_discriminator_value(pn) }, error_mapping)
        end

        # Delete every Captured message of the Workspace. Needs a person: hidden from MCP.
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

        # List the Captured messages, newest first, without their content (read one for it)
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

        # Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        # @param raw_url The raw URL to use for the request builder.
        # @return a captured_messages_request_builder
        def with_url(raw_url)
          raise StandardError, "raw_url cannot be null" if raw_url.nil?

          CapturedMessagesRequestBuilder.new(raw_url, @request_adapter)
        end

        # List the Captured messages, newest first, without their content (read one for it)
        class CapturedMessagesRequestBuilderGetQueryParameters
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
