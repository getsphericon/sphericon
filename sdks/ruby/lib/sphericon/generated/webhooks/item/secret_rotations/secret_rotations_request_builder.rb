# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../../models/models"

module Sphericon
  module Generated
    module Webhooks
      module Item
        module SecretRotations
          # Builds and executes requests for operations under #webhooks#{webhookId}#secret-rotations
          class SecretRotationsRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
            # Instantiates a new SecretRotationsRequestBuilder and sets the default values.
            # @param path_parameters Path parameters for the request
            # @param request_adapter The request adapter to use to execute the requests.
            # @return a void
            def initialize(path_parameters, request_adapter)
              super(path_parameters, request_adapter, "{+baseurl}/webhooks/{webhookId}/secret-rotations")
            end

            # Replace the endpoint's signing secret. The new secret signs at once and is shown once in the answer; the previous one signs beside it for 24 hours, the two signatures in one `webhook-signature` header, so a receiver verifies with either while it is redeployed. A rotation during an overlap is refused with 409, whose body names when that rotation started and until when its previous secret signs. Needs a person: hidden from MCP. Needs the webhooks:regenerate scope.
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a Fiber of webhook_secret_rotation
            def post(request_configuration = nil)
              request_info = to_post_request_information(request_configuration)
              error_mapping = {}
              error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::WebhookSecretRotation.create_from_discriminator_value(pn) }, error_mapping)
            end

            # Replace the endpoint's signing secret. The new secret signs at once and is shown once in the answer; the previous one signs beside it for 24 hours, the two signatures in one `webhook-signature` header, so a receiver verifies with either while it is redeployed. A rotation during an overlap is refused with 409, whose body names when that rotation started and until when its previous secret signs. Needs a person: hidden from MCP. Needs the webhooks:regenerate scope.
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
            # @return a secret_rotations_request_builder
            def with_url(raw_url)
              raise StandardError, "raw_url cannot be null" if raw_url.nil?

              SecretRotationsRequestBuilder.new(raw_url, @request_adapter)
            end
          end
        end
      end
    end
  end
end
