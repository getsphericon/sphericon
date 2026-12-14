# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "./audit/audit_request_builder"
require_relative "./contacts/contacts_request_builder"
require_relative "./erasures/erasures_request_builder"
require_relative "./events/events_request_builder"
require_relative "./messages/messages_request_builder"
require_relative "./removals/removals_request_builder"

module Sphericon
  module Generated
    module Export
      # Builds and executes requests for operations under #export
      class ExportRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # The audit property
        def audit
          Sphericon::Generated::Export::Audit::AuditRequestBuilder.new(@path_parameters, @request_adapter)
        end

        # The contacts property
        def contacts
          Sphericon::Generated::Export::Contacts::ContactsRequestBuilder.new(@path_parameters, @request_adapter)
        end

        # The erasures property
        def erasures
          Sphericon::Generated::Export::Erasures::ErasuresRequestBuilder.new(@path_parameters, @request_adapter)
        end

        # The events property
        def events
          Sphericon::Generated::Export::Events::EventsRequestBuilder.new(@path_parameters, @request_adapter)
        end

        # The messages property
        def messages
          Sphericon::Generated::Export::Messages::MessagesRequestBuilder.new(@path_parameters, @request_adapter)
        end

        # The removals property
        def removals
          Sphericon::Generated::Export::Removals::RemovalsRequestBuilder.new(@path_parameters, @request_adapter)
        end

        # Instantiates a new ExportRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/export")
        end
      end
    end
  end
end
