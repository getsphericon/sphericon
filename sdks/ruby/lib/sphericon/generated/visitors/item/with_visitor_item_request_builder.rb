# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../models/models"

module Sphericon
  module Generated
    module Visitors
      module Item
        # Builds and executes requests for operations under #visitors#{visitorId}
        class WithVisitorItemRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
          # Instantiates a new WithVisitorItemRequestBuilder and sets the default values.
          # @param path_parameters Path parameters for the request
          # @param request_adapter The request adapter to use to execute the requests.
          # @return a void
          def initialize(path_parameters, request_adapter)
            super(path_parameters, request_adapter, "{+baseurl}/visitors/{visitorId}{?visitorNamespace}")
          end

          # Erase an anonymous visitor and its events (GDPR Art. 17), named by the id the tracker or acustomer data platform gave it. It needs no contact and succeeds also when nothing is found. Requires the contacts:erase scope.
          # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
          # @return a Fiber of void
          def delete(request_configuration = nil)
            request_info = to_delete_request_information(request_configuration)
            error_mapping = {}
            error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            @request_adapter.send_no_response_content_async(request_info, error_mapping)
          end

          # Erase an anonymous visitor and its events (GDPR Art. 17), named by the id the tracker or acustomer data platform gave it. It needs no contact and succeeds also when nothing is found. Requires the contacts:erase scope.
          # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
          # @return a request_information
          def to_delete_request_information(request_configuration = nil)
            request_info = MicrosoftKiotaAbstractions::RequestInformation.new
            unless request_configuration.nil?
              request_info.add_headers_from_raw_object(request_configuration.headers)
              request_info.set_query_string_parameters_from_raw_object(request_configuration.query_parameters)
              request_info.add_request_options(request_configuration.options)
            end
            request_info.url_template = @url_template
            request_info.path_parameters = @path_parameters
            request_info.http_method = :DELETE
            request_info.headers.try_add("Accept", "application/problem+json")
            request_info
          end

          # Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
          # @param raw_url The raw URL to use for the request builder.
          # @return a with_visitor_item_request_builder
          def with_url(raw_url)
            raise StandardError, "raw_url cannot be null" if raw_url.nil?

            WithVisitorItemRequestBuilder.new(raw_url, @request_adapter)
          end

          # Erase an anonymous visitor and its events (GDPR Art. 17), named by the id the tracker or acustomer data platform gave it. It needs no contact and succeeds also when nothing is found. Requires the contacts:erase scope.
          class WithVisitorItemRequestBuilderDeleteQueryParameters
            # Whose id `visitorId` is: the tracker's (the default) or a customer data platform's. The same text in two namespaces is two visitors; a platform with no Event source in the Workspace names nothing
            attr_accessor :visitor_namespace

            # Maps the query parameters names to their encoded names for the URI template parsing.
            # @param original_name The original query parameter name in the class.
            # @return a string
            def get_query_parameter(original_name)
              raise StandardError, "original_name cannot be null" if original_name.nil?

              case original_name
              when "visitor_namespace"
                "visitorNamespace"
              else
                original_name
              end
            end
          end
        end
      end
    end
  end
end
