# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../../../models/models"
require_relative "../../../broadcasts"

module Sphericon
  module Generated
    module Broadcasts
      module Sms
        module Item
          module TestSend
            # Builds and executes requests for operations under #broadcasts#sms#{id}#test-send
            class TestSendRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
              # Instantiates a new TestSendRequestBuilder and sets the default values.
              # @param path_parameters Path parameters for the request
              # @param request_adapter The request adapter to use to execute the requests.
              # @return a void
              def initialize(path_parameters, request_adapter)
                super(path_parameters, request_adapter, "{+baseurl}/broadcasts/sms/{id}/test-send")
              end

              # Send the rendered text of an SMS broadcast with sample merge data to the phone number given, through the broadcast's Integration. Never sends to the audience, and leaves no message and no figure. Through an Agent connection without mcp:send it is refused with 422: such an Agent connection sends a Test send only to the email address of the User it acts for, never to a phone (ADR 0132).
              # @param body Request body for the Test send of an SMS broadcast
              # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
              # @return a Fiber of void
              def post(body, request_configuration = nil)
                raise StandardError, "body cannot be null" if body.nil?

                request_info = to_post_request_information(body, request_configuration)
                error_mapping = {}
                error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
                @request_adapter.send_no_response_content_async(request_info, error_mapping)
              end

              # Send the rendered text of an SMS broadcast with sample merge data to the phone number given, through the broadcast's Integration. Never sends to the audience, and leaves no message and no figure. Through an Agent connection without mcp:send it is refused with 422: such an Agent connection sends a Test send only to the email address of the User it acts for, never to a phone (ADR 0132).
              # @param body Request body for the Test send of an SMS broadcast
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
                request_info.headers.try_add("Accept", "application/problem+json")
                request_info
              end

              # Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
              # @param raw_url The raw URL to use for the request builder.
              # @return a test_send_request_builder
              def with_url(raw_url)
                raise StandardError, "raw_url cannot be null" if raw_url.nil?

                TestSendRequestBuilder.new(raw_url, @request_adapter)
              end
            end
          end
        end
      end
    end
  end
end
