# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../models/models"
require_relative "./archive/archive_request_builder"
require_relative "./deactivate/deactivate_request_builder"
require_relative "./enrollments/enrollments_request_builder"
require_relative "./path_preview/path_preview_request_builder"
require_relative "./publish/publish_request_builder"
require_relative "./report/report_request_builder"
require_relative "./revert/revert_request_builder"
require_relative "./review/review_request_builder"
require_relative "./skipped_entries/skipped_entries_request_builder"
require_relative "./unarchive/unarchive_request_builder"

module Sphericon
  module Generated
    module Automations
      module Item
        # Builds and executes requests for operations under #automations#{automationId}
        class WithAutomationItemRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
          # The archive property
          def archive
            Sphericon::Generated::Automations::Item::Archive::ArchiveRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # The deactivate property
          def deactivate
            Sphericon::Generated::Automations::Item::Deactivate::DeactivateRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # The enrollments property
          def enrollments
            Sphericon::Generated::Automations::Item::Enrollments::EnrollmentsRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # The pathPreview property
          def path_preview
            Sphericon::Generated::Automations::Item::PathPreview::PathPreviewRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # The publish property
          def publish
            Sphericon::Generated::Automations::Item::Publish::PublishRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # The report property
          def report
            Sphericon::Generated::Automations::Item::Report::ReportRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # The revert property
          def revert
            Sphericon::Generated::Automations::Item::Revert::RevertRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # The review property
          def review
            Sphericon::Generated::Automations::Item::Review::ReviewRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # The skippedEntries property
          def skipped_entries
            Sphericon::Generated::Automations::Item::SkippedEntries::SkippedEntriesRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # The unarchive property
          def unarchive
            Sphericon::Generated::Automations::Item::Unarchive::UnarchiveRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # Instantiates a new WithAutomationItemRequestBuilder and sets the default values.
          # @param path_parameters Path parameters for the request
          # @param request_adapter The request adapter to use to execute the requests.
          # @return a void
          def initialize(path_parameters, request_adapter)
            super(path_parameters, request_adapter, "{+baseurl}/automations/{automationId}")
          end

          # Read an Automation by its id. The answer's `ETag` is its Revision
          # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
          # @return a Fiber of automation_resource
          def get(request_configuration = nil)
            request_info = to_get_request_information(request_configuration)
            error_mapping = {}
            error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::AutomationResource.create_from_discriminator_value(pn) }, error_mapping)
          end

          # Update an automation: its name, and its definition written to the draft. 409 when the automation is archived. Needs the automations:write scope.
          # @param body Request body for updating an automation. The name changes at once; the trigger, exit andgoal events and the steps write the draft (ADR 0065): omitted fields keep the draft's, else the liveversion's, and only publishing makes the draft live.
          # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
          # @return a Fiber of automation_resource
          def patch(body, request_configuration = nil)
            raise StandardError, "body cannot be null" if body.nil?

            request_info = to_patch_request_information(body, request_configuration)
            error_mapping = {}
            error_mapping["412"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            error_mapping["428"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::AutomationResource.create_from_discriminator_value(pn) }, error_mapping)
          end

          # Read an Automation by its id. The answer's `ETag` is its Revision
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

          # Update an automation: its name, and its definition written to the draft. 409 when the automation is archived. Needs the automations:write scope.
          # @param body Request body for updating an automation. The name changes at once; the trigger, exit andgoal events and the steps write the draft (ADR 0065): omitted fields keep the draft's, else the liveversion's, and only publishing makes the draft live.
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
          # @return a with_automation_item_request_builder
          def with_url(raw_url)
            raise StandardError, "raw_url cannot be null" if raw_url.nil?

            WithAutomationItemRequestBuilder.new(raw_url, @request_adapter)
          end
        end
      end
    end
  end
end
