# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../models/models"

module Sphericon
  module Generated
    module AuditEntries
      # Builds and executes requests for operations under #audit-entries
      class AuditEntriesRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # Instantiates a new AuditEntriesRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/audit-entries{?action,actorId,actorKind,from,ip,page,pageSize,requestId,targetId,targetType,to}")
        end

        # List the Workspace's Audit log, newest first (Enterprise; needs the `audit:read` scope)
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of audit_entry_page
        def get(request_configuration = nil)
          request_info = to_get_request_information(request_configuration)
          error_mapping = {}
          error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::AuditEntryPage.create_from_discriminator_value(pn) }, error_mapping)
        end

        # List the Workspace's Audit log, newest first (Enterprise; needs the `audit:read` scope)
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
        # @return a audit_entries_request_builder
        def with_url(raw_url)
          raise StandardError, "raw_url cannot be null" if raw_url.nil?

          AuditEntriesRequestBuilder.new(raw_url, @request_adapter)
        end

        # List the Workspace's Audit log, newest first (Enterprise; needs the `audit:read` scope)
        class AuditEntriesRequestBuilderGetQueryParameters
          # Only entries with exactly this action
          attr_accessor :action

          # Only entries by the actor with this id (a User id or an API token id); ignored for the staff member kind
          attr_accessor :actor_id

          # Only entries by this kind of actor
          attr_accessor :actor_kind

          # Only entries at or after this time
          attr_accessor :from

          # Only entries from this client address
          attr_accessor :ip

          # The number of the page, from 1: 1 when absent. A page past the last one is empty
          attr_accessor :page

          # Most items on the page: 25 when absent, at most 100; a larger size is refused
          attr_accessor :page_size

          # Only entries made under this request id
          attr_accessor :request_id

          # Only entries about the target with this id
          attr_accessor :target_id

          # Only entries about this target type, e.g. integration
          attr_accessor :target_type

          # Only entries strictly before this time
          attr_accessor :to

          # Maps the query parameters names to their encoded names for the URI template parsing.
          # @param original_name The original query parameter name in the class.
          # @return a string
          def get_query_parameter(original_name)
            raise StandardError, "original_name cannot be null" if original_name.nil?

            case original_name
            when "actor_id"
              "actorId"
            when "actor_kind"
              "actorKind"
            when "page_size"
              "pageSize"
            when "request_id"
              "requestId"
            when "target_id"
              "targetId"
            when "target_type"
              "targetType"
            else
              original_name
            end
          end
        end
      end
    end
  end
end
