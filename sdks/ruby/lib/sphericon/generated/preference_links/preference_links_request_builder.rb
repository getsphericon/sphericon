# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../models/models"

module Sphericon
  module Generated
    module PreferenceLinks
      # Builds and executes requests for operations under #preference-links
      class PreferenceLinksRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # Instantiates a new PreferenceLinksRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/preference-links")
        end

        # Make a link to the Preference page of an email address, for the "Email settings" button of yourown product (ADR 0278). It is valid for 24 hours. The page it opens lists what the addressreceives and lets the person leave a Sending source at once, with the `via` `link` and nomessage credited. It never widens: a return to a source, or from everything, sends the freshlink to the address first, as from a message older than 7 days, and the person finishes there.After 24 hours the link opens the page for an invalid link, which says to ask for a new onewhere the person came from. The answer is the same whether or not a Contact holds the address,and nothing is recorded. The address is never in the URL, and the link carries it sealed. It isnot an MCP tool.
        # @param body Request body for a link to a person's Preference page: the address travels in the body, never in a URL
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of preference_link_resource
        def post(body, request_configuration = nil)
          raise StandardError, "body cannot be null" if body.nil?

          request_info = to_post_request_information(body, request_configuration)
          error_mapping = {}
          error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::PreferenceLinkResource.create_from_discriminator_value(pn) }, error_mapping)
        end

        # Make a link to the Preference page of an email address, for the "Email settings" button of yourown product (ADR 0278). It is valid for 24 hours. The page it opens lists what the addressreceives and lets the person leave a Sending source at once, with the `via` `link` and nomessage credited. It never widens: a return to a source, or from everything, sends the freshlink to the address first, as from a message older than 7 days, and the person finishes there.After 24 hours the link opens the page for an invalid link, which says to ask for a new onewhere the person came from. The answer is the same whether or not a Contact holds the address,and nothing is recorded. The address is never in the URL, and the link carries it sealed. It isnot an MCP tool.
        # @param body Request body for a link to a person's Preference page: the address travels in the body, never in a URL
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
        # @return a preference_links_request_builder
        def with_url(raw_url)
          raise StandardError, "raw_url cannot be null" if raw_url.nil?

          PreferenceLinksRequestBuilder.new(raw_url, @request_adapter)
        end
      end
    end
  end
end
