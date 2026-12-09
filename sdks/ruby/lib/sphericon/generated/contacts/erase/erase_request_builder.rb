# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../models/models"
require_relative "../contacts"

module Sphericon
  module Generated
    module Contacts
      module Erase
        # Builds and executes requests for operations under #contacts#erase
        class EraseRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
          # Instantiates a new EraseRequestBuilder and sets the default values.
          # @param path_parameters Path parameters for the request
          # @param request_adapter The request adapter to use to execute the requests.
          # @return a void
          def initialize(path_parameters, request_adapter)
            super(path_parameters, request_adapter, "{+baseurl}/contacts/erase{?email,visitorId}")
          end

          # Erase by an identifier other than the contact id (GDPR Art. 17): by `email`(also anonymizes delivery records to an address that never had a contact) orby `visitorId` (an anonymous visitor and its events). Exactly one of the two.The same rules as deleting by id apply. Requires the contacts:erase scope.
          # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
          # @return a Fiber of void
          def delete(request_configuration = nil)
            request_info = to_delete_request_information(request_configuration)
            error_mapping = {}
            error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            @request_adapter.send_no_response_content_async(request_info, error_mapping)
          end

          # Erase by an identifier other than the contact id (GDPR Art. 17): by `email`(also anonymizes delivery records to an address that never had a contact) orby `visitorId` (an anonymous visitor and its events). Exactly one of the two.The same rules as deleting by id apply. Requires the contacts:erase scope.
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
          # @return a erase_request_builder
          def with_url(raw_url)
            raise StandardError, "raw_url cannot be null" if raw_url.nil?

            EraseRequestBuilder.new(raw_url, @request_adapter)
          end

          # Erase by an identifier other than the contact id (GDPR Art. 17): by `email`(also anonymizes delivery records to an address that never had a contact) orby `visitorId` (an anonymous visitor and its events). Exactly one of the two.The same rules as deleting by id apply. Requires the contacts:erase scope.
          class EraseRequestBuilderDeleteQueryParameters
            # The email address to erase
            attr_accessor :email

            # The anonymous visitor id to erase
            attr_accessor :visitor_id

            # Maps the query parameters names to their encoded names for the URI template parsing.
            # @param original_name The original query parameter name in the class.
            # @return a string
            def get_query_parameter(original_name)
              raise StandardError, "original_name cannot be null" if original_name.nil?

              case original_name
              when "visitor_id"
                "visitorId"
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
