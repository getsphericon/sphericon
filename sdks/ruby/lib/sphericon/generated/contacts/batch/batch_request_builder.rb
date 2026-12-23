# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../models/models"

module Sphericon
  module Generated
    module Contacts
      module Batch
        # Builds and executes requests for operations under #contacts#batch
        class BatchRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
          # Instantiates a new BatchRequestBuilder and sets the default values.
          # @param path_parameters Path parameters for the request
          # @param request_adapter The request adapter to use to execute the requests.
          # @return a void
          def initialize(path_parameters, request_adapter)
            super(path_parameters, request_adapter, "{+baseurl}/contacts/batch")
          end

          # Upsert up to 1000 contacts by alias keys; a failing item does not affect the others. An itemthat brings an email address new to the workspace fails when the address's domain cannotreceive mail: it does not exist, has no mail exchanger or publishes a null MX. A domain DNSdoes not answer for is accepted. With `backfill: true` the contacts are brought as history andstart nothing.The Contacts are written as the HTTP API Data source. A Contact this creates is a claimwithout consent: it is not a confirmation of a subscription. The consent a customer collectedis recorded only through `POST /confirmations`.
          # @param body Request body for upserting contacts in batch
          # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
          # @return a Fiber of upsert_contacts_result
          def post(body, request_configuration = nil)
            raise StandardError, "body cannot be null" if body.nil?

            request_info = to_post_request_information(body, request_configuration)
            error_mapping = {}
            error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::UpsertContactsResult.create_from_discriminator_value(pn) }, error_mapping)
          end

          # Upsert up to 1000 contacts by alias keys; a failing item does not affect the others. An itemthat brings an email address new to the workspace fails when the address's domain cannotreceive mail: it does not exist, has no mail exchanger or publishes a null MX. A domain DNSdoes not answer for is accepted. With `backfill: true` the contacts are brought as history andstart nothing.The Contacts are written as the HTTP API Data source. A Contact this creates is a claimwithout consent: it is not a confirmation of a subscription. The consent a customer collectedis recorded only through `POST /confirmations`.
          # @param body Request body for upserting contacts in batch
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
          # @return a batch_request_builder
          def with_url(raw_url)
            raise StandardError, "raw_url cannot be null" if raw_url.nil?

            BatchRequestBuilder.new(raw_url, @request_adapter)
          end
        end
      end
    end
  end
end
