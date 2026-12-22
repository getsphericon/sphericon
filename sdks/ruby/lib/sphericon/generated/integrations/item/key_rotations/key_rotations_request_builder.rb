# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../../models/models"

module Sphericon
  module Generated
    module Integrations
      module Item
        module KeyRotations
          # Builds and executes requests for operations under #integrations#{integrationId}#key-rotations
          class KeyRotationsRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
            # Instantiates a new KeyRotationsRequestBuilder and sets the default values.
            # @param path_parameters Path parameters for the request
            # @param request_adapter The request adapter to use to execute the requests.
            # @return a void
            def initialize(path_parameters, request_adapter)
              super(path_parameters, request_adapter, "{+baseurl}/integrations/{integrationId}/key-rotations")
            end

            # Replace the Integration's hook key. The new key takes over at once; the previous hook URL keeps accepting callbacks for 24 hours, so the new one can be pasted into the provider meanwhile. A hook URL registered at the Provider follows the new key at once (the Provider's refusal is a 400). A rotation during an overlap is refused with 409, whose body names when that rotation started and until when its previous key works; a deleted integration answers 404. Needs a person: hidden from MCP.
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a Fiber of integration_key_rotation
            def post(request_configuration = nil)
              request_info = to_post_request_information(request_configuration)
              error_mapping = {}
              error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::IntegrationKeyRotation.create_from_discriminator_value(pn) }, error_mapping)
            end

            # Replace the Integration's hook key. The new key takes over at once; the previous hook URL keeps accepting callbacks for 24 hours, so the new one can be pasted into the provider meanwhile. A hook URL registered at the Provider follows the new key at once (the Provider's refusal is a 400). A rotation during an overlap is refused with 409, whose body names when that rotation started and until when its previous key works; a deleted integration answers 404. Needs a person: hidden from MCP.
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
            # @return a key_rotations_request_builder
            def with_url(raw_url)
              raise StandardError, "raw_url cannot be null" if raw_url.nil?

              KeyRotationsRequestBuilder.new(raw_url, @request_adapter)
            end
          end
        end
      end
    end
  end
end
