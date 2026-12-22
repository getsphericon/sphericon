# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../models/models"
require_relative "./deactivate/deactivate_request_builder"
require_relative "./firing_previews/firing_previews_request_builder"
require_relative "./firings/firings_request_builder"
require_relative "./publish/publish_request_builder"
require_relative "./revert/revert_request_builder"
require_relative "./review/review_request_builder"

module Sphericon
  module Generated
    module Rules
      module Item
        # Builds and executes requests for operations under #rules#{ruleId}
        class WithRuleItemRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
          # The deactivate property
          def deactivate
            Sphericon::Generated::Rules::Item::Deactivate::DeactivateRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # The firingPreviews property
          def firing_previews
            Sphericon::Generated::Rules::Item::FiringPreviews::FiringPreviewsRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # The firings property
          def firings
            Sphericon::Generated::Rules::Item::Firings::FiringsRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # The publish property
          def publish
            Sphericon::Generated::Rules::Item::Publish::PublishRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # The revert property
          def revert
            Sphericon::Generated::Rules::Item::Revert::RevertRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # The review property
          def review
            Sphericon::Generated::Rules::Item::Review::ReviewRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # Instantiates a new WithRuleItemRequestBuilder and sets the default values.
          # @param path_parameters Path parameters for the request
          # @param request_adapter The request adapter to use to execute the requests.
          # @return a void
          def initialize(path_parameters, request_adapter)
            super(path_parameters, request_adapter, "{+baseurl}/rules/{ruleId}")
          end

          # Delete a resource
          # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
          # @return a Fiber of void
          def delete(request_configuration = nil)
            request_info = to_delete_request_information(request_configuration)
            error_mapping = {}
            error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            @request_adapter.send_no_response_content_async(request_info, error_mapping)
          end

          # Get a resource by ID. The answer's `ETag` is its Revision
          # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
          # @return a Fiber of rule_resource
          def get(request_configuration = nil)
            request_info = to_get_request_information(request_configuration)
            error_mapping = {}
            error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::RuleResource.create_from_discriminator_value(pn) }, error_mapping)
          end

          # Update a resource by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its valueand `null` clears it. Requires `If-Match`. The answer's `ETag` is the new Revision
          # @param body Request body for updating a Rule. The name is the Rule's own; the Trigger events, condition and Actions write the draft, and the ones left out keep the draft's, else the live version's.
          # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
          # @return a Fiber of rule_resource
          def patch(body, request_configuration = nil)
            raise StandardError, "body cannot be null" if body.nil?

            request_info = to_patch_request_information(body, request_configuration)
            error_mapping = {}
            error_mapping["412"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            error_mapping["428"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::RuleResource.create_from_discriminator_value(pn) }, error_mapping)
          end

          # Delete a resource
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

          # Get a resource by ID. The answer's `ETag` is its Revision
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

          # Update a resource by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its valueand `null` clears it. Requires `If-Match`. The answer's `ETag` is the new Revision
          # @param body Request body for updating a Rule. The name is the Rule's own; the Trigger events, condition and Actions write the draft, and the ones left out keep the draft's, else the live version's.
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
          # @return a with_rule_item_request_builder
          def with_url(raw_url)
            raise StandardError, "raw_url cannot be null" if raw_url.nil?

            WithRuleItemRequestBuilder.new(raw_url, @request_adapter)
          end
        end
      end
    end
  end
end
