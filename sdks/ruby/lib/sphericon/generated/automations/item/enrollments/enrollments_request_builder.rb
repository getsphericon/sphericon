# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../../models/models"
require_relative "./item/with_enrollment_item_request_builder"

module Sphericon
  module Generated
    module Automations
      module Item
        module Enrollments
          # Builds and executes requests for operations under #automations#{automation-id}#enrollments
          class EnrollmentsRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
            # Gets an item from the Sphericon::Generated.automations.item.enrollments.item collection
            # @param enrollment_id The id of the Enrollment to read
            # @return a with_enrollment_item_request_builder
            def by_enrollment_id(enrollment_id)
              raise StandardError, "enrollment_id cannot be null" if enrollment_id.nil?

              url_tpl_params = @path_parameters.clone
              url_tpl_params["enrollmentId"] = enrollment_id
              Sphericon::Generated::Automations::Item::Enrollments::Item::WithEnrollmentItemRequestBuilder.new(url_tpl_params, @request_adapter)
            end

            # Instantiates a new EnrollmentsRequestBuilder and sets the default values.
            # @param path_parameters Path parameters for the request
            # @param request_adapter The request adapter to use to execute the requests.
            # @return a void
            def initialize(path_parameters, request_adapter)
              super(path_parameters, request_adapter, "{+baseurl}/automations/{automation%2Did}/enrollments{?cursor,limit,progressState}")
            end

            # List an Automation's Enrollments, newest first. Needs the enrollments:read scope.
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a Fiber of enrollment_list
            def get(request_configuration = nil)
              request_info = to_get_request_information(request_configuration)
              error_mapping = {}
              error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::EnrollmentList.create_from_discriminator_value(pn) }, error_mapping)
            end

            # List an Automation's Enrollments, newest first. Needs the enrollments:read scope.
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
            # @return a enrollments_request_builder
            def with_url(raw_url)
              raise StandardError, "raw_url cannot be null" if raw_url.nil?

              EnrollmentsRequestBuilder.new(raw_url, @request_adapter)
            end

            # List an Automation's Enrollments, newest first. Needs the enrollments:read scope.
            class EnrollmentsRequestBuilderGetQueryParameters
              # The `nextCursor` of the page before, opaque; absent for the first page
              attr_accessor :cursor

              # Most items on the page: 25 when absent, at most 100; a larger limit is refused
              attr_accessor :limit

              # Only Enrollments in this progress state
              attr_accessor :progress_state

              # Maps the query parameters names to their encoded names for the URI template parsing.
              # @param original_name The original query parameter name in the class.
              # @return a string
              def get_query_parameter(original_name)
                raise StandardError, "original_name cannot be null" if original_name.nil?

                case original_name
                when "progress_state"
                  "progressState"
                else
                  original_name
                end
              end
            end
          end
        end
      end
    end
  end
end
