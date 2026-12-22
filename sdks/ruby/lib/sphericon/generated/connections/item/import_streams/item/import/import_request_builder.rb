# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../../../../models/models"
require_relative "./pause/pause_request_builder"
require_relative "./previews/previews_request_builder"
require_relative "./resume/resume_request_builder"
require_relative "./start/start_request_builder"

module Sphericon
  module Generated
    module Connections
      module Item
        module ImportStreams
          module Item
            module Import
              # Builds and executes requests for operations under #connections#{connectionId}#import-streams#{streamId}#import
              class ImportRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
                # The pause property
                def pause
                  Sphericon::Generated::Connections::Item::ImportStreams::Item::Import::Pause::PauseRequestBuilder.new(@path_parameters, @request_adapter)
                end

                # The previews property
                def previews
                  Sphericon::Generated::Connections::Item::ImportStreams::Item::Import::Previews::PreviewsRequestBuilder.new(@path_parameters, @request_adapter)
                end

                # The resume property
                def resume
                  Sphericon::Generated::Connections::Item::ImportStreams::Item::Import::Resume::ResumeRequestBuilder.new(@path_parameters, @request_adapter)
                end

                # The start property
                def start
                  Sphericon::Generated::Connections::Item::ImportStreams::Item::Import::Start::StartRequestBuilder.new(@path_parameters, @request_adapter)
                end

                # Instantiates a new ImportRequestBuilder and sets the default values.
                # @param path_parameters Path parameters for the request
                # @param request_adapter The request adapter to use to execute the requests.
                # @return a void
                def initialize(path_parameters, request_adapter)
                  super(path_parameters, request_adapter, "{+baseurl}/connections/{connectionId}/import-streams/{streamId}/import")
                end

                # Read the saved configuration of an import and the progress of its run, whoever started it. A stream of customers also takes `contacts:import` and a stream of Events `events:write`; a stream the Provider no longer offers takes both.
                # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
                # @return a Fiber of stream_import
                def get(request_configuration = nil)
                  request_info = to_get_request_information(request_configuration)
                  error_mapping = {}
                  error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
                  error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
                  @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::StreamImport.create_from_discriminator_value(pn) }, error_mapping)
                end

                # Save what the import reads. Changed settings stop a run and forget its position. A stream of customers also takes `contacts:import` and a stream of Events `events:write`.
                # @param body The request body
                # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
                # @return a Fiber of stream_import
                def patch(body, request_configuration = nil)
                  raise StandardError, "body cannot be null" if body.nil?

                  request_info = to_patch_request_information(body, request_configuration)
                  error_mapping = {}
                  error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
                  error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
                  @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::StreamImport.create_from_discriminator_value(pn) }, error_mapping)
                end

                # Read the saved configuration of an import and the progress of its run, whoever started it. A stream of customers also takes `contacts:import` and a stream of Events `events:write`; a stream the Provider no longer offers takes both.
                # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
                # @return a request_information
                def to_get_request_information(request_configuration = nil)
                  request_info = MicrosoftKiotaAbstractions::RequestInformation.new
                  unless request_configuration.nil?
                    request_info.add_headers_from_raw_object(request_configuration.headers)
                    request_info.add_request_options(request_configuration.options)
                  end
                  request_info.url_template = @url_template
                  request_info.path_parameters = @path_parameters
                  request_info.http_method = :GET
                  request_info.headers.try_add("Accept", "application/json")
                  request_info
                end

                # Save what the import reads. Changed settings stop a run and forget its position. A stream of customers also takes `contacts:import` and a stream of Events `events:write`.
                # @param body The request body
                # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
                # @return a request_information
                def to_patch_request_information(body, request_configuration = nil)
                  raise StandardError, "body cannot be null" if body.nil?

                  request_info = MicrosoftKiotaAbstractions::RequestInformation.new
                  unless request_configuration.nil?
                    request_info.add_headers_from_raw_object(request_configuration.headers)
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
                # @return a import_request_builder
                def with_url(raw_url)
                  raise StandardError, "raw_url cannot be null" if raw_url.nil?

                  ImportRequestBuilder.new(raw_url, @request_adapter)
                end
              end
            end
          end
        end
      end
    end
  end
end
