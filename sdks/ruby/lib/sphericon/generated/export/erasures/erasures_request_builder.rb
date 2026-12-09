# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require "stringio"
require_relative "../../models/models"

module Sphericon
  module Generated
    module Export
      module Erasures
        # Builds and executes requests for operations under #export#erasures
        class ErasuresRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
          # Instantiates a new ErasuresRequestBuilder and sets the default values.
          # @param path_parameters Path parameters for the request
          # @param request_adapter The request adapter to use to execute the requests.
          # @return a void
          def initialize(path_parameters, request_adapter)
            super(path_parameters, request_adapter, "{+baseurl}/export/erasures{?cursor,limit}")
          end

          # Read the Workspace's Erasures, oldest first (Enterprise; needs the `export:read` scope).Each line of the body is an `ExportErasureRow`; every key is always present. A row is neverdeleted for its age, so a consumer resumes from its cursor however long it was away.
          # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
          # @return a Fiber of string_i_o
          def get(request_configuration = nil)
            request_info = to_get_request_information(request_configuration)
            error_mapping = {}
            error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            @request_adapter.send_primitive_async(request_info, StringIO, error_mapping)
          end

          # Read the Workspace's Erasures, oldest first (Enterprise; needs the `export:read` scope).Each line of the body is an `ExportErasureRow`; every key is always present. A row is neverdeleted for its age, so a consumer resumes from its cursor however long it was away.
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
            request_info.headers.try_add("Accept", "application/x-ndjson, application/problem+json")
            request_info
          end

          # Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
          # @param raw_url The raw URL to use for the request builder.
          # @return a erasures_request_builder
          def with_url(raw_url)
            raise StandardError, "raw_url cannot be null" if raw_url.nil?

            ErasuresRequestBuilder.new(raw_url, @request_adapter)
          end

          # Read the Workspace's Erasures, oldest first (Enterprise; needs the `export:read` scope).Each line of the body is an `ExportErasureRow`; every key is always present. A row is neverdeleted for its age, so a consumer resumes from its cursor however long it was away.
          class ErasuresRequestBuilderGetQueryParameters
            # Cursor from the `X-Next-Cursor` header of a previous page; empty reads from the beginning
            attr_accessor :cursor

            # Page size
            attr_accessor :limit
          end
        end
      end
    end
  end
end
