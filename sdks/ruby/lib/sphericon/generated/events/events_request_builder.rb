# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../models/models"
require_relative "./actions/actions_request_builder"
require_relative "./item/with_event_item_request_builder"
require_relative "./properties/properties_request_builder"

module Sphericon
  module Generated
    module Events
      # Builds and executes requests for operations under #events
      class EventsRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # The actions property
        def actions
          Sphericon::Generated::Events::Actions::ActionsRequestBuilder.new(@path_parameters, @request_adapter)
        end

        # The properties property
        def properties
          Sphericon::Generated::Events::Properties::PropertiesRequestBuilder.new(@path_parameters, @request_adapter)
        end

        # Gets an item from the Sphericon::Generated.events.item collection
        # @param event_id Unique identifier
        # @return a with_event_item_request_builder
        def by_event_id(event_id)
          raise StandardError, "event_id cannot be null" if event_id.nil?

          url_tpl_params = @path_parameters.clone
          url_tpl_params["eventId"] = event_id
          Sphericon::Generated::Events::Item::WithEventItemRequestBuilder.new(url_tpl_params, @request_adapter)
        end

        # Instantiates a new EventsRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/events{?action,automationId,broadcastId,contactId,includeMachine,page,pageSize}")
        end

        # List the Workspace's Events, the last recorded first: a customer's own and the System events,such as a message opened or a Contact created. A row says what happened, to which Contact andwhen; read the Event for its properties.
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of event_page
        def get(request_configuration = nil)
          request_info = to_get_request_information(request_configuration)
          error_mapping = {}
          error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::EventPage.create_from_discriminator_value(pn) }, error_mapping)
        end

        # Record one Event or many, at most 1000. The answer is `200` with a result per Event, inrequest order: a failing Event does not affect the others, and each failed one carries itserror shaped like a problem. A request that is refused as a whole (a body that is not valid,more than 1000 Events) is a `400` problem. With `backfill: true` the Events are history.The Events are written as the HTTP API Data source. A Contact an Event creates is a claimwithout consent: it is not a confirmation of a subscription. The consent a customer collectedis recorded only through `POST /confirmations`.
        # @param body Request body for recording events
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of record_events_result
        def post(body, request_configuration = nil)
          raise StandardError, "body cannot be null" if body.nil?

          request_info = to_post_request_information(body, request_configuration)
          error_mapping = {}
          error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::RecordEventsResult.create_from_discriminator_value(pn) }, error_mapping)
        end

        # List the Workspace's Events, the last recorded first: a customer's own and the System events,such as a message opened or a Contact created. A row says what happened, to which Contact andwhen; read the Event for its properties.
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

        # Record one Event or many, at most 1000. The answer is `200` with a result per Event, inrequest order: a failing Event does not affect the others, and each failed one carries itserror shaped like a problem. A request that is refused as a whole (a body that is not valid,more than 1000 Events) is a `400` problem. With `backfill: true` the Events are history.The Events are written as the HTTP API Data source. A Contact an Event creates is a claimwithout consent: it is not a confirmation of a subscription. The consent a customer collectedis recorded only through `POST /confirmations`.
        # @param body Request body for recording events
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
        # @return a events_request_builder
        def with_url(raw_url)
          raise StandardError, "raw_url cannot be null" if raw_url.nil?

          EventsRequestBuilder.new(raw_url, @request_adapter)
        end

        # List the Workspace's Events, the last recorded first: a customer's own and the System events,such as a message opened or a Contact created. A row says what happened, to which Contact andwhen; read the Event for its properties.
        class EventsRequestBuilderGetQueryParameters
          # Only the Events of this action
          attr_accessor :action

          # Only the Events about this Automation: its Enrollments and its messages
          attr_accessor :automation_id

          # Only the Events about a message of this Broadcast
          attr_accessor :broadcast_id

          # Only the Events linked to this Contact
          attr_accessor :contact_id

          # true lists the opens and clicks made by software too; the default leaves them out
          attr_accessor :include_machine

          # The number of the page, from 1: 1 when absent. A page past the last one is empty
          attr_accessor :page

          # Most items on the page: 25 when absent, at most 100; a larger size is refused
          attr_accessor :page_size

          # Maps the query parameters names to their encoded names for the URI template parsing.
          # @param original_name The original query parameter name in the class.
          # @return a string
          def get_query_parameter(original_name)
            raise StandardError, "original_name cannot be null" if original_name.nil?

            case original_name
            when "automation_id"
              "automationId"
            when "broadcast_id"
              "broadcastId"
            when "contact_id"
              "contactId"
            when "include_machine"
              "includeMachine"
            when "page_size"
              "pageSize"
            else
              original_name
            end
          end
        end
      end
    end
  end
end
