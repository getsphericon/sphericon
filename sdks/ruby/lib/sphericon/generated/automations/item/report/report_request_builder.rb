# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../../models/models"

module Sphericon
  module Generated
    module Automations
      module Item
        module Report
          # Builds and executes requests for operations under #automations#{automationId}#report
          class ReportRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
            # Instantiates a new ReportRequestBuilder and sets the default values.
            # @param path_parameters Path parameters for the request
            # @param request_adapter The request adapter to use to execute the requests.
            # @return a void
            def initialize(path_parameters, request_adapter)
              super(path_parameters, request_adapter, "{+baseurl}/automations/{automationId}/report{?period,version}")
            end

            # Read the report: the engagement of the automation's emails over its whole history, the ordersand revenue credited to it and its Revenue per recipient, and its results over a period of Report days in the Workspace time zone (entered, completed,goal_reached, exited and failed enrollments, their average duration and the revenue credited),each with the period just before it, and each Split of a version (the live one by default) withits paths compared with the first on the goal rate (ADR 0192). Needs the automations:read scope.
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a Fiber of automation_report
            def get(request_configuration = nil)
              request_info = to_get_request_information(request_configuration)
              error_mapping = {}
              error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::AutomationReport.create_from_discriminator_value(pn) }, error_mapping)
            end

            # Read the report: the engagement of the automation's emails over its whole history, the ordersand revenue credited to it and its Revenue per recipient, and its results over a period of Report days in the Workspace time zone (entered, completed,goal_reached, exited and failed enrollments, their average duration and the revenue credited),each with the period just before it, and each Split of a version (the live one by default) withits paths compared with the first on the goal rate (ADR 0192). Needs the automations:read scope.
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
            # @return a report_request_builder
            def with_url(raw_url)
              raise StandardError, "raw_url cannot be null" if raw_url.nil?

              ReportRequestBuilder.new(raw_url, @request_adapter)
            end

            # Read the report: the engagement of the automation's emails over its whole history, the ordersand revenue credited to it and its Revenue per recipient, and its results over a period of Report days in the Workspace time zone (entered, completed,goal_reached, exited and failed enrollments, their average duration and the revenue credited),each with the period just before it, and each Split of a version (the live one by default) withits paths compared with the first on the goal rate (ADR 0192). Needs the automations:read scope.
            class ReportRequestBuilderGetQueryParameters
              # The period the results are read over (defaults to 30d)
              attr_accessor :period

              # The version whose Splits are read, by number (defaults to the live one); 404 when the automation has no such published version
              attr_accessor :version
            end
          end
        end
      end
    end
  end
end
