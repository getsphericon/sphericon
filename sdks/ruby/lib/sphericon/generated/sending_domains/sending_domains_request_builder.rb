# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../models/models"
require_relative "./item/sending_domains_item_request_builder"
require_relative "./rates/rates_request_builder"
require_relative "./sending_domains"

module Sphericon
  module Generated
    module SendingDomains
      # Builds and executes requests for operations under #sending-domains
      class SendingDomainsRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # The rates property
        def rates
          Sphericon::Generated::SendingDomains::Rates::RatesRequestBuilder.new(@path_parameters, @request_adapter)
        end

        # Gets an item from the Sphericon::Generated.sendingDomains.item collection
        # @param id Unique identifier
        # @return a sending_domains_item_request_builder
        def by_id(id)
          raise StandardError, "id cannot be null" if id.nil?

          url_tpl_params = @path_parameters.clone
          url_tpl_params["id"] = id
          Sphericon::Generated::SendingDomains::Item::SendingDomainsItemRequestBuilder.new(url_tpl_params, @request_adapter)
        end

        # Instantiates a new SendingDomainsRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/sending-domains{?page,pageSize}")
        end

        # List resources with pagination
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of sending_domains_get_response
        def get(request_configuration = nil)
          request_info = to_get_request_information(request_configuration)
          error_mapping = {}
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::SendingDomains::SendingDomainsGetResponse.create_from_discriminator_value(pn) }, error_mapping)
        end

        # Create a resource
        # @param body Add a Sending domain; mints the DKIM keypair and returns the DNS records to publish.
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of sending_domain_resource
        def post(body, request_configuration = nil)
          raise StandardError, "body cannot be null" if body.nil?

          request_info = to_post_request_information(body, request_configuration)
          error_mapping = {}
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::SendingDomainResource.create_from_discriminator_value(pn) }, error_mapping)
        end

        # List resources with pagination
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
        # @param body Add a Sending domain; mints the DKIM keypair and returns the DNS records to publish.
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
        # @return a sending_domains_request_builder
        def with_url(raw_url)
          raise StandardError, "raw_url cannot be null" if raw_url.nil?

          SendingDomainsRequestBuilder.new(raw_url, @request_adapter)
        end

        # List resources with pagination
        class SendingDomainsRequestBuilderGetQueryParameters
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
