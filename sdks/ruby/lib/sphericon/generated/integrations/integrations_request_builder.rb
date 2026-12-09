# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../models/models"
require_relative "./integrations"
require_relative "./item/integrations_item_request_builder"

module Sphericon
  module Generated
    module Integrations
      # Builds and executes requests for operations under #integrations
      class IntegrationsRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # Gets an item from the Sphericon::Generated.integrations.item collection
        # @param id Unique identifier
        # @return a integrations_item_request_builder
        def by_id(id)
          raise StandardError, "id cannot be null" if id.nil?

          url_tpl_params = @path_parameters.clone
          url_tpl_params["id"] = id
          Sphericon::Generated::Integrations::Item::IntegrationsItemRequestBuilder.new(url_tpl_params, @request_adapter)
        end

        # Instantiates a new IntegrationsRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/integrations{?page,pageSize}")
        end

        # List integrations with pagination
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of integrations_get_response
        def get(request_configuration = nil)
          request_info = to_get_request_information(request_configuration)
          error_mapping = {}
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Integrations::IntegrationsGetResponse.create_from_discriminator_value(pn) }, error_mapping)
        end

        # Create an integration
        # @param body Create an Integration. The provider and channel are derived from `config.kind`. A Test inbox (`inbox`) takes no credentials, never becomes the default by itself, and a second one is refused with 409. A Telegram bot (`telegram`) is checked with Telegram and its webhook set before the save; a refusal is a 422. A Twilio account (`twilio`) is checked with Twilio and its sender's callbacks set before the save; a refusal is a 422
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of integration_resource
        def post(body, request_configuration = nil)
          raise StandardError, "body cannot be null" if body.nil?

          request_info = to_post_request_information(body, request_configuration)
          error_mapping = {}
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::IntegrationResource.create_from_discriminator_value(pn) }, error_mapping)
        end

        # List integrations with pagination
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

        # Create an integration
        # @param body Create an Integration. The provider and channel are derived from `config.kind`. A Test inbox (`inbox`) takes no credentials, never becomes the default by itself, and a second one is refused with 409. A Telegram bot (`telegram`) is checked with Telegram and its webhook set before the save; a refusal is a 422. A Twilio account (`twilio`) is checked with Twilio and its sender's callbacks set before the save; a refusal is a 422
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
        # @return a integrations_request_builder
        def with_url(raw_url)
          raise StandardError, "raw_url cannot be null" if raw_url.nil?

          IntegrationsRequestBuilder.new(raw_url, @request_adapter)
        end

        # List integrations with pagination
        class IntegrationsRequestBuilderGetQueryParameters
          # Page number (1-based)
          attr_accessor :page

          # Page size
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
