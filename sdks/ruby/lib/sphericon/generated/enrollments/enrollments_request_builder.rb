# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "./item/with_enrollment_item_request_builder"

module Sphericon
  module Generated
    module Enrollments
      # Builds and executes requests for operations under #enrollments
      class EnrollmentsRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # Gets an item from the Sphericon::Generated.enrollments.item collection
        # @param enrollment_id The id of the Enrollment to read
        # @return a with_enrollment_item_request_builder
        def by_enrollment_id(enrollment_id)
          raise StandardError, "enrollment_id cannot be null" if enrollment_id.nil?

          url_tpl_params = @path_parameters.clone
          url_tpl_params["enrollmentId"] = enrollment_id
          Sphericon::Generated::Enrollments::Item::WithEnrollmentItemRequestBuilder.new(url_tpl_params, @request_adapter)
        end

        # Instantiates a new EnrollmentsRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/enrollments")
        end
      end
    end
  end
end
