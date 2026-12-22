# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../models/models"
require_relative "./control_group_report/control_group_report_request_builder"
require_relative "./sending_rules/sending_rules_request_builder"

module Sphericon
  module Generated
    module Workspace
      # Builds and executes requests for operations under #workspace
      class WorkspaceRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # The controlGroupReport property
        def control_group_report
          Sphericon::Generated::Workspace::ControlGroupReport::ControlGroupReportRequestBuilder.new(@path_parameters, @request_adapter)
        end

        # The sendingRules property
        def sending_rules
          Sphericon::Generated::Workspace::SendingRules::SendingRulesRequestBuilder.new(@path_parameters, @request_adapter)
        end

        # Instantiates a new WorkspaceRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/workspace")
        end

        # Read the Workspace the token acts in: its name, postal address, confirmed opt-in, Engagement tracking default, Link identity token settings, time zone and Send cap. Readthe postal address before arming marketing email: an empty one refuses it, and only a personcan set it. Read `consentStatementRequired` too: while true, marketing email is refused until aperson states the Consent statement in the console. Read the Send cap to explain a slow send or to plan one: a send larger than whatremains of it in the last 24 hours goes out over more than a day. Read confirmed opt-in to knowwhether a Contact needs a Confirmation before email reaches it. Read the Engagement trackingdefault to know whether a Destination with no consent recorded is tracked. Read-only: nooperation changes the Send cap, the postal address, confirmed opt-in or the Engagement trackingdefault.
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of workspace_resource
        def get(request_configuration = nil)
          request_info = to_get_request_information(request_configuration)
          error_mapping = {}
          error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::WorkspaceResource.create_from_discriminator_value(pn) }, error_mapping)
        end

        # Read the Workspace the token acts in: its name, postal address, confirmed opt-in, Engagement tracking default, Link identity token settings, time zone and Send cap. Readthe postal address before arming marketing email: an empty one refuses it, and only a personcan set it. Read `consentStatementRequired` too: while true, marketing email is refused until aperson states the Consent statement in the console. Read the Send cap to explain a slow send or to plan one: a send larger than whatremains of it in the last 24 hours goes out over more than a day. Read confirmed opt-in to knowwhether a Contact needs a Confirmation before email reaches it. Read the Engagement trackingdefault to know whether a Destination with no consent recorded is tracked. Read-only: nooperation changes the Send cap, the postal address, confirmed opt-in or the Engagement trackingdefault.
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

        # Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        # @param raw_url The raw URL to use for the request builder.
        # @return a workspace_request_builder
        def with_url(raw_url)
          raise StandardError, "raw_url cannot be null" if raw_url.nil?

          WorkspaceRequestBuilder.new(raw_url, @request_adapter)
        end
      end
    end
  end
end
