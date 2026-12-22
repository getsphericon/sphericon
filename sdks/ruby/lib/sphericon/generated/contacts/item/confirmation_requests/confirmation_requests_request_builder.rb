# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../../models/models"

module Sphericon
  module Generated
    module Contacts
      module Item
        module ConfirmationRequests
          # Builds and executes requests for operations under #contacts#{contactId}#confirmation-requests
          class ConfirmationRequestsRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
            # Instantiates a new ConfirmationRequestsRequestBuilder and sets the default values.
            # @param path_parameters Path parameters for the request
            # @param request_adapter The request adapter to use to execute the requests.
            # @return a void
            def initialize(path_parameters, request_adapter)
              super(path_parameters, request_adapter, "{+baseurl}/contacts/{contactId}/confirmation-requests")
            end

            # Ask for a double opt-in confirmation email to the contact's email address (ADR 0013): it issent by a job through the Workspace's confirmation email, whose link records a Confirmation withprovenance `double_opt_in` when the person presses Confirm. An address that already holds aConfirmation gets no mail and the outcome is `alreadyConfirmed`; the answer is a 200 either way, with the outcome `sent` when the email is on its way. 409 `confirmation_email_required`while the Workspace has no confirmation email set up; 409 when the address opted out ofeverything or is suppressed, naming which: soliciting a person who left is itself a violation,and only the person returns, through a form or the Preference page. 400 when the contact has noemail address. At most 3 confirmation emails reach an address in 24 hours, whoever asks: afourth is a 429 with `Retry-After`, and so is one past the higher cap the Instance keeps for anaddress across all its Workspaces. It works whether or not the Workspace requires confirmedopt-in. Send-class: needs the confirmations:send scope, and mcp:send over MCP.
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a Fiber of confirmation_request_result
            def post(request_configuration = nil)
              request_info = to_post_request_information(request_configuration)
              error_mapping = {}
              error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::ConfirmationRequestResult.create_from_discriminator_value(pn) }, error_mapping)
            end

            # Ask for a double opt-in confirmation email to the contact's email address (ADR 0013): it issent by a job through the Workspace's confirmation email, whose link records a Confirmation withprovenance `double_opt_in` when the person presses Confirm. An address that already holds aConfirmation gets no mail and the outcome is `alreadyConfirmed`; the answer is a 200 either way, with the outcome `sent` when the email is on its way. 409 `confirmation_email_required`while the Workspace has no confirmation email set up; 409 when the address opted out ofeverything or is suppressed, naming which: soliciting a person who left is itself a violation,and only the person returns, through a form or the Preference page. 400 when the contact has noemail address. At most 3 confirmation emails reach an address in 24 hours, whoever asks: afourth is a 429 with `Retry-After`, and so is one past the higher cap the Instance keeps for anaddress across all its Workspaces. It works whether or not the Workspace requires confirmedopt-in. Send-class: needs the confirmations:send scope, and mcp:send over MCP.
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a request_information
            def to_post_request_information(request_configuration = nil)
              request_info = MicrosoftKiotaAbstractions::RequestInformation.new
              unless request_configuration.nil?
                request_info.add_headers_from_raw_object(request_configuration.headers)
                request_info.add_request_options(request_configuration.options)
              end
              request_info.url_template = @url_template
              request_info.path_parameters = @path_parameters
              request_info.http_method = :POST
              request_info.headers.try_add("Accept", "application/json")
              request_info
            end

            # Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
            # @param raw_url The raw URL to use for the request builder.
            # @return a confirmation_requests_request_builder
            def with_url(raw_url)
              raise StandardError, "raw_url cannot be null" if raw_url.nil?

              ConfirmationRequestsRequestBuilder.new(raw_url, @request_adapter)
            end
          end
        end
      end
    end
  end
end
