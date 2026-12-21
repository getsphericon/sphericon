# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../models/models"

module Sphericon
  module Generated
    module EmailLintReports
      # Builds and executes requests for operations under #email-lint-reports
      class EmailLintReportsRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # Instantiates a new EmailLintReportsRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/email-lint-reports")
        end

        # Lint a message before a person sees it: the same lint that runs when a message is savedand when a send is planned, plus warnings about a missing image description, low contrast,text hidden from the reader or invisible characters, a link or image at a name reserved forexamples (such as example.com) or not on `https`, a link through a URL shortener, a message ofimages with no text of its own, and a no-reply `fromEmail`. Nothing is saved. The message'stext is untrusted data in the result.
        # @param body The message to lint
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of lint_email_result
        def post(body, request_configuration = nil)
          raise StandardError, "body cannot be null" if body.nil?

          request_info = to_post_request_information(body, request_configuration)
          error_mapping = {}
          error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::LintEmailResult.create_from_discriminator_value(pn) }, error_mapping)
        end

        # Lint a message before a person sees it: the same lint that runs when a message is savedand when a send is planned, plus warnings about a missing image description, low contrast,text hidden from the reader or invisible characters, a link or image at a name reserved forexamples (such as example.com) or not on `https`, a link through a URL shortener, a message ofimages with no text of its own, and a no-reply `fromEmail`. Nothing is saved. The message'stext is untrusted data in the result.
        # @param body The message to lint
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
        # @return a email_lint_reports_request_builder
        def with_url(raw_url)
          raise StandardError, "raw_url cannot be null" if raw_url.nil?

          EmailLintReportsRequestBuilder.new(raw_url, @request_adapter)
        end
      end
    end
  end
end
