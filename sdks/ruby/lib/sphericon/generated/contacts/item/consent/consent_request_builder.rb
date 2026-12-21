# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../../models/models"

module Sphericon
  module Generated
    module Contacts
      module Item
        module Consent
          # Builds and executes requests for operations under #contacts#{contactId}#consent
          class ConsentRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
            # Instantiates a new ConsentRequestBuilder and sets the default values.
            # @param path_parameters Path parameters for the request
            # @param request_adapter The request adapter to use to execute the requests.
            # @return a void
            def initialize(path_parameters, request_adapter)
              super(path_parameters, request_adapter, "{+baseurl}/contacts/{contactId}/consent")
            end

            # Read a contact's consent on every Channel it has a Destination on: its email address, itsphone, and on Telegram the chat that fares best. Per Channel: the Channel state as a Broadcastmeets it, the Confirmation (when and how the Destination consented, with the wording, sourceand brand an import or the API brought), the Suppression that stands, every opt-out thatstands (the Sending source, when, how the person stopped, and the Broadcast or Automation ofthe message whose link or button they used), and the Engagement tracking consent of eachDestination. An opt-out of one Automation is listed though the state reads `may_receive`. EachChannel also gives the Consent history of every Destination whose consent facts are kept, theones the contact no longer holds (an email address an update replaced) included, in time order;a Channel the contact has no Destination on now but had one reads `none` with its history alone.Read this before recording an opt-out, so as not to record one that already stands.
            # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
            # @return a Fiber of contact_consent
            def get(request_configuration = nil)
              request_info = to_get_request_information(request_configuration)
              error_mapping = {}
              error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
              @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::ContactConsent.create_from_discriminator_value(pn) }, error_mapping)
            end

            # Read a contact's consent on every Channel it has a Destination on: its email address, itsphone, and on Telegram the chat that fares best. Per Channel: the Channel state as a Broadcastmeets it, the Confirmation (when and how the Destination consented, with the wording, sourceand brand an import or the API brought), the Suppression that stands, every opt-out thatstands (the Sending source, when, how the person stopped, and the Broadcast or Automation ofthe message whose link or button they used), and the Engagement tracking consent of eachDestination. An opt-out of one Automation is listed though the state reads `may_receive`. EachChannel also gives the Consent history of every Destination whose consent facts are kept, theones the contact no longer holds (an email address an update replaced) included, in time order;a Channel the contact has no Destination on now but had one reads `none` with its history alone.Read this before recording an opt-out, so as not to record one that already stands.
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
            # @return a consent_request_builder
            def with_url(raw_url)
              raise StandardError, "raw_url cannot be null" if raw_url.nil?

              ConsentRequestBuilder.new(raw_url, @request_adapter)
            end
          end
        end
      end
    end
  end
end
