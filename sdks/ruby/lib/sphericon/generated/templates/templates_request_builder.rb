# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../models/models"
require_relative "./item/with_template_item_request_builder"

module Sphericon
  module Generated
    module Templates
      # Builds and executes requests for operations under #templates
      class TemplatesRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # Gets an item from the Sphericon::Generated.templates.item collection
        # @param template_id Unique identifier
        # @return a with_template_item_request_builder
        def by_template_id(template_id)
          raise StandardError, "template_id cannot be null" if template_id.nil?

          url_tpl_params = @path_parameters.clone
          url_tpl_params["templateId"] = template_id
          Sphericon::Generated::Templates::Item::WithTemplateItemRequestBuilder.new(url_tpl_params, @request_adapter)
        end

        # Instantiates a new TemplatesRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/templates{?cursor,limit,purpose*}")
        end

        # List resources, newest first, a page at a time (ADR 0222)
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of template_list
        def get(request_configuration = nil)
          request_info = to_get_request_information(request_configuration)
          error_mapping = {}
          error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::TemplateList.create_from_discriminator_value(pn) }, error_mapping)
        end

        # Create a resource
        # @param body Request body for creating a template
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of template_resource
        def post(body, request_configuration = nil)
          raise StandardError, "body cannot be null" if body.nil?

          request_info = to_post_request_information(body, request_configuration)
          error_mapping = {}
          error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::TemplateResource.create_from_discriminator_value(pn) }, error_mapping)
        end

        # List resources, newest first, a page at a time (ADR 0222)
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

        # Create a resource
        # @param body Request body for creating a template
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
        # @return a templates_request_builder
        def with_url(raw_url)
          raise StandardError, "raw_url cannot be null" if raw_url.nil?

          TemplatesRequestBuilder.new(raw_url, @request_adapter)
        end

        # List resources, newest first, a page at a time (ADR 0222)
        class TemplatesRequestBuilderGetQueryParameters
          # The `nextCursor` of the page before, opaque; absent for the first page
          attr_accessor :cursor

          # Most items on the page: 25 when absent, at most 100; a larger limit is refused
          attr_accessor :limit

          # Keeps the templates made for any of these purposes; every purpose when absent
          attr_accessor :purpose
        end
      end
    end
  end
end
