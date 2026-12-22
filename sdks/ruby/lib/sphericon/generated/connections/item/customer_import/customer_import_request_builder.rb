# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../../models/models"
require_relative "./previews/previews_request_builder"
require_relative "./run/run_request_builder"

module Sphericon
  module Generated
    module Connections
      module Item
        module CustomerImport
          # Builds and executes requests for operations under #connections#{connectionId}#customer-import
          class CustomerImportRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
            # The previews property
            def previews
              Sphericon::Generated::Connections::Item::CustomerImport::Previews::PreviewsRequestBuilder.new(@path_parameters, @request_adapter)
            end

            # The run property
            def run
              Sphericon::Generated::Connections::Item::CustomerImport::Run::RunRequestBuilder.new(@path_parameters, @request_adapter)
            end

            # Instantiates a new CustomerImportRequestBuilder and sets the default values.
            # @param path_parameters Path parameters for the request
            # @param request_adapter The request adapter to use to execute the requests.
            # @return a void
            def initialize(path_parameters, request_adapter)
              super(path_parameters, request_adapter, "{+baseurl}/connections/{connectionId}/customer-import?streamId={streamId}")
            end

            # Read the saved import mode and the fields selected for manual import.
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a Fiber of customer_import_settings
            def get(request_configuration = nil)
              request_info = to_get_request_information(request_configuration)
              error_mapping = {}
              error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::CustomerImportSettings.create_from_discriminator_value(pn) }, error_mapping)
            end

            # Save the import mode and the fields selected for manual import. The answer reads back what was saved.
            # @param body The request body
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a Fiber of customer_import_settings
            def patch(body, request_configuration = nil)
              raise StandardError, "body cannot be null" if body.nil?

              request_info = to_patch_request_information(body, request_configuration)
              error_mapping = {}
              error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::CustomerImportSettings.create_from_discriminator_value(pn) }, error_mapping)
            end

            # Read the saved import mode and the fields selected for manual import.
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

            # Save the import mode and the fields selected for manual import. The answer reads back what was saved.
            # @param body The request body
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a request_information
            def to_patch_request_information(body, request_configuration = nil)
              raise StandardError, "body cannot be null" if body.nil?

              request_info = MicrosoftKiotaAbstractions::RequestInformation.new
              unless request_configuration.nil?
                request_info.add_headers_from_raw_object(request_configuration.headers)
                request_info.set_query_string_parameters_from_raw_object(request_configuration.query_parameters)
                request_info.add_request_options(request_configuration.options)
              end
              request_info.set_content_from_parsable(@request_adapter, "application/merge-patch+json", body)
              request_info.url_template = @url_template
              request_info.path_parameters = @path_parameters
              request_info.http_method = :PATCH
              request_info.headers.try_add("Accept", "application/json")
              request_info
            end

            # Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
            # @param raw_url The raw URL to use for the request builder.
            # @return a customer_import_request_builder
            def with_url(raw_url)
              raise StandardError, "raw_url cannot be null" if raw_url.nil?

              CustomerImportRequestBuilder.new(raw_url, @request_adapter)
            end

            # Read the saved import mode and the fields selected for manual import.
            class CustomerImportRequestBuilderGetQueryParameters
              # Stable Import stream identifier declared by the Data source.
              attr_accessor :stream_id

              # Maps the query parameters names to their encoded names for the URI template parsing.
              # @param original_name The original query parameter name in the class.
              # @return a string
              def get_query_parameter(original_name)
                raise StandardError, "original_name cannot be null" if original_name.nil?

                case original_name
                when "stream_id"
                  "streamId"
                else
                  original_name
                end
              end
            end

            # Save the import mode and the fields selected for manual import. The answer reads back what was saved.
            class CustomerImportRequestBuilderPatchQueryParameters
              # Stable Import stream identifier declared by the Data source.
              attr_accessor :stream_id

              # Maps the query parameters names to their encoded names for the URI template parsing.
              # @param original_name The original query parameter name in the class.
              # @return a string
              def get_query_parameter(original_name)
                raise StandardError, "original_name cannot be null" if original_name.nil?

                case original_name
                when "stream_id"
                  "streamId"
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
end
