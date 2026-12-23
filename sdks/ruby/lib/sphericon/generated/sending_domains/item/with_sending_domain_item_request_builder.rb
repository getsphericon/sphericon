# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../models/models"
require_relative "./verify/verify_request_builder"

module Sphericon
  module Generated
    module SendingDomains
      module Item
        # Builds and executes requests for operations under #sending-domains#{sendingDomainId}
        class WithSendingDomainItemRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
          # The verify property
          def verify
            Sphericon::Generated::SendingDomains::Item::Verify::VerifyRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # Instantiates a new WithSendingDomainItemRequestBuilder and sets the default values.
          # @param path_parameters Path parameters for the request
          # @param request_adapter The request adapter to use to execute the requests.
          # @return a void
          def initialize(path_parameters, request_adapter)
            super(path_parameters, request_adapter, "{+baseurl}/sending-domains/{sendingDomainId}")
          end

          # Delete a Sending domain for good: it leaves the list and is never restored; what it sent keeps its history. Refused with 409 (`usedBy`) while a scheduled or sending Broadcast or an active Automation sends from it.
          # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
          # @return a Fiber of void
          def delete(request_configuration = nil)
            request_info = to_delete_request_information(request_configuration)
            error_mapping = {}
            error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            @request_adapter.send_no_response_content_async(request_info, error_mapping)
          end

          # Read a Sending domain by its id
          # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
          # @return a Fiber of sending_domain_resource
          def get(request_configuration = nil)
            request_info = to_get_request_information(request_configuration)
            error_mapping = {}
            error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::SendingDomainResource.create_from_discriminator_value(pn) }, error_mapping)
          end

          # Update a Sending domain by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. A deleted one is read-only and answers 404. A Sending domain has no Revision, so the update names none and the answer carries no `ETag`
          # @param body Change a Sending domain. The domain name is immutable; changing the selector moves the DKIMrecord, so the domain becomes unverified until the new record is published. The app has nosuch edit yet, so this body is /api's own.
          # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
          # @return a Fiber of sending_domain_resource
          def patch(body, request_configuration = nil)
            raise StandardError, "body cannot be null" if body.nil?

            request_info = to_patch_request_information(body, request_configuration)
            error_mapping = {}
            error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::SendingDomainResource.create_from_discriminator_value(pn) }, error_mapping)
          end

          # Delete a Sending domain for good: it leaves the list and is never restored; what it sent keeps its history. Refused with 409 (`usedBy`) while a scheduled or sending Broadcast or an active Automation sends from it.
          # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
          # @return a request_information
          def to_delete_request_information(request_configuration = nil)
            request_info = MicrosoftKiotaAbstractions::RequestInformation.new
            unless request_configuration.nil?
              request_info.add_headers_from_raw_object(request_configuration.headers)
              request_info.add_request_options(request_configuration.options)
            end
            request_info.url_template = @url_template
            request_info.path_parameters = @path_parameters
            request_info.http_method = :DELETE
            request_info.headers.try_add("Accept", "application/problem+json")
            request_info
          end

          # Read a Sending domain by its id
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

          # Update a Sending domain by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. A deleted one is read-only and answers 404. A Sending domain has no Revision, so the update names none and the answer carries no `ETag`
          # @param body Change a Sending domain. The domain name is immutable; changing the selector moves the DKIMrecord, so the domain becomes unverified until the new record is published. The app has nosuch edit yet, so this body is /api's own.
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
          # @return a with_sending_domain_item_request_builder
          def with_url(raw_url)
            raise StandardError, "raw_url cannot be null" if raw_url.nil?

            WithSendingDomainItemRequestBuilder.new(raw_url, @request_adapter)
          end
        end
      end
    end
  end
end
