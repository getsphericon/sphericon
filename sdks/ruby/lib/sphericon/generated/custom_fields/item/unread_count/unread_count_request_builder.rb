# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../../models/models"

module Sphericon
  module Generated
    module CustomFields
      module Item
        module UnreadCount
          # Builds and executes requests for operations under #custom-fields#{customFieldId}#unread-count
          class UnreadCountRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
            # Instantiates a new UnreadCountRequestBuilder and sets the default values.
            # @param path_parameters Path parameters for the request
            # @param request_adapter The request adapter to use to execute the requests.
            # @return a void
            def initialize(path_parameters, request_adapter)
              super(path_parameters, request_adapter, "{+baseurl}/custom-fields/{customFieldId}/unread-count?type={type}")
            end

            # Count the Contacts whose stored value for the field a candidate type does not read: what a retype to it leaves out of the field's tests. Reads only.
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a Fiber of custom_field_unread_count
            def get(request_configuration = nil)
              request_info = to_get_request_information(request_configuration)
              error_mapping = {}
              error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::CustomFieldUnreadCount.create_from_discriminator_value(pn) }, error_mapping)
            end

            # Count the Contacts whose stored value for the field a candidate type does not read: what a retype to it leaves out of the field's tests. Reads only.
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
            # @return a unread_count_request_builder
            def with_url(raw_url)
              raise StandardError, "raw_url cannot be null" if raw_url.nil?

              UnreadCountRequestBuilder.new(raw_url, @request_adapter)
            end

            # Count the Contacts whose stored value for the field a candidate type does not read: what a retype to it leaves out of the field's tests. Reads only.
            class UnreadCountRequestBuilderGetQueryParameters
              # The candidate type
              attr_accessor :type
            end
          end
        end
      end
    end
  end
end
