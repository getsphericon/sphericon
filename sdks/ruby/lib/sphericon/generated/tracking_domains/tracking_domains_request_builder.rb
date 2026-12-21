# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../models/models"
require_relative "./item/with_tracking_domain_item_request_builder"

module Sphericon
  module Generated
    module TrackingDomains
      # Builds and executes requests for operations under #tracking-domains
      class TrackingDomainsRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # Gets an item from the Sphericon::Generated.trackingDomains.item collection
        # @param tracking_domain_id The id of the Tracking domain
        # @return a with_tracking_domain_item_request_builder
        def by_tracking_domain_id(tracking_domain_id)
          raise StandardError, "tracking_domain_id cannot be null" if tracking_domain_id.nil?

          url_tpl_params = @path_parameters.clone
          url_tpl_params["trackingDomainId"] = tracking_domain_id
          Sphericon::Generated::TrackingDomains::Item::WithTrackingDomainItemRequestBuilder.new(url_tpl_params, @request_adapter)
        end

        # Instantiates a new TrackingDomainsRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/tracking-domains")
        end

        # List the Workspace's Tracking domains: the current one, the replacement, then the retired ones, every one in one response (ADR 0222). Empty while the Instance offers none.
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of tracking_domain_list
        def get(request_configuration = nil)
          request_info = to_get_request_information(request_configuration)
          error_mapping = {}
          error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::TrackingDomainList.create_from_discriminator_value(pn) }, error_mapping)
        end

        # Create a Tracking domain of the Workspace. With none it becomes the current one. While the current one serves it becomes the replacement (discarding a pending one) and takes over once it serves. When the current one does not serve, the new one replaces it at once. A host the Workspace already uses is returned as it is; a retired one is brought back. An invalid host or one of the Instance's own is refused; 404 when the Instance offers no Tracking domains.
        # @param body Set the Workspace's Tracking domain
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of tracking_domain_resource
        def post(body, request_configuration = nil)
          raise StandardError, "body cannot be null" if body.nil?

          request_info = to_post_request_information(body, request_configuration)
          error_mapping = {}
          error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::TrackingDomainResource.create_from_discriminator_value(pn) }, error_mapping)
        end

        # List the Workspace's Tracking domains: the current one, the replacement, then the retired ones, every one in one response (ADR 0222). Empty while the Instance offers none.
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

        # Create a Tracking domain of the Workspace. With none it becomes the current one. While the current one serves it becomes the replacement (discarding a pending one) and takes over once it serves. When the current one does not serve, the new one replaces it at once. A host the Workspace already uses is returned as it is; a retired one is brought back. An invalid host or one of the Instance's own is refused; 404 when the Instance offers no Tracking domains.
        # @param body Set the Workspace's Tracking domain
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a request_information
        def to_post_request_information(body, request_configuration = nil)
          raise StandardError, "body cannot be null" if body.nil?

          request_info = MicrosoftKiotaAbstractions::RequestInformation.new
          unless request_configuration.nil?
            request_info.add_headers_from_raw_object(request_configuration.headers)
            request_info.add_request_options(request_configuration.options)
          end
          request_info.set_content_from_parsable(@request_adapter, "application/json", body)
          request_info.url_template = @url_template
          request_info.path_parameters = @path_parameters
          request_info.http_method = :POST
          request_info.headers.try_add("Accept", "application/json")
          request_info
        end

        # Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        # @param raw_url The raw URL to use for the request builder.
        # @return a tracking_domains_request_builder
        def with_url(raw_url)
          raise StandardError, "raw_url cannot be null" if raw_url.nil?

          TrackingDomainsRequestBuilder.new(raw_url, @request_adapter)
        end
      end
    end
  end
end
